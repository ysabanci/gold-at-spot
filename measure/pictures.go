package main

import (
	"fmt"
	"html"
	"math"
	"slices"
	"strings"
	"time"

	goldspot "github.com/ysabanci/gold-at-spot"
)

// look is the colours a picture is drawn in, on GitHub's light page or its dark one.
type look struct{ name, page, ink, second, grid, axis, blue, gray string }

var looks = []look{
	{"light", "#ffffff", "#191919", "#666666", "#e7e7e7", "#c2c2c2", "#257de0", "#8c8c8c"},
	{"dark", "#0d1117", "#efefef", "#9c9c9c", "#2a2f36", "#484e56", "#338ced", "#8c8c8c"},
}

// pictures are the files in docs/img by their names, in both languages and looks.
func pictures() map[string]string {
	out := map[string]string{}
	for _, lang := range []string{"en", "tr"} {
		for _, l := range looks {
			for name, draw := range map[string]func(*sheet){"week": week, "eve": eve, "year": year} {
				s := &sheet{look: l, lang: lang}
				draw(s)
				out[fmt.Sprintf("docs/img/%s-%s-%s.svg", name, lang, l.name)] = s.svg()
			}
		}
	}
	return out
}

/* ── a sheet to draw on ─────────────────────────────────────────────────── */

type sheet struct {
	look
	lang string
	w, h float64
	b    strings.Builder
}

func (s *sheet) add(format string, a ...any) { fmt.Fprintf(&s.b, format+"\n", a...) }

// say is a text in the sheet's language.
func (s *sheet) say(en, tr string) string {
	if s.lang == "tr" {
		return tr
	}
	return en
}

func (s *sheet) svg() string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" font-family="system-ui,-apple-system,'Segoe UI',sans-serif" font-size="13" lang="%s">`+"\n%s</svg>\n", s.w, s.h, s.lang, s.b.String())
}

// text writes t at x, y; how is SVG's own words for its look, second ink unless it says.
func (s *sheet) text(x, y float64, t, how string) {
	if !strings.Contains(how, "fill=") {
		how += fmt.Sprintf(` fill="%s"`, s.second)
	}
	s.add(`<text x="%.1f" y="%.1f" %s>%s</text>`, x, y, strings.TrimSpace(how), html.EscapeString(t))
}

func (s *sheet) strong() string { return fmt.Sprintf(`font-weight="600" fill="%s"`, s.ink) }

func (s *sheet) title(t, sub string) {
	s.text(0, 17, t, `font-size="17" `+s.strong())
	s.text(0, 38, sub, "")
}

func (s *sheet) rule(x1, y1, x2, y2 float64, colour string) {
	s.add(`<path d="M%.1f %.1fL%.1f %.1f" stroke="%s"/>`, x1, y1, x2, y2, colour)
}

// line joins points already on the sheet.
func (s *sheet) line(pts [][2]float64, colour string) {
	s.add(`<path d="%s" fill="none" stroke="%s" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`, path(pts), colour)
}

func path(pts [][2]float64) string {
	var b strings.Builder
	for i, p := range pts {
		b.WriteString(map[bool]string{true: "M", false: "L"}[i == 0])
		fmt.Fprintf(&b, "%.1f %.1f", p[0], p[1])
	}
	return b.String()
}

func (s *sheet) dot(x, y float64, colour string) {
	s.add(`<circle cx="%.1f" cy="%.1f" r="5" fill="%s" stroke="%s" stroke-width="2"/>`, x, y, colour, s.page)
}

// levels draws the lines across from left to right, the one at zero a shade stronger,
// and says what each is worth.
func (s *sheet) levels(left, right float64, y func(float64) float64, at []float64, say func(float64) string) {
	for _, v := range at {
		colour := s.grid
		if v == 0 {
			colour = s.axis
		}
		s.rule(left, y(v), right, y(v), colour)
		s.text(left-8, y(v)+4, say(v), `text-anchor="end"`)
	}
}

func between(lo, hi, from, to float64) func(float64) float64 {
	return func(v float64) float64 { return from + (v-lo)/(hi-lo)*(to-from) }
}

/* ── the week ───────────────────────────────────────────────────────────── */

// week is the contract over spot through the recording, as it comes and with the
// factor. The hours gold was shut are left out.
func week(s *sheet) {
	s.w, s.h = 760, 312
	raw, fixed := off(asItComes), off(goldspot.New().At)
	s.title(s.say("Dollars above spot gold", "Spot altının kaç dolar üstünde"),
		s.say("21 to 28 December 2026, while gold traded; the median of every five minutes", "21–28 Aralık 2026, altının işlem gördüğü saatler; beşer dakikanın ortancası"))
	const left, right, top, bottom, shut = 40.0, 584.0, 60.0, 276.0, 66.0
	y := between(-2.5, 8.5, bottom, top)
	s.levels(left, right, y, []float64{-2, 0, 2, 4, 6, 8}, func(v float64) string {
		t := fmt.Sprintf("$%g", math.Abs(v))
		if s.lang == "tr" {
			t = fmt.Sprintf("%g\u00a0$", math.Abs(v))
		}
		if v < 0 {
			return "−" + t
		}
		return map[bool]string{true: "0", false: t}[v == 0]
	})
	days := byDay(raw)
	step := (right - left - shut) / float64(count(days))
	for i, ps := range [][]point{raw, fixed} {
		x, end := left, [2]float64{}
		for n, d := range byDay(ps) {
			if n == len(days)-1 {
				if i == 0 {
					s.text(x+shut/2, y(3)-4, s.say("shut for", "76 saat"), `text-anchor="middle"`)
					s.text(x+shut/2, y(3)+12, s.say("76 hours", "kapalı"), `text-anchor="middle"`)
				}
				x += shut
			}
			if i == 0 {
				s.rule(x, top, x, bottom, s.grid)
				s.text(x+3, bottom+18, d.date.Format("2")+map[bool]string{true: s.say(" December", " Aralık")}[n == len(days)-1], "")
			}
			var pts [][2]float64
			for _, v := range d.v {
				pts = append(pts, [2]float64{x, y(v)})
				x += step
			}
			s.line(pts, []string{s.gray, s.blue}[i])
			end = pts[len(pts)-1]
		}
		s.dot(end[0], end[1], []string{s.gray, s.blue}[i])
		s.text(end[0]+14, end[1]-2, []string{s.say("The contract", "Kontrat"), s.say("With the day's factor", "Günün çarpanıyla")}[i], s.strong())
		s.text(end[0]+14, end[1]+14, fmt.Sprintf(s.say("typically %s off", "tipik fark %s"), dollars(s.lang, size(ps, 0.5))), "")
	}
}

type trading struct {
	date time.Time
	v    []float64
}

// byDay is the median of every five minutes, trading day by trading day.
func byDay(ps []point) (out []trading) {
	var five []float64
	var slot time.Time
	flush := func() {
		if len(five) > 0 {
			d := &out[len(out)-1]
			slices.Sort(five)
			d.v, five = append(d.v, five[len(five)/2]), nil
		}
	}
	for _, p := range ps {
		// A trading day begins at 22:00 UTC the evening before, in winter.
		date := p.at.Add(2 * time.Hour).Truncate(24 * time.Hour)
		if at := p.at.Truncate(5 * time.Minute); !at.Equal(slot) {
			flush()
			slot = at
		}
		if len(out) == 0 || !out[len(out)-1].date.Equal(date) {
			out = append(out, trading{date: date})
		}
		five = append(five, p.v)
	}
	flush()
	return out
}

func count(days []trading) (n int) {
	for _, d := range days {
		n += len(d.v)
	}
	return n
}

/* ── Christmas Eve ──────────────────────────────────────────────────────── */

// eve is how much the indices moved through 24 December, and the two ways of taking
// the last four hours of it.
func eve(s *sheet) {
	s.w, s.h = 760, 336
	s.title(s.say("Christmas Eve: when gold stops trading, the indices stop moving", "Noel arifesi: altın durunca endeksler de kıpırdamıyor"),
		s.say("Their move in each quarter hour, in ten-thousandths of the price; the hours are New York's", "Her çeyrek saatteki oynamaları, fiyatın on binde kaçı; saatler New York saati"))
	const left, right, top, bottom, hours = 30.0, 660.0, 84.0, 300.0, 9.0
	from := time.Date(2026, 12, 24, 13, 0, 0, 0, time.UTC) // 08:00 in New York
	stop := time.Date(2026, 12, 24, 18, 45, 0, 0, time.UTC)
	x := func(t time.Time) float64 { return left + t.Sub(from).Hours()/hours*(right-left) }
	y := between(0, 36, bottom, top)
	s.levels(left, right, y, []float64{0, 10, 20, 30}, func(v float64) string { return fmt.Sprintf("%g", v) })
	for i, key := range []string{s.say("gold trades", "altın işlem görüyor"), s.say("gold stands still", "altın duruyor")} {
		at := left + float64(i)*160
		s.add(`<rect x="%.1f" y="52" width="10" height="10" rx="2" fill="%s"/>`, at, []string{s.blue, s.gray}[i])
		s.text(at+16, 61, key, "")
	}
	for _, p := range lines(movesCSV, 1) {
		if p.at.Before(from) || !p.at.Before(from.Add(hours*time.Hour)) {
			continue
		}
		colour := s.blue
		if !p.at.Before(stop) {
			colour = s.gray
		}
		l, r, t := x(p.at)+1, x(p.at.Add(15*time.Minute))-1, y(p.v)
		c := min(4, bottom-t) // the corners' radius
		s.add(`<path d="M%.1f %.1fV%.1fq0 -%.1f %.1f -%.1fH%.1fq%.1f 0 %.1f %.1fV%.1fZ" fill="%s"/>`, l, bottom, t+c, c, c, c, r-c, c, c, c, bottom, colour)
	}
	for h := 8; h < 17; h += 2 {
		s.text(x(from.Add(time.Duration(h-8)*time.Hour)), bottom+18, fmt.Sprintf("%02d:00", h), `text-anchor="middle"`)
	}
	s.add(`<path d="M%.1f %.1fH%.1f" stroke="%s" stroke-width="1.5" stroke-dasharray="6 4"/>`, left, y(5), right, s.second)
	s.text(right+8, y(5)-3, s.say("5 and up:", "5 ve üstü:"), "")
	s.text(right+8, y(5)+13, s.say("open", "açık"), "")

	// A bracket over four hours, and what they give the next trading day.
	four := func(end time.Time, at float64, name string, k float64) {
		l, r, h := x(end.Add(-4*time.Hour))+1, x(end)-1, y(at)
		s.add(`<path d="M%.1f %.1fv-6H%.1fv6" fill="none" stroke="%s" stroke-width="1.5"/>`, l, h, r, s.ink)
		e := size(since(off(func(time.Time) float64 { return k }), monday), 0.5)
		s.text(l, h-28, name, s.strong())
		s.text(l, h-12, fmt.Sprintf(s.say("the next day typically %s off", "ertesi işlem günü tipik fark %s"), dollars(s.lang, e)), "")
	}
	four(stop, 31.5, s.say("The last four hours gold traded", "Altının işlem gördüğü son dört saat"), goldspot.New().At(monday))
	four(time.Date(2026, 12, 24, 22, 0, 0, 0, time.UTC), 20.5, s.say("The last four by the clock", "Saate göre son dört saat"), byClock)
}

/* ── the year ───────────────────────────────────────────────────────────── */

// year is how far the contract was from spot on every day of its first year.
func year(s *sheet) {
	s.w, s.h = 760, 286
	s.title(s.say("The gap does not stay the same", "Fark hep aynı kalmıyor"),
		s.say("The contract above spot gold day by day, in percent, December 2025 to December 2026", "Kontrat spot altının yüzde kaç üstünde, gün gün, Aralık 2025 – Aralık 2026"))
	const left, right, top, bottom = 48.0, 600.0, 56.0, 250.0
	first := time.Date(2025, 12, 12, 0, 0, 0, 0, time.UTC)
	last := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	at := between(0, last.Sub(first).Hours(), left, right)
	x := func(d time.Time) float64 { return at(d.Sub(first).Hours()) }
	y := between(-0.2, 0.45, bottom, top)
	percent := func(v float64, format string) string {
		if s.lang == "tr" {
			return comma("%" + fmt.Sprintf(format, v))
		}
		return fmt.Sprintf(format, v) + "%"
	}
	s.levels(left, right, y, []float64{-0.2, 0, 0.2, 0.4}, func(v float64) string {
		if v < 0 {
			return "−" + percent(-v, "%.1f")
		}
		return map[bool]string{true: "0", false: percent(v, "%.1f")}[v == 0]
	})
	months := strings.Fields(s.say("Jan Mar May Jul Sep Nov", "Oca Mar May Tem Eyl Kas"))
	for i, m := range months {
		s.text(x(time.Date(2026, time.Month(1+2*i), 1, 0, 0, 0, 0, time.UTC)), bottom+20, m, `text-anchor="middle"`)
	}
	days := goldspot.New()
	var pts [][2]float64
	var most point
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		start, open := goldspot.Opens(d)
		if !open {
			continue
		}
		above := (1/days.At(start) - 1) * 100
		if above > most.v {
			most = point{d, above}
		}
		pts = append(pts, [2]float64{x(d), y(above)})
	}
	s.add(`<path d="%sL%.1f %.1fL%.1f %.1fZ" fill="%s" fill-opacity="0.1"/>`, path(pts), right, y(0), left, y(0), s.blue)
	s.line(pts, s.blue)
	s.dot(x(most.at), y(most.v), s.blue)
	s.text(x(most.at)+12, y(most.v)+1, percent(most.v, "%.2f"), s.strong())
	end := pts[len(pts)-1]
	s.dot(end[0], end[1], s.blue)
	now := 1/days.At(monday) - 1
	s.text(end[0]+14, end[1]-2, percent(now*100, "%.2f"), s.strong())
	s.text(end[0]+14, end[1]+14, fmt.Sprintf(s.say("%s an ounce", "ons başına %s"), dollars(s.lang, now*ounce)), "")
}
