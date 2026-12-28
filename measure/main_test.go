package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// The pictures and the tables people read are the ones this program makes.
func TestWhatIsPublishedIsCurrent(t *testing.T) {
	for name, want := range pictures() {
		if got, err := os.ReadFile("../" + name); err != nil || string(got) != want {
			t.Errorf("%s is not what the recording gives (%v): go run ./measure", name, err)
		}
	}
	for name, lang := range map[string]string{"../README.md": "en", "../README.tr.md": "tr"} {
		got, err := os.ReadFile(name)
		if err != nil || !strings.Contains(string(got), table(lang)) {
			t.Errorf("%s does not have this table (%v):\n%s", name, err, table(lang))
		}
		// A paragraph's lines are broken where they fit, not by unicode's spaces.
		if text := strings.ReplaceAll(string(got), "\n", " "); !strings.Contains(text, others(lang)) {
			t.Errorf("%s does not say %q", name, others(lang))
		}
	}
}

// Whether gold traded can be told from the indices alone, by the rule in factor.go:
// the middle one of a quarter hour and its neighbours moved 5 or more. The pause
// after 17:00 New York is left out, being neither.
func TestTheIndicesTellOpenFromShut(t *testing.T) {
	stopped := time.Date(2026, 12, 24, 18, 45, 0, 0, time.UTC)
	began := time.Date(2026, 12, 27, 23, 0, 0, 0, time.UTC)
	ps := lines(movesCSV, 1)
	seen := 0
	for i, p := range ps {
		if p.at.Hour() == 22 {
			continue
		}
		var around []float64
		for _, q := range ps[max(i-1, 0):min(i+2, len(ps))] {
			around = append(around, q.v)
		}
		slices.Sort(around)
		middle := (around[(len(around)-1)/2] + around[len(around)/2]) / 2
		if open := p.at.Before(stopped) || !p.at.Before(began); open != (middle >= 5) {
			t.Errorf("%s: %v around it, open %v", p.at, around, open)
		}
		seen++
	}
	if seen != 617 {
		t.Errorf("%d quarter hours, the README says 617", seen)
	}
}
