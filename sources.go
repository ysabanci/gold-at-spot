package goldspot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	quarter = 15 * 60 // the bars everything is read in, in seconds
	day     = 24 * time.Hour
)

// bar is a quarter hour of a price.
type bar struct{ high, low, close float64 }

// source is a public address that gives a price's quarter hours. None of them
// asks for a key or an account.
type source struct {
	name   string
	tether bool          // its gold is in USDT, not in dollars
	since  time.Time     // it is not asked about the days before
	page   time.Duration // how much one answer holds
	url    func(from, to int64) string
	read   func(body []byte) (map[int64]bar, error)
}

// contract is the price a factor is for.
var contract = source{name: "contract", page: 15 * day, read: rows,
	url: func(from, to int64) string {
		return fmt.Sprintf("https://fapi.binance.com/fapi/v1/klines?symbol=XAUUSDT&interval=15m&startTime=%d&endTime=%d&limit=1500", from*1000, to*1000-1)
	}}

// indices are what each exchange says gold is worth: the price its own gold
// contract is held to, put together from the spot market.
var indices = []source{
	{name: "kraken", since: date(2026, 8, 5), page: 7 * day,
		url: func(from, to int64) string {
			return fmt.Sprintf("https://futures.kraken.com/api/charts/v1/spot/PF_XAUUSD/15m?from=%d&to=%d", from, to)
		},
		read: func(body []byte) (map[int64]bar, error) {
			var v struct {
				Candles []struct {
					Time             int64
					High, Low, Close string
				}
			}
			err := json.Unmarshal(body, &v)
			out := map[int64]bar{}
			for _, c := range v.Candles {
				out[c.Time/1000] = bar{num(c.High), num(c.Low), num(c.Close)}
			}
			return out, err
		}},
	{name: "binance", tether: true, page: 15 * day, read: rows,
		url: func(from, to int64) string {
			return fmt.Sprintf("https://fapi.binance.com/fapi/v1/indexPriceKlines?pair=XAUUSDT&interval=15m&startTime=%d&endTime=%d&limit=1500", from*1000, to*1000-1)
		}},
	{name: "bybit", tether: true, since: date(2026, 5, 1), page: 10 * day,
		url: func(from, to int64) string {
			return fmt.Sprintf("https://api.bybit.com/v5/market/index-price-kline?category=linear&symbol=XAUUSDT&interval=15&start=%d&end=%d&limit=1000", from*1000, to*1000-1)
		},
		read: func(body []byte) (map[int64]bar, error) {
			var v struct {
				Result struct{ List json.RawMessage }
			}
			if err := json.Unmarshal(body, &v); err != nil {
				return nil, err
			}
			return rows(v.Result.List)
		}},
	// A hundred bars to an answer: the year in days.txt was read without it.
	{name: "okx", tether: true, since: date(2026, 12, 18), page: day,
		url: func(from, to int64) string {
			return fmt.Sprintf("https://www.okx.com/api/v5/market/history-index-candles?instId=XAU-USDT&bar=15m&before=%d&after=%d&limit=100", from*1000-1, to*1000)
		},
		read: func(body []byte) (map[int64]bar, error) {
			var v struct{ Data json.RawMessage }
			if err := json.Unmarshal(body, &v); err != nil {
				return nil, err
			}
			return rows(v.Data)
		}},
}

// usdt is what a USDT is worth in dollars, on Coinbase.
var usdt = source{name: "coinbase", page: 3 * day,
	url: func(from, to int64) string {
		return fmt.Sprintf("https://api.exchange.coinbase.com/products/USDT-USD/candles?granularity=900&start=%d&end=%d", from, to-1)
	},
	read: func(body []byte) (map[int64]bar, error) {
		var v [][]float64 // the time in seconds, then low, high, open, close
		err := json.Unmarshal(body, &v)
		out := map[int64]bar{}
		for _, c := range v {
			if len(c) >= 5 {
				out[int64(c[0])] = bar{high: c[2], low: c[1], close: c[4]}
			}
		}
		return out, err
	}}

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// rows reads bars written as [time in ms, open, high, low, close, …], the figures
// in quotes or not.
func rows(body []byte) (map[int64]bar, error) {
	var v [][]any
	err := json.Unmarshal(body, &v)
	out := map[int64]bar{}
	for _, c := range v {
		if len(c) >= 5 {
			out[int64(num(c[0]))/1000] = bar{num(c[2]), num(c[3]), num(c[4])}
		}
	}
	return out, err
}

func num(v any) float64 {
	switch v := v.(type) {
	case float64:
		return v
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}
	return 0
}

// fetch reads s between from and to, page after page.
func (s source) fetch(ctx context.Context, get getter, from, to time.Time) (map[int64]bar, error) {
	if from.Before(s.since) {
		from = s.since
	}
	out := map[int64]bar{}
	for ; from.Before(to); from = from.Add(s.page) {
		end := from.Add(s.page)
		if end.After(to) {
			end = to
		}
		body, err := get(ctx, s.url(from.Unix(), end.Unix()))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
		bars, err := s.read(body)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
		for t, b := range bars {
			if b.close > 0 {
				out[t] = b
			}
		}
	}
	return out, nil
}

// Contract is the contract's price now.
func Contract(ctx context.Context) (float64, error) {
	body, err := get(ctx, "https://fapi.binance.com/fapi/v1/ticker/price?symbol=XAUUSDT")
	if err != nil {
		return 0, err
	}
	var v struct{ Price string }
	if err := json.Unmarshal(body, &v); err != nil {
		return 0, err
	}
	return num(v.Price), nil
}

// getter reads one address.
type getter func(ctx context.Context, url string) ([]byte, error)

var client = &http.Client{Timeout: 20 * time.Second}

// get is the getter outside the tests. An exchange that is asked too fast says no
// for a moment, so it asks three times.
func get(ctx context.Context, url string) (body []byte, err error) {
	for try := range 3 {
		if try > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(2 * time.Second):
			}
		}
		if body, err = once(ctx, url); err == nil {
			return body, nil
		}
	}
	return nil, err
}

func once(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gold-at-spot")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 4<<20)) // none is near a megabyte
}
