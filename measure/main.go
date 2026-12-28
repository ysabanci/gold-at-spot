// Command measure works out how far the contract was from spot gold, as it comes
// and with each day's factor, and draws the pictures in docs/img.
//
//	go run ./measure
//
// ratio.csv is what it measures against, a line for every recorded minute gold
// traded in from 21 to 28 December 2026: the median of eleven public sources of its
// spot price over the contract's price, and the same of the seven among them that no
// factor is read from. moves.csv is how much the exchanges' indices moved in each
// quarter hour, in ten-thousandths of the price.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	goldspot "github.com/ysabanci/gold-at-spot"
)

var (
	//go:embed ratio.csv
	ratioCSV string
	//go:embed moves.csv
	movesCSV string
)

const (
	// ounce is what the contract cost on average over the recording, in dollars. It
	// turns ratios into money.
	ounce = 3617.5
	// byClock is the factor 28 December gets when the last four hours before it are
	// taken by the clock, though gold had stopped trading in them.
	byClock = 0.999275
)

func main() {
	fmt.Print(table("en"), "\nagainst the seven sources no factor is read from: ", others("en"), "\n")
	for name, svg := range pictures() {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(svg), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

// point is a moment and a figure.
type point struct {
	at time.Time
	v  float64
}

// lines reads one column of a recording; its first is the time.
func lines(csv string, column int) (out []point) {
	for i, line := range strings.Split(strings.TrimSpace(csv), "\n") {
		if i == 0 {
			continue
		}
		cells := strings.Split(line, ",")
		t, err := time.Parse("2006-01-02T15:04Z", cells[0])
		f, ferr := strconv.ParseFloat(cells[column], 64)
		if err != nil || ferr != nil {
			log.Fatalf("line %d: %q", i+1, line)
		}
		out = append(out, point{t, f})
	}
	return out
}

// off is how many dollars above spot a factor k puts the contract, minute by minute.
func off(k func(time.Time) float64) []point { return offFrom(all, k) }

// The columns of ratio.csv.
const (
	all   = 1 // the eleven sources
	seven = 2 // those no factor is read from
)

func offFrom(sources int, k func(time.Time) float64) (out []point) {
	for _, p := range lines(ratioCSV, sources) {
		out = append(out, point{p.at, (k(p.at) - p.v) * ounce})
	}
	return out
}

func asItComes(time.Time) float64 { return 1 }

// size is how large the differences are: the one that a share q of them stays under.
func size(ps []point, q float64) float64 {
	vs := make([]float64, len(ps))
	for i, p := range ps {
		vs[i] = math.Abs(p.v)
	}
	slices.Sort(vs)
	return vs[min(int(q*float64(len(vs))), len(vs)-1)]
}

// monday is when gold opened again after Christmas.
var monday, _ = goldspot.Opens(time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC))

func since(ps []point, t time.Time) []point {
	return ps[slices.IndexFunc(ps, func(p point) bool { return !p.at.Before(t) }):]
}

// table is the README's, in its language.
func table(lang string) string {
	raw, fixed := off(asItComes), off(goldspot.New().At)
	var b strings.Builder
	head := []string{"| | The contract | With the day's factor |", "In a typical minute", "In 95 of 100 minutes, at most", "At worst", "In the first five minutes after Christmas"}
	if lang == "tr" {
		head = []string{"| | Kontrat | Günün çarpanıyla |", "Tipik bir dakikada", "100 dakikanın 95'inde en çok", "En kötü dakikada", "Noel'den sonraki ilk beş dakikada"}
	}
	fmt.Fprintf(&b, "%s\n|---|---:|---:|\n", head[0])
	for i, q := range []float64{0.5, 0.95, 1} {
		fmt.Fprintf(&b, "| %s | %s | **%s** |\n", head[i+1], dollars(lang, size(raw, q)), dollars(lang, size(fixed, q)))
	}
	fmt.Fprintf(&b, "| %s | %s | **%s** |\n", head[4], dollars(lang, size(since(raw, monday)[:5], 0.5)), dollars(lang, size(since(fixed, monday)[:5], 0.5)))
	return b.String()
}

// others is what the README says of the seven sources no factor is read from.
func others(lang string) string {
	ps := offFrom(seven, goldspot.New().At)
	say := "%s in a typical minute and %s in 95 of 100"
	if lang == "tr" {
		say = "tipik bir dakikada %s, 100 dakikanın 95'inde en çok %s"
	}
	return fmt.Sprintf(say, dollars(lang, size(ps, 0.5)), dollars(lang, size(ps, 0.95)))
}

func dollars(lang string, v float64) string {
	if lang == "tr" {
		return comma(fmt.Sprintf("%.2f\u00a0$", v)) // not to be parted at a line's end
	}
	return fmt.Sprintf("$%.2f", v)
}

func comma(s string) string { return strings.Replace(s, ".", ",", 1) }
