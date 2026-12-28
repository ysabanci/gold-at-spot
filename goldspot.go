// Package goldspot brings a free gold price to where spot gold is.
//
// Binance's XAUUSDT perpetual is live, has a history and candles of the real
// market's shape, and costs nothing. It does not stand at spot's price, though:
// over its first year it was between 0.40 % above it and 0.12 % below, about six
// dollars above in December 2026. A level read off its chart is as far from the
// same level at a broker.
//
// So every trading day has one factor the contract's prices are multiplied by:
// what the exchanges' public gold indices were to the contract over the last four
// hours the market was open before that day began. It is fixed while the day
// lasts, so a candle keeps its shape and none is redrawn under its reader.
//
//	days := goldspot.New()              // the days in days.txt
//	go days.Run(ctx, save)              // and each one after them as it opens
//	days.Price(time.Now(), 3606.06)     // 3600.65
package goldspot

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// table is a trading day and its factor to a line, from the contract's first,
// 12 December 2025. "goldspot -table" makes it again.
//
//go:embed days.txt
var table string

// Days are the factors, day after day.
type Days struct {
	mu     sync.RWMutex
	starts []int64 // when each day opens, in Unix seconds, in order
	k      []float64
	get    getter
}

// New returns the days in days.txt.
func New() *Days {
	d := &Days{get: get}
	for line := range strings.Lines(table) {
		date, k, _ := strings.Cut(strings.TrimSpace(line), " ")
		day, err := time.Parse(time.DateOnly, date)
		f, ferr := strconv.ParseFloat(k, 64)
		start, open := Opens(day)
		if err != nil || ferr != nil || !open {
			panic(fmt.Sprintf("goldspot: days.txt: %q", line)) // the tests read it
		}
		d.Set(start, f)
	}
	return d
}

// Set gives the day that opens at start its factor.
func (d *Days) Set(start time.Time, k float64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, found := slices.BinarySearch(d.starts, start.Unix())
	if found {
		d.k[i] = k
		return
	}
	d.starts = slices.Insert(d.starts, i, start.Unix())
	d.k = slices.Insert(d.k, i, k)
}

// At is what the contract's price at t is multiplied by. While the market is shut
// that is the last day's factor, and before the first day it is the first one's.
func (d *Days) At(t time.Time) float64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if len(d.k) == 0 {
		return 1
	}
	i := sort.Search(len(d.starts), func(i int) bool { return d.starts[i] > t.Unix() })
	return d.k[max(i-1, 0)]
}

// Price is the contract's price p at t brought to spot, to the cent as gold is
// quoted.
func (d *Days) Price(t time.Time, p float64) float64 {
	return math.Round(p*d.At(t)*100) / 100
}

// Last is the newest day, by when it opens, and its factor.
func (d *Days) Last() (start time.Time, k float64) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	n := len(d.k) - 1
	if n < 0 {
		return time.Time{}, 1
	}
	return time.Unix(d.starts[n], 0).UTC(), d.k[n]
}
