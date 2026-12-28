package goldspot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
)

const (
	// minIndices is how many indices a factor needs.
	minIndices = 2
	// maxStep is the largest change from one day to the next that is believed. The
	// largest of the first year was 0.34 %.
	maxStep = 0.006
	// patience is how many minutes in a row a day may fail before the day before's
	// factor stands in for it. The market pauses for the hour after 17:00 New York
	// while the contract trades on; a factor that came later than that would move
	// the chart under its reader, so the stand-in stays for the whole day.
	patience = 50
)

// Run works out each day's factor as the day opens, first the ones missed since the
// last, until ctx ends. Every new one is given to save: a program that puts them
// back with Set shows the same prices after a restart.
func (d *Days) Run(ctx context.Context, save func(start time.Time, k float64)) {
	minute := time.NewTicker(time.Minute)
	defer minute.Stop()
	for tries := 1; ; tries++ {
		switch err := d.Update(ctx, save); {
		case err == nil:
			tries = 0
		case ctx.Err() != nil:
			return
		case tries == 1:
			log.Printf("goldspot: %v; trying again", err)
		case tries == patience:
			last, k := d.Last()
			log.Printf("goldspot: %v; the day before's ×%.6f stands in", err, k)
			d.Set(after(last), k)
			save(after(last), k)
			tries = 0
		}
		select {
		case <-ctx.Done():
			return
		case <-minute.C:
		}
	}
}

// Update works out the days that have opened since the last one known. It stops at
// the first that cannot be, and says why.
func (d *Days) Update(ctx context.Context, save func(start time.Time, k float64)) error {
	return d.update(ctx, time.Now(), save)
}

func (d *Days) update(ctx context.Context, now time.Time, save func(start time.Time, k float64)) error {
	last, k := d.Last()
	next := after(last)
	// A minute past the opening the quarter hour before it is out.
	opened := func(start time.Time) bool { return !now.Before(start.Add(time.Minute)) }
	if !opened(next) {
		return nil
	}
	b, err := read(ctx, d.get, next.Add(-Lookback), now)
	if err != nil {
		return err
	}
	for ; opened(next); next = after(next) {
		r := b.Factor(next)
		switch {
		case len(r.Each) < minIndices:
			err = fmt.Errorf("%d of the indices answered", len(r.Each))
		case r.Factor < k*(1-maxStep) || r.Factor > k*(1+maxStep):
			err = fmt.Errorf("×%.6f is too far from the day before's ×%.6f", r.Factor, k)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", Date(next).Format(time.DateOnly), errors.Join(append(b.Failed, err)...))
		}
		k = r.Factor
		d.Set(next, k)
		save(next, k)
	}
	return nil
}
