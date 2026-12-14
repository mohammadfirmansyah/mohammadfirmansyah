package main

import (
	"fmt"
	"strings"
	"time"
)

// The panels in this file are 600 wide. A large screen shows two of them side
// by side, a phone one above the other.

const fresh = 120 * 24 * time.Hour // how long a project is called new

// tile presents one project.
func (a *account) tile(q project, lang string) []byte {
	p := newPic(600, 360, q.Title, q.Text.in(lang))
	p.shell(90, 60, 430)
	p.add(`<path d="%s" fill="#0a2230" stroke="%s" stroke-width="2.5"/>`, hexagon(66, 64, 33), cyan)
	p.icon(q.Class, 66, 64, 34, 2.8, white)
	p.mark(37, 31, 58, 66, "icon", false)
	end := 562.0
	if q.Release.Tag != "" {
		tag, size := mono.fit(q.Release.Tag, 25, 18, 0, 190)
		end -= p.text(mono, tag, end, 72, size, 0, "end", `fill="`+green+`"`) + 24
	} else if q.News && a.Now.Sub(q.repo.Created) < fresh {
		p.add(`<path d="M482 48h80l-9 32h-80Z" fill="%s"/>`, amber)
		p.mark(473, 48, 89, 32, "badge", true)
		p.text(bold, words{"NEW", "BARU"}.in(lang), 518, 73, 24, 1, "middle", `fill="`+dark+`"`)
		end = 450
	}
	stack, size := mono.fit(strings.ToUpper(q.Stack), 25, 18, .5, end-116)
	p.text(mono, stack, 116, 72, size, .5, "start", `fill="`+cyan+`"`)
	p.add(`<path d="M116 96H562" stroke="%s" stroke-width="1.5"/><path d="M116 96h54" stroke="%s" stroke-width="4"/>`, line, amber)
	name := q.Title
	if !bold.knows(name) {
		name = q.repo.Name
	}
	name, size = bold.fit(name, 45, 31, 0, 530)
	p.text(bold, name, 36, 156, size, 0, "start", `fill="`+white+`"`)
	size, lead, top := 26.0, 34.0, 198.0
	lines, all := medium.wrap(q.Text.in(lang), size, 486, 4)
	if len(lines) == 4 {
		lead, top = 31, 194
	}
	if !all {
		size, lead, top = 22.5, 27, 192
		lines, _ = medium.wrap(q.Text.in(lang), size, 486, 5)
	}
	p.add(`<path d="M66 %sV%s" stroke="%s" stroke-width="1.5"/>`, n(top-24), n(top+lead*float64(len(lines)-1)+6), line)
	for i, s := range lines {
		y := top + float64(i)*lead
		p.text(mono, fmt.Sprint(i+1), 54, y, 22, 0, "end", `fill="#5f8799"`)
		p.text(medium, s, 82, y, size, 0, "start", `fill="`+ice+`"`)
	}
	x, size := 36.0, 21.0
	marks := q.Themes
	if len(marks) == 0 {
		marks = []string{q.Class}
	}
	if len(marks) > 3 {
		size = 17.5
	}
	for _, t := range marks {
		word := t
		if lang == "id" {
			word = map[string]string{"learning": "belajar", "game": "game", "futuristic": "futuristik", "retro": "jadul"}[t]
			if word == "" {
				word = t
			}
		}
		if word == "other" {
			continue
		}
		p.add(`<path d="M%s 318h7l-5 14h-7Z" fill="%s"/>`, n(x+5), amber)
		p.mark(x, 318, 12, 14, "slash", false)
		x += 18 + p.text(mono, strings.ToUpper(word), x+18, 333, size, 0, "start", `fill="`+amber+`"`) + size*.7
	}
	xp := fmt.Sprintf("+%d XP", q.xp())
	if x+mono.width(xp, 21, .5) < 530 {
		p.text(mono, xp, 540, 333, 21, .5, "end", `fill="`+green+`"`)
	}
	p.screen()
	return p.bytes()
}

// shot frames a screenshot. Without a height the frame follows the picture.
func shot(title, label string, ph *photo, h float64) []byte {
	if h == 0 {
		h = 568*float64(ph.h)/float64(ph.w) + 70
	}
	p := newPic(600, h, title, label)
	p.add(`<rect width="600" height="%s" rx="14" fill="%s"/>`, n(h), dark)
	p.screenshot(ph, 16, 16, 568, h-70, 24)
	p.add(`<path d="M16 %sV40L40 16H150M450 16H584V80" fill="none" stroke="%s" stroke-width="3"/>`, n(h-150), cyan)
	p.add(`<path d="M30 %sh7l-5 14h-7Z" fill="%s"/>`, n(h-34), amber)
	w := p.text(mono, label, 43, h-19, 21, .5, "start", `fill="`+amber+`"`)
	s, size := semi.fit(title, 23, 16, 0, 500-w)
	p.text(semi, s, 562, h-18, size, 0, "end", `fill="`+ice+`"`)
	return p.bytes()
}

// screenshot puts a picture into a frame with two cut corners.
func (p *pic) screenshot(ph *photo, x, y, w, h, cut float64) {
	p.def(`<clipPath id="cut"><path d="%s"/></clipPath>`, chamfer(x, y, w, h, cut))
	p.add(`<image href="%s" x="%s" y="%s" width="%s" height="%s" preserveAspectRatio="xMidYMin slice" clip-path="url(#cut)"/>`, ph.data, n(x), n(y), n(w), n(h))
	p.add(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5"/>`, chamfer(x, y, w, h, cut), line)
	p.mark(x, y, w, h, "picture", false)
}

var months = map[string][]string{
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	"id": {"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"},
}

func date(t time.Time, lang string) string {
	return fmt.Sprintf("%d %s %d", t.Day(), months[lang][t.Month()-1], t.Year())
}

// shortDate leaves room for the rest on a phone.
func shortDate(t time.Time, lang string) string {
	m := months[lang][t.Month()-1]
	if lang == "id" && t.Month() == time.August {
		m = "Agt"
	}
	return fmt.Sprintf("%d %s %d", t.Day(), m[:3], t.Year())
}

// mission shows the newest release, with a picture of it if there is one.
func (a *account) mission(ph *photo, lang string, phone bool) []byte {
	q := a.Latest
	label, stamp := words{"LATEST MISSION", "MISI TERBARU"}.in(lang), [2]string{"MISSION", "COMPLETE"}
	if lang == "id" {
		stamp = [2]string{"MISI", "TUNTAS"}
	}
	when := strings.ToUpper(date(q.Release.Published, lang))
	desc := words{"Released on ", "Dirilis pada "}.in(lang) + date(q.Release.Published, lang) + ". " + q.Text.in(lang)
	w, inner, x := 1200.0, 1120.0, 40.0
	top := 262.0
	if phone {
		w, inner, x, top = 600, 564, 18, 250
	}
	h := top + 20
	ratio := 0.0
	if ph != nil {
		ratio = min(float64(ph.h)/float64(ph.w), .75)
		h = top + inner*ratio + 78
	}
	p := newPic(w, h, label+": "+q.Title+" "+q.Release.Tag, desc)
	p.backdrop(w*.3, 110, w*.6)
	p.style(cssBlink + ".stamp{animation:stamp .5s .5s both cubic-bezier(.2,.8,.3,1)}@keyframes stamp{from{opacity:.3;transform:scale(.85)}}")
	p.add(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5"/>`, chamfer(12, 12, w-24, h-24, 30), line)
	p.add(`<path d="M12 112V42L42 12H%s" fill="none" stroke="%s" stroke-width="3"/>`, n(w*.3), cyan)
	mark := func(cx, cy, k float64) {
		p.mark(cx-172*k, cy-86*k, 344*k, 172*k, "stamp", false)
		p.loose = true
		defer func() { p.loose = false }()
		p.add(`<g transform="translate(%s %s) rotate(-7) scale(%s)"><g class="stamp"><path d="%s" fill="%s" fill-opacity=".1" stroke="%s" stroke-width="5"/>`, n(cx), n(cy), n(k), chamfer(-165, -66, 330, 132, 24), amber, amber)
		p.text(semi, stamp[0], 0, -16, 36, 12, "middle", `fill="`+amber+`"`)
		p.text(bold, stamp[1], 0, 40, 54, 4, "middle", `fill="`+amber+`"`)
		p.add("</g></g>")
	}
	if phone {
		p.add(`<circle class="blink" cx="48" cy="62" r="7" fill="%s"/>`, green)
		p.text(mono, label, 68, 71, 26, 1, "start", `fill="`+green+`"`)
		mark(466, 78, .55)
		name, size := bold.fit(q.Title, 47, 33, 0, 530)
		p.text(bold, name, 36, 168, size, 0, "start", `fill="`+white+`"`)
		p.version(q.Release.Tag, when, 36, 212, 27, 530)
	} else {
		p.add(`<circle class="blink" cx="58" cy="74" r="7" fill="%s"/>`, green)
		p.text(mono, label, 80, 84, 29, 2, "start", `fill="`+green+`"`)
		mark(985, 134, 1)
		name, size := bold.fit(q.Title, 70, 40, 0, 730)
		p.text(bold, name, 48, 160, size, 0, "start", `fill="`+white+`"`)
		p.version(q.Release.Tag, when, 48, 216, 33, 730)
	}
	if ph != nil {
		p.screenshot(ph, x, top, inner, inner*ratio, 26)
		p.add(`<path d="M%s %sh8l-6 16h-8Z" fill="%s"/>`, n(x+16), n(h-46), amber)
		p.text(mono, words{"REAL SCREENSHOT", "LAYAR ASLI"}.in(lang), x+32, h-29, 24, 1, "start", `fill="`+amber+`"`)
		s, size := mono.fit(strings.ToUpper(q.Stack), 24, 16, 1, inner*.5)
		p.text(mono, s, x+inner-40, h-29, size, 1, "end", `fill="`+dim+`"`)
	}
	return p.bytes()
}

// version writes a tag and its date on one line. A long tag makes room.
func (p *pic) version(tag, when string, x, y, size, max float64) {
	when = "·  " + when
	tag, small := mono.fit(tag, size, size*.6, .5, max-mono.width(when, size, .5)-size)
	x += p.text(mono, tag, x, y, small, .5, "start", `fill="`+ice+`"`) + size
	p.text(mono, when, x, y, size, .5, "start", `fill="`+ice+`"`)
}

// number groups the digits the way the language does.
func number(v int, lang string) string {
	s := fmt.Sprint(v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + words{",", "."}.in(lang) + s[i:]
	}
	return s
}

// compact keeps a big number short.
func compact(v int) string {
	switch {
	case v >= 1e6:
		return fmt.Sprintf("%dM", v/1e6)
	case v >= 1e4:
		return fmt.Sprintf("%dK", v/1e3)
	}
	return fmt.Sprint(v)
}

// player is the state of the account as a game sees it.
func (a *account) player(lang string) []byte {
	xp := number(a.XP, lang) + " / " + number(a.NextXP, lang) + " XP"
	who := a.role(lang)
	p := newPic(600, 420, fmt.Sprintf("%s, level %d", a.Name, a.Level), who+", "+xp)
	p.shell(150, 160, 420)
	p.style(cssSeg + cssIn)
	p.add(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5"/><path d="%s" fill="#0a2230" stroke="%s" stroke-width="4"/>`, hexagon(140, 150, 104), line, hexagon(140, 150, 90), cyan)
	p.mark(50, 46, 180, 208, "badge", true)
	p.text(mono, "LEVEL", 140, 108, 25, 2, "middle", `fill="`+ice+`"`)
	p.glow(bold, fmt.Sprint(a.Level), 140, 199, 104, 0, "middle", cyan)
	p.text(bold, fmt.Sprint(a.Level), 140, 199, 104, 0, "middle", `class="in" fill="`+white+`"`)
	name, size := bold.fit(strings.ToUpper(a.Name), 54, 20, 1, 296)
	p.text(bold, name, 266, 100, size, 1, "start", `fill="`+white+`"`)
	who, size = semi.fit(who, 28, 18, 1, 296)
	p.text(semi, who, 266, 140, size, 1, "start", `fill="`+cyan+`"`)
	p.bar(262, 166, 302, 24, 18, max(1, 18*a.XP/a.NextXP), .3, amber)
	xp, size = mono.fit(xp, 27, 16, .5, 294)
	p.text(mono, xp, 266, 224, size, .5, "start", `fill="`+ice+`"`)
	p.add(`<path d="M36 278H564" stroke="%s" stroke-width="1.5"/>`, line)
	stats := []struct {
		v int
		w words
	}{{len(a.Public), words{plural(len(a.Public), "REPO"), "REPO"}}, {len(a.Projects), words{plural(len(a.Projects), "PROJECT"), "PROYEK"}}, {len(a.Labs), words{plural(len(a.Labs), "LAB"), "LAB"}}, {a.Released, words{"RELEASED", "DIRILIS"}}, {a.Stars, words{plural(a.Stars, "STAR"), "BINTANG"}}}
	for i, s := range stats {
		x := 36 + 528*(float64(i)+.5)/float64(len(stats))
		p.text(bold, compact(s.v), x, 334, 45, 0, "middle", `fill="`+white+`"`)
		p.text(mono, s.w.in(lang), x, 367, 21, 0, "middle", `fill="`+dim+`"`)
	}
	p.screen()
	return p.bytes()
}

// campaign is the road so far: the last five years in which something new came.
func (a *account) campaign(lang string) []byte {
	years := a.Years[max(0, len(a.Years)-5):]
	p := newPic(600, 420, words{"Campaign", "Kampanye"}.in(lang), words{"New repositories by year", "Repositori baru per tahun"}.in(lang))
	p.shell(160, 220, 460)
	p.style(cssIn + ".beat{animation:beat 2.4s steps(24) infinite}@keyframes beat{50%{opacity:.35}}")
	p.text(mono, words{"CAMPAIGN", "KAMPANYE"}.in(lang), 48, 62, 26, 1, "start", `fill="`+green+`"`)
	p.text(mono, words{"NEW REPOSITORIES", "REPOSITORI BARU"}.in(lang), 552, 62, 24, 0, "end", `fill="`+dim+`"`)
	step := min(82, 296/float64(len(years)))
	first := 92 + step/2
	p.add(`<path d="M172 %sV%s" stroke="%s" stroke-width="4" stroke-dasharray="3 7"/>`, n(first), n(first+step*float64(len(years)-1)), cyan)
	for i, y := range years {
		cy := first + step*float64(i)
		colour, class := cyan, ""
		if y.Year == a.Now.Year() {
			colour, class = amber, "beat"
		}
		p.text(bold, fmt.Sprint(y.Year), 48, cy+12, 34, 0, "start", `fill="`+white+`"`)
		r := min(33, step/2-1)
		p.add(`<path class="%s" d="%s" fill="none" stroke="%s" stroke-width="2"/><path d="%s" fill="#0a2230" stroke="%s" stroke-width="3"/>`, class, hexagon(172, cy, r), colour, hexagon(172, cy, r-6), colour)
		p.mark(172-r*.87, cy-r, r*1.74, 2*r, "year", true)
		count, size := bold.fit(fmt.Sprint(y.Repos), r*.78, 12, 0, r*1.25)
		p.text(bold, count, 172, cy+size*.35, size, 0, "middle", `fill="`+white+`"`)
		if len(y.Stacks) == 0 {
			y.Stacks = []string{words{"Forks", "Fork"}.in(lang)}
		}
		if s := y.Text.in(lang); s != "" {
			s, size := semi.fit(s, 28, 20, .5, 336)
			p.text(semi, s, 222, cy, size, .5, "start", `fill="`+white+`"`)
			s, size = mono.fit(strings.ToUpper(strings.Join(y.Stacks[:min(3, len(y.Stacks))], ", ")), 22, 17, 0, 336)
			p.text(mono, s, 222, cy+25, size, 0, "start", `fill="`+dim+`"`)
		} else {
			s, size := semi.fit(strings.ToUpper(strings.Join(y.Stacks[:min(3, len(y.Stacks))], ", ")), 28, 19, .5, 336)
			p.text(semi, s, 222, cy+10, size, .5, "start", `fill="`+white+`"`)
		}
	}
	p.screen()
	return p.bytes()
}

// loadout counts the projects of each tool.
func (a *account) loadout(lang string) []byte {
	count := map[string]int{}
	for _, q := range a.Projects {
		count[q.tool()]++
	}
	tools := ranked(count)
	tools = tools[:min(7, len(tools))]
	var list []string
	for _, t := range tools {
		list = append(list, fmt.Sprintf("%s %d", t, count[t]))
	}
	p := newPic(600, 420, words{"Loadout", "Perlengkapan"}.in(lang), words{"Projects by tool: ", "Proyek per alat: "}.in(lang)+strings.Join(list, ", "))
	p.shell(300, 160, 460)
	p.style(".grow{animation:grow .9s both cubic-bezier(.2,.7,.2,1);transform-origin:250px 0}@keyframes grow{from{transform:scaleX(.2)}}")
	p.text(mono, words{"LOADOUT", "PERLENGKAPAN"}.in(lang), 48, 62, 26, 1, "start", `fill="`+green+`"`)
	p.text(mono, words{"PROJECTS BY TOOL", "PROYEK PER ALAT"}.in(lang), 552, 62, 24, 0, "end", `fill="`+dim+`"`)
	step := min(54, 290/float64(len(tools)))
	for i, t := range tools {
		y := 92 + step*(float64(i)+.5)
		s, size := semi.fit(t, 27, 18, 0, 196)
		p.text(semi, s, 234, y+9, size, 0, "end", `fill="`+white+`"`)
		w := max(8, 262*float64(count[t])/float64(count[tools[0]]))
		p.add(`<path d="M250 %sh262" stroke="%s" stroke-width="2" opacity=".6"/><path class="grow" style="animation-delay:%ss" d="M250 %sh%sq4 0 4 4v12q0 4-4 4h-%sZ" fill="%s"/>`, n(y), line, n(.1+float64(i)*.08), n(y-10), n(w-4), n(w-4), cyan)
		p.mark(250, y-10, 262, 20, "bar", false)
		p.text(bold, fmt.Sprint(count[t]), 562, y+10, 29, 0, "end", `fill="`+white+`"`)
	}
	p.screen()
	return p.bytes()
}

// duo shows who works here: one developer, and Claude AI as the digital
// assistant.
func (a *account) duo(lang string) []byte {
	say := func(en, id string) string { return words{en, id}.in(lang) }
	p := newPic(600, 420, say("One developer, one digital assistant", "Satu developer, satu asisten digital"), a.Name+" + Claude AI. "+say("Essential and magical.", "Esensial dan magis."))
	p.shell(440, 150, 430)
	p.style(cssSpin + ".orbit{animation:spin 16s steps(240) infinite;transform-origin:450px 150px}.back{animation:spin 24s steps(360) infinite reverse;transform-origin:450px 150px}")
	p.style(".tw{animation:tw 3.2s steps(40) infinite}@keyframes tw{0%,100%{opacity:.3}50%{opacity:1}}.go{animation:go 2.6s steps(40) infinite}.come{animation:go 2.6s steps(40) infinite reverse}@keyframes go{from{transform:translateX(0);opacity:0}20%{opacity:1}80%{opacity:1}to{transform:translateX(62px);opacity:0}}")
	p.def(`<radialGradient id="aura"><stop offset="0" stop-color="#7dffb8" stop-opacity=".55"/><stop offset=".55" stop-color="#4fd8ff" stop-opacity=".2"/><stop offset="1" stop-color="#4fd8ff" stop-opacity="0"/></radialGradient>`)
	p.def(`<linearGradient id="magic" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#7dffb8"/><stop offset=".5" stop-color="#4fd8ff"/><stop offset="1" stop-color="#ffb95e"/></linearGradient><linearGradient id="star" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffffff"/><stop offset="1" stop-color="#7dffb8"/></linearGradient>`)

	// the developer: a helmet with its visor
	p.add(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5"/><path d="%s" fill="#0a2230" stroke="%s" stroke-width="4"/>`, hexagon(150, 150, 101), line, hexagon(150, 150, 88), cyan)
	p.add(`<g transform="translate(98 96) scale(1.04)"><path d="M50 8C24 8 10 28 10 52v22l16 20h48l16-20V52C90 28 76 8 50 8Z" fill="#12394c" stroke="%s" stroke-width="3.5" stroke-linejoin="round"/><path d="M19 46h62l-7 24H58l-8-8-8 8H26Z" fill="%s"/><path d="M50 8v22M36 84h28" stroke="%s" stroke-width="3"/></g>`, white, cyan, white)
	p.mark(62, 49, 176, 202, "developer", false)

	// the assistant: a star in its own light, with sparks on the way around it
	p.add(`<circle cx="450" cy="150" r="122" fill="url(#aura)" class="tw" style="animation-duration:6s"/>`)
	p.add(`<g class="orbit"><circle cx="450" cy="150" r="104" fill="none" stroke="%s" stroke-width="1.5" stroke-dasharray="2 9"/><path d="%s" fill="%s"/><path d="%s" fill="%s"/></g>`, green, spark(450, 46, 11), white, spark(450, 254, 8), amber)
	p.add(`<g class="back"><path d="%s" fill="%s"/><path d="%s" fill="%s"/></g>`, spark(353, 150, 8), green, spark(547, 150, 10), cyan)
	p.add(`<path d="%s" fill="#0b2b24" stroke="url(#magic)" stroke-width="4.5"/>`, hexagon(450, 150, 84))
	p.add(`<path d="%s" fill="url(#star)"/>`, spark(446, 153, 55))
	for i, s := range [][3]float64{{487, 113, 15}, {414, 112, 9}, {488, 190, 10}, {409, 187, 7}} {
		p.add(`<path class="tw" style="animation-delay:-%ss" d="%s" fill="%s"/>`, n(float64(i)*.8), spark(s[0], s[1], s[2]), []string{white, cyan, amber, white}[i])
	}
	p.mark(334, 34, 232, 232, "assistant", false)

	// goals go one way, results come back
	p.add(`<path d="M247 138h80" stroke="%s" stroke-width="2.5" stroke-dasharray="4 6" opacity=".7"/><path d="M247 164h80" stroke="%s" stroke-width="2.5" stroke-dasharray="4 6" opacity=".7"/>`, cyan, green)
	p.add(`<circle class="go" cx="256" cy="138" r="6" fill="%s"/><path class="come" d="%s" fill="%s"/>`, white, spark(256, 164, 11), white)
	name, size := bold.fit(strings.ToUpper(a.Name), 42, 17, 1, 244)
	p.text(bold, name, 150, 304, size, 1, "middle", `fill="`+white+`"`)
	p.text(bold, "CLAUDE AI", 450, 304, 42, 1, "middle", `fill="`+white+`"`)
	p.text(mono, "DEVELOPER", 150, 333, 24, 0, "middle", `fill="`+cyan+`"`)
	p.text(mono, say("DIGITAL ASSISTANT", "ASISTEN DIGITAL"), 450, 333, 24, 0, "middle", `fill="`+green+`"`)
	for i, s := range []string{say("DELIVERS THE GOAL", "MENGANTAR TUJUAN"), say("DELIVERS THE RESULT", "MENGANTAR HASIL")} {
		x := 42 + float64(i)*300
		p.add(`<path d="%s" fill="#0a1c27" stroke="%s" stroke-width="2"/>`, chamfer(x, 350, 216, 38, 12), []string{cyan, green}[i])
		p.mark(x, 350, 216, 38, "chip", true)
		s, size := mono.fit(s, 22, 14, 0, 184)
		p.text(mono, s, x+108, 369+size*.33, size, 0, "middle", `fill="`+white+`"`)
	}
	p.screen()
	return p.bytes()
}

// steps is the way from a goal to its result. The first step belongs to the
// developer, all the others to the assistant.
func (a *account) steps(lang string) []byte {
	list := []struct{ word, text words }{
		{words{"GOAL", "TUJUAN"}, words{a.Name + " delivers the goal.", a.Name + " mengantar tujuan."}},
		{words{"RESULT", "HASIL"}, words{"Claude AI turns it into code.", "Claude AI mengubahnya menjadi kode."}},
		{words{"TEST", "UJI COBA"}, words{"Every part proves itself.", "Setiap bagian membuktikan diri."}},
		{words{"BUILD", "BUILD"}, words{"One build, ready to deploy.", "Satu build, siap digelar."}},
		{words{"RELEASE", "RILIS"}, words{"Published for everyone.", "Terbit untuk semua."}},
		{words{"MAINTENANCE", "PEMELIHARAAN"}, words{"Guarded, repaired, renewed.", "Dijaga, diperbaiki, diperbarui."}},
	}
	p := newPic(600, 420, words{"From the goal to the result", "Dari tujuan sampai hasil"}.in(lang), "")
	p.shell(120, 210, 460)
	p.style(cssIn)
	const first, lead = 56, 61.5
	p.add(`<path d="M78 %sV%s" stroke="%s" stroke-width="4" stroke-dasharray="3 7"/>`, n(first), n(first+5*lead), line)
	var all []string
	for i, s := range list {
		y := first + float64(i)*lead
		colour, fill := green, "#0b2b24"
		if i == 0 {
			colour, fill = cyan, "#0a2230"
		}
		p.add(`<g class="in" style="animation-delay:%ss">`, n(.1+float64(i)*.15))
		p.add(`<path d="%s" fill="%s" stroke="%s" stroke-width="3"/>`, hexagon(78, y, 26), fill, colour)
		p.mark(55, y-26, 46, 52, "step", true)
		p.text(bold, fmt.Sprint(i+1), 78, y+9, 25, 0, "middle", `fill="`+white+`"`)
		p.text(bold, s.word.in(lang), 126, y-3, 27, 2, "start", `fill="`+white+`"`)
		t, size := medium.fit(s.text.in(lang), 23, 15, 0, 436)
		p.text(medium, t, 126, y+21, size, 0, "start", `fill="`+ice+`"`)
		p.add("</g>")
		all = append(all, s.word.in(lang)+": "+s.text.in(lang))
	}
	p.desc = strings.Join(all, " ")
	p.screen()
	return p.bytes()
}
