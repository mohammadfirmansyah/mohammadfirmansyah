package main

import (
	"embed"
	"fmt"
	"html"
	"math"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// The colours of the display.
const (
	white = "#eafaff"
	ice   = "#a6ecff"
	cyan  = "#4fd8ff"
	line  = "#2d5466"
	dim   = "#8db0c0"
	amber = "#ffb95e"
	green = "#7dffb8"
	dark  = "#04090d"
)

// The lettering is turned into outlines, so a panel looks the same on every
// device and needs no font there.
//
//go:embed fonts/*.ttf
var fonts embed.FS

type face struct {
	id string
	f  *sfnt.Font
}

var (
	bold   = load("b", "ChakraPetch-Bold.ttf")
	semi   = load("s", "ChakraPetch-SemiBold.ttf")
	medium = load("m", "ChakraPetch-Medium.ttf")
	mono   = load("t", "ShareTechMono-Regular.ttf")
)

func load(id, name string) face {
	b, err := fonts.ReadFile("fonts/" + name)
	if err != nil {
		panic(err)
	}
	f, err := sfnt.Parse(b)
	if err != nil {
		panic(err)
	}
	return face{id, f}
}

type glyph struct {
	path             string
	advance, up, low float64 // in thousandths of the size; up and low from the line it stands on
}

var glyphs = map[string]glyph{}

func (f face) key(r rune) string { return fmt.Sprintf("%s%x", f.id, r) }

func (f face) has(r rune) bool {
	i, err := f.f.GlyphIndex(nil, r)
	return err == nil && i != 0
}

func (f face) glyph(r rune) glyph {
	key := f.key(r)
	if g, ok := glyphs[key]; ok {
		return g
	}
	em := fixed.I(1000)
	i, err := f.f.GlyphIndex(nil, r)
	if err != nil {
		panic(err)
	}
	adv, err := f.f.GlyphAdvance(nil, i, em, font.HintingNone)
	if err != nil {
		panic(err)
	}
	segments, err := f.f.LoadGlyph(&sfnt.Buffer{}, i, em, nil)
	if err != nil {
		panic(err)
	}
	g := glyph{advance: float64(adv) / 64}
	var b strings.Builder
	for k, s := range segments {
		if s.Op == sfnt.SegmentOpMoveTo && k > 0 {
			b.WriteByte('Z')
		}
		b.WriteByte("MLQC"[s.Op])
		for j := range []int{1, 1, 2, 3}[s.Op] {
			if j > 0 {
				b.WriteByte(' ')
			}
			y := float64(s.Args[j].Y) / 64
			g.up, g.low = min(g.up, y), max(g.low, y)
			fmt.Fprintf(&b, "%d %d", int(math.Round(float64(s.Args[j].X)/64)), int(math.Round(y)))
		}
	}
	if len(segments) > 0 {
		b.WriteByte('Z')
	}
	g.path = b.String()
	glyphs[key] = g
	return g
}

var plain = strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`, "–", "-", "—", "-", "…", "...", "•", "·", "×", "x", " ", " ")

// clean leaves out what the lettering cannot show, such as emoji. Names and
// descriptions of future projects may hold anything.
func (f face) clean(s string) string {
	var b strings.Builder
	gaps := false
	for _, r := range s {
		if f.has(r) {
			b.WriteRune(r)
			continue
		}
		for _, q := range plain.Replace(string(r)) {
			if f.has(q) {
				b.WriteRune(q)
			} else {
				b.WriteByte(' ')
				gaps = true
			}
		}
	}
	if !gaps {
		return b.String()
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// knows reports whether a text stays readable in this lettering: most of its
// letters have to be there.
func (f face) knows(s string) bool {
	here, all := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			all++
			if f.has(r) {
				here++
			}
		}
	}
	return here*10 > all*8
}

func (f face) width(s string, size, track float64) float64 {
	w := -track
	for _, r := range s {
		w += f.glyph(r).advance*size/1000 + track
	}
	return w
}

// fit makes s smaller until it is no wider than max, and cuts it when it
// would get smaller than least.
func (f face) fit(s string, size, least, track, max float64) (string, float64) {
	s = f.clean(s)
	for size > least && f.width(s, size, track) > max {
		size--
	}
	for r := []rune(s); len(r) > 1 && f.width(s, size, track) > max; {
		r = r[:len(r)-1]
		s = strings.TrimRight(string(r), " .,:;-") + "..."
	}
	return s, size
}

// wrap breaks s into lines. It reports whether everything has found a place.
func (f face) wrap(s string, size, max float64, lines int) ([]string, bool) {
	var out []string
	now := ""
	for _, w := range strings.Fields(f.clean(s)) {
		next := strings.TrimSpace(now + " " + w)
		if f.width(next, size, 0) <= max {
			now = next
			continue
		}
		if len(out) == lines-1 {
			now, _ = f.fit(next+" ...", size, size, 0, max)
			return append(out, now), false
		}
		if now != "" {
			out = append(out, now)
		}
		now, _ = f.fit(w, size, size, 0, max)
	}
	return append(out, now), true
}

// pic is one panel.
type pic struct {
	w, h            float64
	title, desc     string
	used            map[string]string
	defs, css, body strings.Builder

	boxes []box
	turn  int  // the turn of the texts that are drawn now
	loose bool // what is drawn now does not count for the layout
}

// box is the room that a text or a shape takes up.
type box struct {
	x0, y0, x1, y1 float64
	what           string
	holds          bool // a shape that texts may lie in
	turn           int  // texts that take turns share a place; 0 is always there
}

// mark notes the room of a shape.
func (p *pic) mark(x, y, w, h float64, what string, holds bool) {
	if !p.loose {
		p.boxes = append(p.boxes, box{x, y, x + w, y + h, what, holds, p.turn})
	}
}

// crowded lists everything in a panel that touches something else or leaves
// the panel. The page changes when nobody is looking, so it watches itself.
func (p *pic) crowded() []string {
	var list []string
	const edge = 8 // between a text and the side of the shape around it
	within := func(a, b box) bool {
		return b.holds && a.x0 >= b.x0+edge && a.x1 <= b.x1-edge && a.y0 >= b.y0 && a.y1 <= b.y1
	}
	for i, a := range p.boxes {
		if a.x0 < 8 || a.y0 < 6 || a.x1 > p.w-8 || a.y1 > p.h-6 {
			list = append(list, a.what+" leaves the panel")
		}
		for _, b := range p.boxes[i+1:] {
			const air = 3 // between two things on one line
			switch {
			case a.turn != b.turn && a.turn != 0 && b.turn != 0:
			case a.x1+air <= b.x0, b.x1+air <= a.x0, a.y1 <= b.y0, b.y1 <= a.y0:
			case within(a, b), within(b, a):
			default:
				list = append(list, fmt.Sprintf("%s touches %s", a.what, b.what))
			}
		}
	}
	return list
}

// look sees every finished panel. In the workflow its words become a warning
// on the run; the tests look more strictly.
var look = func(p *pic) {
	for _, s := range p.crowded() {
		fmt.Printf("::warning::%s: %s\n", p.title, s)
	}
}

func newPic(w, h float64, title, desc string) *pic {
	return &pic{w: w, h: h, title: title, desc: desc, used: map[string]string{}}
}

func (p *pic) add(format string, a ...any) { fmt.Fprintf(&p.body, format+"\n", a...) }
func (p *pic) def(format string, a ...any) { fmt.Fprintf(&p.defs, format+"\n", a...) }
func (p *pic) style(css string)            { p.css.WriteString(css + "\n") }

// n writes a number the short way.
func n(v float64) string {
	s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// text draws s and returns its width; anchor is start, middle or end.
func (p *pic) text(f face, s string, x, y, size, track float64, anchor, attrs string) float64 {
	s = f.clean(s)
	w := f.width(s, size, track)
	switch anchor {
	case "middle":
		x -= w / 2
	case "end":
		x -= w
	}
	k := size / 1000
	pos, up, low := 0.0, 0.0, 0.0
	p.add(`<g %s><g transform="translate(%s %s) scale(%.4f)">`, attrs, n(x), n(y), k)
	for _, r := range s {
		g := f.glyph(r)
		if g.path != "" {
			p.used[f.key(r)] = g.path
			fmt.Fprintf(&p.body, `<use href="#%s" x="%s"/>`, f.key(r), n(pos))
		}
		up, low = min(up, g.up), max(low, g.low)
		pos += g.advance + track/k
	}
	p.add("</g></g>") // two groups: a movement of the outer one leaves the position alone
	if s != "" {
		p.mark(x, y+up*k, w, (low-up)*k, `"`+s+`"`, false)
	}
	return w
}

// glow draws soft light behind a text: cheaper than a blur, which every frame
// of an animation would have to repeat.
func (p *pic) glow(f face, s string, x, y, size, track float64, anchor, colour string) {
	p.loose = true
	defer func() { p.loose = false }()
	for _, r := range [][2]float64{{46, .035}, {34, .04}, {23, .05}, {13, .07}, {6, .1}} {
		p.text(f, s, x, y, size, track, anchor, fmt.Sprintf(`fill="none" stroke="%s" stroke-linejoin="round" stroke-width="%s" opacity="%s"`, colour, n(r[0]*1000/size), fmt.Sprint(r[1])))
	}
}

func (p *pic) bytes() []byte {
	look(p)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%s" height="%s" role="img" aria-labelledby="t d"><title id="t">%s</title><desc id="d">%s</desc>`+"\n", n(p.w), n(p.h), n(p.w), n(p.h), html.EscapeString(p.title), html.EscapeString(p.desc))
	fmt.Fprintf(&b, "<style>\n%s@media (prefers-reduced-motion:reduce){*{animation:none!important}}\n</style>\n<defs>\n%s", p.css.String(), p.defs.String())
	ids := make([]string, 0, len(p.used))
	for id := range p.used {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, `<path id="%s" d="%s"/>`+"\n", id, p.used[id])
	}
	b.WriteString("</defs>\n" + p.body.String() + "</svg>\n")
	return []byte(b.String())
}

// hexagon with flat sides left and right.
func hexagon(x, y, r float64) string {
	var b strings.Builder
	for i := range 6 {
		a := math.Pi/6 + float64(i)*math.Pi/3
		fmt.Fprintf(&b, "%c%s %s", "MLLLLL"[i], n(x+r*math.Cos(a)), n(y+r*math.Sin(a)))
	}
	return b.String() + "Z"
}

// spark is a star with four points.
func spark(x, y, r float64) string {
	k := r * .16
	return fmt.Sprintf("M%s %sQ%s %s %s %sQ%s %s %s %sQ%s %s %s %sQ%s %s %s %sZ", n(x), n(y-r), n(x+k), n(y-k), n(x+r), n(y), n(x+k), n(y+k), n(x), n(y+r), n(x-k), n(y+k), n(x-r), n(y), n(x-k), n(y-k), n(x), n(y-r))
}

// chamfer is a box with two cut corners.
func chamfer(x, y, w, h, c float64) string {
	return fmt.Sprintf("M%s %sL%s %sH%sV%sL%s %sH%sZ", n(x), n(y+c), n(x+c), n(y), n(x+w), n(y+h-c), n(x+w-c), n(y+h), n(x))
}

// The icons are drawn on a field of 24 by 24.
var icons = map[string]string{
	"desktop":  "M3 4.5h18v11.5H3ZM8 20h8M12 16v4",
	"web":      "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M3 12h18M12 3c3.4 3 3.4 15 0 18M12 3c-3.4 3-3.4 15 0 18",
	"mobile":   "M7 2.5h10v19H7ZM10.5 18.5h3",
	"learning": "M1.5 9L12 4l10.5 5L12 14ZM6 11.5V16.5c3.5 2.8 8.5 2.8 12 0v-5M22.5 9v6",
	"other":    "M8 7l-5 5 5 5M16 7l5 5-5 5M13.5 5l-3 14",
	"magic":    "M10 4c1 5.5 2.5 7 8 8c-5.5 1-7 2.5-8 8c-1-5.5-2.5-7-8-8c5.5-1 7-2.5 8-8ZM19 2.5c.5 2.3 1.2 3 3.5 3.5c-2.3.5-3 1.2-3.5 3.5c-.5-2.3-1.2-3-3.5-3.5c2.3-.5 3-1.2 3.5-3.5Z",
	"medals":   "M7 3h10v6a5 5 0 0 1-10 0ZM7 5H3c0 3.5 1.5 5.5 4.5 5.5M17 5h4c0 3.5-1.5 5.5-4.5 5.5M12 14v4M9.5 18h5M8 21h8",
	"screens":  "M2.5 4h13.5v9.5H2.5ZM6.5 17h5.5M9 13.5V17M18.5 9H22v11h-3.5ZM20.2 17.5h.1",
	"bolt":     "M13.5 2L5 13.5h6L10 22l9-12h-6.5Z",
	"rocket":   "M12 2.5c4 3 5 7 4.5 12h-9C7 9.5 8 5.5 12 2.5ZM7.5 11L4 15v3.5l3.5-2M16.5 11L20 15v3.5l-3.5-2M10 18l2 4 2-4M12 7a1.5 1.5 0 1 0 0 3a1.5 1.5 0 1 0 0-3",
	"blocks":   "M3 13h8v8H3ZM13 13h8v8h-8ZM8 3h8v8H8Z",
	"book":     "M12 6C9.5 4 6 3.5 2.5 4v14c3.5-.5 7 0 9.5 2c2.5-2 6-2.5 9.5-2V4C18 3.5 14.5 4 12 6ZM12 6v14",
	"open":     "M5 11h14v10H5ZM8 11V7a4 4 0 0 1 7.5-2M12 15v2.5",
	"lock":     "M5 11h14v10H5ZM8 11V7.5a4 4 0 0 1 8 0V11M12 15v2.5",
	"shield":   "M12 2.5l8 3v6c0 5-3.5 8.5-8 10c-4.5-1.5-8-5-8-10v-6ZM8.5 12l2.5 2.5 4.5-5",
	"camera":   "M3 7.5h4.5L9 5h6l1.5 2.5H21V19H3ZM12 9.5a3.5 3.5 0 1 0 0 7a3.5 3.5 0 1 0 0-7",
	"star":     "M12 2.5l2.900 6.200 6.800.8-5 4.700 1.300 6.700L12 17.600 6 20.900l1.300-6.700-5-4.700 6.800-.8Z",
	"crown":    "M3 18.5h18M3 15.5L2 6l5.5 4.5L12 4l4.5 6.5L22 6l-1 9.5Z",
	"progress": "M3 20h18M5 20v-6h3v6M10.5 20V9h3v11M16 20V4h3v16",
}

func (p *pic) icon(name string, x, y, size, width float64, colour string) {
	k := size / 24
	p.add(`<path transform="translate(%s %s) scale(%s)" d="%s" fill="none" stroke="%s" stroke-width="%s" stroke-linejoin="round" stroke-linecap="round"/>`, n(x-size/2), n(y-size/2), n(k), icons[name], colour, n(width/k))
}

// backdrop is the dark glass behind every panel, with light at one point.
func (p *pic) backdrop(x, y, r float64) {
	size := fmt.Sprintf(`width="%s" height="%s" rx="14"`, n(p.w), n(p.h))
	p.def(`<linearGradient id="bg" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#0c1d28"/><stop offset=".55" stop-color="#071118"/><stop offset="1" stop-color="#04090d"/></linearGradient>`)
	p.def(`<radialGradient id="light" gradientUnits="userSpaceOnUse" cx="%s" cy="%s" r="%s"><stop offset="0" stop-color="#1c5a74" stop-opacity=".75"/><stop offset=".55" stop-color="#103a4d" stop-opacity=".28"/><stop offset="1" stop-color="#103a4d" stop-opacity="0"/></radialGradient>`, n(x), n(y), n(r))
	p.def(`<pattern id="hex" width="48" height="83.14" patternUnits="userSpaceOnUse"><path d="M24 0V13.86L0 27.71V55.43L24 69.28V83.14M24 13.86L48 27.71V55.43L24 69.28" fill="none" stroke="#3a6b80" stroke-width="1"/></pattern>`)
	p.def(`<radialGradient id="fade" gradientUnits="userSpaceOnUse" cx="%s" cy="%s" r="%s"><stop offset="0" stop-color="#fff" stop-opacity=".05"/><stop offset=".6" stop-color="#fff" stop-opacity=".28"/><stop offset="1" stop-color="#fff" stop-opacity=".5"/></radialGradient>`, n(p.w/2), n(p.h/2), n(p.w*.62))
	p.def(`<mask id="edge"><rect width="%s" height="%s" fill="url(#fade)"/></mask>`, n(p.w), n(p.h))
	p.def(`<pattern id="scan" width="4" height="4" patternUnits="userSpaceOnUse"><rect width="4" height="1.4"/></pattern>`)
	p.add(`<rect %s fill="url(#bg)"/><rect %s fill="url(#light)"/><rect %s fill="url(#hex)" mask="url(#edge)"/>`, size, size, size)
}

// shell is the frame of the smaller panels.
func (p *pic) shell(x, y, r float64) {
	p.backdrop(x, y, r)
	w, h := p.w, p.h
	p.add(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5"/>`, chamfer(12, 12, w-24, h-24, 30), line)
	p.add(`<path d="M12 92V42L42 12H118M%s 12H%sV58M%s %sV%sL%s %sH%sM58 %sH12V%s" fill="none" stroke="%s" stroke-width="3"/>`,
		n(w-58), n(w-12), n(w-12), n(h-92), n(h-42), n(w-42), n(h-12), n(w-118), n(h-12), n(h-58), cyan)
}

// screen lays the lines of an old tube over the finished panel.
func (p *pic) screen() {
	p.add(`<rect width="%s" height="%s" rx="14" fill="url(#scan)" opacity=".2"/>`, n(p.w), n(p.h))
}

// bar is a row of slanted segments; the full ones light up one by one.
func (p *pic) bar(x, y, w, h float64, count, full int, delay float64, colour string) {
	p.mark(x, y, w, h, "bar", false)
	const gap = 5
	slant := h * .4
	seg := (w-slant+gap)/float64(count) - gap
	for i := range count {
		d := fmt.Sprintf("M%s %sh%sl-%s %sh-%sZ", n(x+slant+float64(i)*(seg+gap)), n(y), n(seg), n(slant), n(h), n(seg))
		if i < full {
			p.add(`<path class="seg" style="animation-delay:%ss" d="%s" fill="%s"/>`, n(delay+float64(i)*.04), d, colour)
		} else {
			p.add(`<path d="%s" fill="%s" opacity=".5"/>`, d, line)
		}
	}
}

// The movements that several panels share. None of them starts from nothing,
// so a browser that does not play them still shows every word, and none makes
// anything bigger than its place.
const (
	cssSeg   = ".seg{animation:seg .35s both}@keyframes seg{from{opacity:.2}}"
	cssIn    = ".in{animation:in .7s both}@keyframes in{from{opacity:.45;transform:translateY(5px)}}"
	cssBlink = ".blink{animation:blink 1.2s steps(1) infinite}@keyframes blink{50%{opacity:0}}"
	cssSpin  = "@keyframes spin{to{transform:rotate(360deg)}}"
)
