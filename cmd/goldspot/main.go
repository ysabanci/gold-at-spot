// Command goldspot shows gold's price at spot, and where a day's factor came from.
//
//	goldspot                   the contract now, the day's factor, spot
//	goldspot -day 2026-12-28   what that day's factor was read from
//	goldspot -table            every day's factor, as in days.txt
package main

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"slices"
	"time"

	goldspot "github.com/ysabanci/gold-at-spot"
)

func main() {
	date := flag.String("day", "", "show what this day's factor was read from, as 2026-12-28")
	table := flag.Bool("table", false, "work out every day's factor again (a few minutes)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	run := now
	switch {
	case *table:
		run = year
	case *date != "":
		run = func(ctx context.Context) error { return oneDay(ctx, *date) }
	}
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "goldspot:", err)
		os.Exit(1)
	}
}

func now(ctx context.Context) error {
	days := goldspot.New()
	if err := days.Update(ctx, func(time.Time, float64) {}); err != nil {
		return err
	}
	p, err := goldspot.Contract(ctx)
	if err != nil {
		return err
	}
	start, k := days.Last()
	fmt.Printf("contract  %9.2f   Binance XAUUSDT, now\n", p)
	fmt.Printf("factor    ×%.6f  for %s\n", k, goldspot.Date(start).Format("Monday 2 January 2006"))
	fmt.Printf("spot      %9.2f\n", days.Price(time.Now(), p))
	return nil
}

func oneDay(ctx context.Context, date string) error {
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return err
	}
	start, open := goldspot.Opens(d)
	if !open {
		return fmt.Errorf("%s is not a trading day", date)
	}
	b, err := goldspot.Read(ctx, start.Add(-goldspot.Lookback), start)
	if err != nil {
		return err
	}
	const at = "Mon 2 Jan 15:04"
	r := b.Factor(start)
	fmt.Printf("%s opens %s UTC\n", date, start.Format(at))
	fmt.Printf("read from  %s to %s\n", r.From.Format(at), r.To.Format(at))
	if r.Still > 0 {
		fmt.Printf("left out   %d quarter hours after it: open by the calendar, but gold stood still\n", r.Still)
	}
	for _, name := range slices.Sorted(maps.Keys(r.Each)) {
		fmt.Printf("%-9s  ×%.6f\n", name, r.Each[name])
	}
	for _, err := range b.Failed {
		fmt.Println("no answer ", err)
	}
	fmt.Printf("factor     ×%.6f\n", r.Factor)
	return nil
}

func year(ctx context.Context) error {
	first := time.Date(2025, 12, 12, 0, 0, 0, 0, time.UTC)
	b, err := goldspot.Read(ctx, first.AddDate(0, 0, -1), time.Now())
	if err != nil {
		return err
	}
	for d := first; ; d = d.AddDate(0, 0, 1) {
		start, open := goldspot.Opens(d)
		if start.After(time.Now()) {
			return nil
		}
		if open {
			fmt.Printf("%s %.6f\n", d.Format(time.DateOnly), b.Factor(start).Factor)
		}
	}
}
