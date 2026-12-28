package goldspot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

func utc(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, time.UTC)
}

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-5 }

// days.txt can be read, misses no trading day, and holds no leap that Run would not
// have believed.
func TestTheYear(t *testing.T) {
	d := New()
	if len(d.k) < 269 {
		t.Fatalf("%d days", len(d.k))
	}
	if first := time.Unix(d.starts[0], 0).UTC(); !first.Equal(utc(2025, 12, 11, 22, 0)) {
		t.Errorf("the first day opens %s", first)
	}
	for i := 1; i < len(d.k); i++ {
		was, now := time.Unix(d.starts[i-1], 0), time.Unix(d.starts[i], 0)
		if !after(was).Equal(now) {
			t.Errorf("%s comes after %s", Date(now), Date(was))
		}
		if step := d.k[i]/d.k[i-1] - 1; math.Abs(step) > maxStep {
			t.Errorf("%s: a step of %.4f", Date(now), step)
		}
	}
}

func TestTheCalendar(t *testing.T) {
	for _, c := range []struct {
		at   time.Time
		shut bool
	}{
		{utc(2026, 12, 18, 21, 59), false}, // Friday, a minute to 17:00 in New York
		{utc(2026, 12, 18, 22, 0), true},
		{utc(2026, 12, 20, 21, 59), true},
		{utc(2026, 12, 20, 22, 0), false}, // Sunday's 17:00
		{utc(2026, 7, 5, 21, 0), false},   // an hour earlier in summer
		{utc(2026, 7, 5, 20, 59), true},
		{utc(2026, 12, 24, 21, 59), false}, // it does not know of the early end
		{utc(2026, 12, 24, 22, 0), true},
		{utc(2025, 12, 25, 21, 59), true},
		{utc(2025, 12, 25, 22, 0), false}, // Friday the 26th is a day like any other
		{utc(2026, 12, 31, 22, 0), true},
	} {
		if got := shut(c.at); got != c.shut {
			t.Errorf("%s: shut %v", c.at, got)
		}
	}
	for _, c := range []struct{ day, next string }{
		{"2026-12-23", "2026-12-24"}, {"2026-12-24", "2026-12-28"}, {"2025-12-24", "2025-12-26"},
		{"2026-12-31", "2027-01-04"}, {"2026-03-06", "2026-03-09"}, {"2026-10-30", "2026-11-02"},
	} {
		day, _ := time.Parse(time.DateOnly, c.day)
		start, open := Opens(day)
		if !open || !Date(start).Equal(day) {
			t.Errorf("%s opens %s, open %v", c.day, start, open)
		}
		if next := Date(after(start)).Format(time.DateOnly); next != c.next {
			t.Errorf("%s comes after %s, not %s", next, c.day, c.next)
		}
	}
	if _, open := Opens(utc(2026, 12, 25, 0, 0)); open {
		t.Error("Christmas Day opens")
	}
}

func TestAPriceTakesItsDaysFactor(t *testing.T) {
	d := &Days{}
	if got := d.Price(utc(2026, 12, 28, 12, 0), 3600.12); got != 3600.12 {
		t.Errorf("without a day: %v", got)
	}
	d.Set(utc(2026, 12, 27, 22, 0), 0.9985) // Monday the 28th
	d.Set(utc(2026, 12, 23, 22, 0), 0.9982) // Thursday the 24th
	for _, c := range []struct {
		at   time.Time
		want float64
	}{
		{utc(2026, 12, 24, 12, 0), 3593.52},
		{utc(2026, 12, 26, 12, 0), 3593.52}, // shut: where it closed
		{utc(2026, 12, 27, 21, 59), 3593.52},
		{utc(2026, 12, 27, 22, 0), 3594.60},
		{utc(2027, 1, 5, 12, 0), 3594.60},
		{utc(2026, 1, 5, 12, 0), 3593.52}, // before the first day
	} {
		if got := d.Price(c.at, 3600); got != c.want {
			t.Errorf("%s: %v, want %v", c.at, got, c.want)
		}
	}
}

// world is gold as the exchanges tell it: the indices at 3600 dollars, moving ten
// ten-thousandths in a quarter hour while it trades and hardly at all while it is
// shut, and the contract above them by premium, trading on through every hour and
// wandering off by itself while there is no spot to hold it.
type world struct {
	premium float64
	down    []string // parts of the addresses that do not answer
	asked   int
}

const (
	gold   = 3600.0
	tether = 0.999 // dollars
)

// still is when gold does not trade. On Christmas Eve 2026 that was from 18:45 UTC,
// which the calendar knows nothing of.
func still(t time.Time) bool {
	return shut(t) || !t.Before(utc(2026, 12, 24, 18, 45)) && t.Before(utc(2026, 12, 27, 23, 0))
}

// get answers as each exchange does.
func (w *world) get(_ context.Context, address string) ([]byte, error) {
	w.asked++
	for _, part := range w.down {
		if strings.Contains(address, part) {
			return nil, errors.New("no answer")
		}
	}
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	arg := func(name string) int64 {
		n, err := strconv.ParseInt(u.Query().Get(name), 10, 64)
		if err != nil {
			panic(address)
		}
		return n
	}
	// bars are the quarter hours between two times in seconds, at price, as
	// [time in ms, open, high, low, close].
	bars := func(from, to int64, most int, price func(time.Time) float64, stamp func(time.Time) any) [][]any {
		out := [][]any{}
		for s := (from + quarter - 1) / quarter * quarter; s < to; s += quarter {
			at := time.Unix(s, 0).UTC()
			p, move := price(at), 3.6
			if still(at) {
				move = 0.2
			}
			f := func(v float64) string { return fmt.Sprintf("%.2f", v) }
			out = append(out, []any{stamp(at), f(p), f(p + move/2), f(p - move/2), f(p), "0"})
		}
		if len(out) > most {
			panic(fmt.Sprintf("%s: asked for %d bars, gives %d", u.Host, len(out), most))
		}
		return out
	}
	number := func(at time.Time) any { return at.UnixMilli() }
	quoted := func(at time.Time) any { return fmt.Sprint(at.UnixMilli()) }
	dollars := func(time.Time) float64 { return gold }
	usdt := func(time.Time) float64 { return gold / tether }
	own := func(at time.Time) float64 {
		if still(at) {
			return gold*w.premium + 9
		}
		return gold * w.premium
	}
	switch u.Host + u.Path {
	case "fapi.binance.com/fapi/v1/klines":
		return json.Marshal(bars(arg("startTime")/1000, arg("endTime")/1000+1, 1500, own, number))
	case "fapi.binance.com/fapi/v1/indexPriceKlines":
		return json.Marshal(bars(arg("startTime")/1000, arg("endTime")/1000+1, 1500, usdt, number))
	case "api.bybit.com/v5/market/index-price-kline":
		list := bars(arg("start")/1000, arg("end")/1000+1, 1000, usdt, quoted)
		return json.Marshal(map[string]any{"retCode": 0, "result": map[string]any{"list": list}})
	case "www.okx.com/api/v5/market/history-index-candles":
		list := bars(arg("before")/1000+1, arg("after")/1000, 100, usdt, quoted)
		return json.Marshal(map[string]any{"code": "0", "data": list})
	case "futures.kraken.com/api/charts/v1/spot/PF_XAUUSD/15m":
		candles := []map[string]any{}
		for _, b := range bars(arg("from"), arg("to"), 2000, dollars, number) {
			candles = append(candles, map[string]any{"time": b[0], "open": b[1], "high": b[2], "low": b[3], "close": b[4], "volume": "0"})
		}
		return json.Marshal(map[string]any{"candles": candles, "more_candles": false})
	case "api.exchange.coinbase.com/products/USDT-USD/candles":
		list := [][]float64{}
		for _, b := range bars(arg("start"), arg("end")+1, 300, dollars, number) {
			list = append(list, []float64{float64(b[0].(int64) / 1000), tether - 0.0001, tether + 0.0001, tether, tether, 12})
		}
		return json.Marshal(list)
	}
	panic(address)
}

// Read by the clock, the last four hours before Monday would be those of a market
// that had stopped, with the contract 9 dollars away from where it traded.
func TestADayThatEndedEarly(t *testing.T) {
	w := &world{premium: 1.0015}
	start := utc(2026, 12, 27, 22, 0)
	b, err := read(t.Context(), w.get, start.Add(-Lookback), start)
	if err != nil {
		t.Fatal(err)
	}
	r := b.Factor(start)
	if !near(r.Factor, 1/1.0015) || len(r.Each) != 4 {
		t.Errorf("×%.6f from %v, want ×%.6f", r.Factor, r.Each, 1/1.0015)
	}
	if !r.From.Equal(utc(2026, 12, 24, 14, 45)) || !r.To.Equal(utc(2026, 12, 24, 18, 45)) || r.Still != 13 {
		t.Errorf("read from %s to %s, %d left out", r.From, r.To, r.Still)
	}
}

func TestTheDaysMissed(t *testing.T) {
	w := &world{premium: 1.0015}
	d := &Days{get: w.get}
	d.Set(utc(2026, 12, 23, 22, 0), 0.9983)
	saved := map[string]float64{}
	save := func(start time.Time, k float64) { saved[Date(start).Format(time.DateOnly)] = k }
	at := func(now time.Time) {
		t.Helper()
		if err := d.update(t.Context(), now, save); err != nil {
			t.Error(err)
		}
	}
	at(utc(2026, 12, 27, 22, 0))
	if w.asked != 0 || len(saved) != 0 {
		t.Errorf("asked %d times before the quarter hour was out", w.asked)
	}
	at(utc(2026, 12, 30, 22, 5))
	if len(saved) != 4 || !near(saved["2026-12-28"], 1/1.0015) || !near(saved["2026-12-31"], 1/1.0015) {
		t.Errorf("saved %v", saved)
	}
	if got := d.Price(utc(2026, 12, 31, 9, 0), 3605.40); got != gold {
		t.Errorf("%v at spot", got)
	}
	asked := w.asked
	at(utc(2026, 12, 31, 20, 0))
	if w.asked != asked {
		t.Error("asked again within the day")
	}
}

// Run waits for the day, tries every minute while it cannot be worked out, and
// before gold trades again lets the day before's factor stand in.
func TestADayThatCannotBeWorkedOut(t *testing.T) {
	const before = 0.9983
	for _, c := range []struct {
		name    string
		premium float64
		down    []string
		want    float64
	}{
		{"all of them answer", 1.0015, nil, 1 / 1.0015},
		{"two indices are enough", 1.0015, []string{"bybit", "okx"}, 1 / 1.0015},
		{"one is not", 1.0015, []string{"indexPriceKlines", "bybit", "okx"}, before},
		{"without USDT's price only Kraken's is in dollars", 1.0015, []string{"coinbase"}, before},
		{"without the contract there is nothing to bring", 1.0015, []string{"/klines"}, before},
		{"a leap is not believed", 1.02, nil, before},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				until := func(at time.Time) { time.Sleep(time.Until(at)); synctest.Wait() }
				until(utc(2026, 12, 27, 20, 0))
				w := &world{premium: c.premium, down: c.down}
				d := &Days{get: w.get}
				d.Set(utc(2026, 12, 23, 22, 0), before)
				var saved []time.Time
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				go d.Run(ctx, func(start time.Time, k float64) { saved = append(saved, time.Now()) })

				until(utc(2026, 12, 27, 22, 0))
				if w.asked != 0 {
					t.Errorf("asked %d times before the day opened", w.asked)
				}
				until(utc(2026, 12, 28, 9, 0))
				if got := d.At(time.Now()); !near(got, c.want) || len(saved) != 1 {
					t.Fatalf("×%.6f, want ×%.6f; saved %v", got, c.want, saved)
				}
				if by := utc(2026, 12, 27, 23, 0); !saved[0].Before(by) || c.want == before && saved[0].Before(by.Add(-15*time.Minute)) {
					t.Errorf("settled at %s", saved[0])
				}
			})
		})
	}
}
