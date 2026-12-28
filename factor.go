package goldspot

import (
	"context"
	"slices"
	"time"
)

const (
	// wanted is how many open quarter hours a factor is read from, four hours of
	// them, and enough how few of one index still count.
	wanted, enough = 16, 8
	// Lookback is how far before the day they may lie: over Christmas 2026 the
	// market was shut for 76 hours.
	Lookback = 6 * day
	// openMove is how much, in ten-thousandths of the price, the indices move in a
	// quarter hour while gold trades. They move 6 or more in 97 of 100 of those, and
	// 2 or less in 95 of 100 while it is shut (measure/moves.csv).
	openMove = 5.0
)

// Bars are the quarter hours that factors are read from.
type Bars struct {
	contract map[int64]bar
	index    map[string]map[int64]bar // by the source's name
	inUSDT   map[string]bool
	usdt     map[int64]bar
	Failed   []error // the sources that gave nothing
}

// Read asks for the quarter hours between from and to. An index that does not
// answer is left out and said in Failed; the contract has to.
func Read(ctx context.Context, from, to time.Time) (*Bars, error) { return read(ctx, get, from, to) }

func read(ctx context.Context, get getter, from, to time.Time) (*Bars, error) {
	b := &Bars{index: map[string]map[int64]bar{}, inUSDT: map[string]bool{}}
	var err error
	if b.contract, err = contract.fetch(ctx, get, from, to); err != nil {
		return nil, err
	}
	if b.usdt, err = usdt.fetch(ctx, get, from, to); err != nil {
		b.Failed = append(b.Failed, err)
	}
	for _, s := range indices {
		bars, err := s.fetch(ctx, get, from, to)
		if err != nil {
			b.Failed = append(b.Failed, err)
			continue
		}
		b.index[s.name], b.inUSDT[s.name] = bars, s.tether
	}
	return b, nil
}

// Reading is a day's factor and what it was read from.
type Reading struct {
	Factor   float64            // the middle one of Each
	Each     map[string]float64 // what each index was to the contract
	From, To time.Time          // from the first quarter hour's start to the last one's end
	Still    int                // quarter hours passed over: open by the calendar, but gold stood still
}

// Factor reads the factor of the day that opens at start: going back from there, the
// last sixteen quarter hours the market was open in, each index over the contract
// in every one of them, and the middle of those.
func (b *Bars) Factor(start time.Time) Reading {
	r := Reading{Each: map[string]float64{}, To: start}
	ratios := map[string][]float64{}
	for t, n := start.Unix()-quarter, 0; n < wanted && t > start.Add(-Lookback).Unix(); t -= quarter {
		own := b.contract[t].close
		if own <= 0 || shut(time.Unix(t, 0)) {
			continue
		}
		if !b.open(t) {
			r.Still++
			continue
		}
		if n++; n == 1 {
			r.To = time.Unix(t+quarter, 0).UTC()
		}
		r.From = time.Unix(t, 0).UTC()
		for name, bars := range b.index {
			if gold := bars[t].close * b.dollars(name, t); gold > 0 {
				ratios[name] = append(ratios[name], gold/own)
			}
		}
	}
	var ks []float64
	for name, rs := range ratios {
		if len(rs) >= enough {
			r.Each[name] = median(rs)
			ks = append(ks, r.Each[name])
		}
	}
	r.Factor = median(ks)
	return r
}

// open reports whether gold traded in the quarter hour at t. The calendar does not
// know the days that end early and the contract trades on through all of them, but
// the indices give it away: they stop moving. The quarter hours on either side are
// asked too, so that one odd print of a shut market does not open it.
func (b *Bars) open(t int64) bool {
	var moves []float64
	for _, at := range []int64{t - quarter, t, t + quarter} {
		var ms []float64
		for _, bars := range b.index {
			if q, ok := bars[at]; ok {
				ms = append(ms, (q.high-q.low)/q.close*1e4)
			}
		}
		if len(ms) > 0 {
			moves = append(moves, median(ms))
		}
	}
	return median(moves) >= openMove
}

// dollars is what the unit an index is in was worth at t: a dollar, or a USDT by its
// last price of the two hours before. 0 is not known.
func (b *Bars) dollars(index string, t int64) float64 {
	if !b.inUSDT[index] {
		return 1
	}
	for at := t; at > t-2*3600; at -= quarter {
		if q, ok := b.usdt[at]; ok {
			return q.close
		}
	}
	return 0
}

// median is the middle of vs, the mean of the middle two when they are even; 0 of
// none.
func median(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(vs))
	m := len(s) / 2
	if len(s)%2 == 0 {
		return (s[m-1] + s[m]) / 2
	}
	return s[m]
}
