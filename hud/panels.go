package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
)

// The four modes of the page.
var modes = []struct{ class, word, claim string }{
	{"desktop", "DESKTOP", "BUILT. TESTED. PUBLISHED."},
	{"web", "WEB", "FROM GOAL TO LAUNCH."},
	{"mobile", "MOBILE", "ONE CODE. EVERY SCREEN."},
	{"learning", "LEARNING", "EVERY MISSION TEACHES."},
}

// hero boots up the visor. The radar shows every repository as a dot, so it
// fills up as the account grows.
func (a *account) hero(phone bool) []byte {
	got, all := a.unlocked()
	desc := fmt.Sprintf("A visor display boots up. %s, %s, level %d, %d of %d achievements. Desktop, web, mobile and learning. The radar shows %d public repositories.", a.Name, strings.ToLower(a.role("en")), a.Level, got, all, len(a.Public))
	if phone {
		return a.heroPhone(desc)
	}
	p := newPic(1200, 600, a.Name+", "+strings.ToLower(a.role("en"))+", Maximum Edition", desc)
	p.backdrop(600, 290, 620)
	p.heroStyle()
	p.style(cssSpin + ".spin{animation:spin 26s steps(390) infinite;transform-origin:1084px 268px}.back{animation:spin 18s steps(270) infinite reverse;transform-origin:1084px 268px}")
	p.style(".sweep{animation:sweep 7s steps(168) infinite}@keyframes sweep{from{transform:translateY(-130px)}to{transform:translateY(620px)}}")
	p.def(`<linearGradient id="beam" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#4fd8ff" stop-opacity="0"/><stop offset=".9" stop-color="#4fd8ff" stop-opacity=".1"/><stop offset="1" stop-color="#bff3ff" stop-opacity=".2"/></linearGradient>`)
	p.def(`<linearGradient id="side"><stop offset=".04" stop-color="#000"/><stop offset=".3" stop-color="#fff"/><stop offset=".7" stop-color="#fff"/><stop offset=".96" stop-color="#000"/></linearGradient><mask id="sides"><rect width="1200" height="600" fill="url(#side)"/></mask>`)

	// the visor
	p.add(`<g fill="none" stroke="%s" stroke-width="2.5"><path d="M34 112V56L58 32H262L286 52H470M730 52H914L938 32H1142L1166 56V112"/><path d="M34 488V544L58 568H262L286 548H914L938 568H1142L1166 544V488"/></g>`, cyan)
	p.add(`<g fill="none" stroke="%s" stroke-width="1.5" opacity=".9"><path d="M34 150V450M1166 150V450"/><path d="M470 52L482 64H718L730 52"/></g>`, line)
	for i := range 25 {
		h := 6.0
		if i%6 == 0 {
			h = 13
		}
		p.add(`<path d="M%s 64v%s" stroke="%s" stroke-width="1.6" opacity=".8"/>`, n(492+float64(i)*9), n(h), cyan)
	}
	p.add(`<path d="M600 92l7-11h-14Z" fill="%s"/>`, amber)
	p.mark(470, 32, 260, 60, "compass", false)
	p.text(mono, "SYSTEMS ONLINE", 66, 79, 21, 1, "start", `fill="`+ice+`"`)
	p.add(`<circle class="blink" cx="256" cy="72" r="5.5" fill="%s"/>`, green)
	p.text(mono, fmt.Sprintf("ACHIEVEMENTS %d/%d", got, all), 1134, 79, 21, 1, "end", `fill="`+amber+`"`)

	// energy on the left
	p.text(mono, "ENERGY", 116, 152, 21, 1, "middle", `fill="`+dim+`"`)
	for i := range 16 {
		p.add(`<path class="seg" style="animation-delay:%ss" d="M92 %sh48l-7 11h-48Z" fill="%s"/>`, n(.3+float64(i)*.07), n(424-float64(i)*16.5), cyan)
	}
	p.mark(85, 176, 55, 260, "energy", false)
	p.text(bold, "100", 116, 474, 34, 1, "middle", `fill="`+white+`"`)

	// every public repository on the radar
	p.text(mono, "RADAR", 1084, 152, 21, 1, "middle", `fill="`+dim+`"`)
	a.radar(p, 1084, 268, 64)
	p.text(bold, fmt.Sprint(len(a.Public)), 1084, 396, 34, 1, "middle", `fill="`+white+`"`)
	p.text(mono, "REPOSITORIES", 1084, 422, 20, .5, "middle", `fill="`+dim+`"`)

	// who this is
	p.text(semi, fmt.Sprintf("%s · LEVEL %d", a.role("en"), a.Level), 600, 160, 30, 7, "middle", `class="in" fill="`+ice+`"`)
	name, size := bold.fit(strings.ToUpper(a.Name), 205, 60, 5, 770)
	y := 262 + size*.35
	p.glow(bold, name, 598, y, size, 5, "middle", cyan)
	p.text(bold, name, 598, y, size, 5, "middle", `fill="url(#steel)"`)
	p.add(`<g class="in" style="animation-delay:.35s"><path d="M270 366h672l-18 46H252Z" fill="%s"/><path d="M236 366h22l-18 46h-22ZM954 366h22l-18 46h-22Z" fill="%s"/></g>`, cyan, amber)
	p.mark(218, 366, 758, 46, "band", true)
	p.text(bold, "MAXIMUM EDITION", 597, 400, 33, 17, "middle", `fill="`+dark+`"`)

	// the four modes take turns
	for i, m := range modes {
		p.turn = i + 1
		p.add(`<g class="%s" style="animation-delay:%ds">`, turn(i), i*3)
		w := p.text(semi, m.word+". "+m.claim, 592, 463, 32, 1.5, "middle", `fill="`+white+`"`)
		p.add(`<rect class="blink" x="%s" y="438" width="14" height="28" fill="%s"/></g>`, n(600+w/2), cyan)
		p.mark(600+w/2, 438, 14, 28, "cursor", false)
	}
	p.turn = 0
	for i, m := range modes {
		p.chip(m.word, 208+float64(i)*200, 490, 184, 48, 24, i)
	}
	p.add(`<g mask="url(#sides)"><rect class="sweep" width="1200" height="130" fill="url(#beam)"/></g>`)
	p.screen()
	return p.bytes()
}

func (p *pic) heroStyle() {
	p.style(cssSeg + cssIn + cssBlink)
	p.style(".l{opacity:0;animation:turn 12s infinite}.first{opacity:1}.c{animation:turn 12s infinite}@keyframes turn{0%{opacity:0}3%{opacity:1}22%{opacity:1}25%{opacity:0}100%{opacity:0}}")
	p.def(`<linearGradient id="steel" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffffff"/><stop offset=".45" stop-color="#c9f3ff"/><stop offset=".52" stop-color="#6fcdea"/><stop offset="1" stop-color="#dff8ff"/></linearGradient>`)
}

// turn is the class of a text that shows up when its mode is on. Without
// movement only the first one is seen.
func turn(i int) string {
	if i == 0 {
		return "l first"
	}
	return "l"
}

// chip is one mode; it lights up when its turn comes.
func (p *pic) chip(word string, x, y, w, h, size float64, i int) {
	box := fmt.Sprintf("M%s %sh%sl12 12v%sl-12 12h-%sl-12-12v-%sZ", n(x+12), n(y), n(w-24), n(h-24), n(w-24), n(h-24))
	p.add(`<path d="%s" fill="#0a1c27" stroke="%s" stroke-width="1.5"/>`, box, line)
	p.add(`<path class="c" style="animation-delay:%ds" d="%s" fill="#12506a" stroke="%s" stroke-width="2.5" opacity="0"/>`, i*3, box, cyan)
	p.mark(x, y, w, h, "chip", true)
	p.text(semi, word, x+w/2, y+h/2+size*.35, size, 2.5, "middle", `fill="`+white+`"`)
}

func (a *account) heroPhone(desc string) []byte {
	p := newPic(600, 720, a.Name+", "+strings.ToLower(a.role("en"))+", Maximum Edition", desc)
	p.backdrop(300, 220, 420)
	p.heroStyle()
	p.add(`<g fill="none" stroke="%s" stroke-width="2.5"><path d="M18 96V42L38 22H190L206 38H394L410 22H562L582 42V96"/><path d="M18 624V678L38 698H562L582 678V624"/></g>`, cyan)
	p.add(`<path d="M18 130V590M582 130V590" fill="none" stroke="%s" stroke-width="1.5"/>`, line)
	p.text(mono, "SYSTEMS ONLINE", 44, 78, 24, 1, "start", `fill="`+ice+`"`)
	p.add(`<circle class="blink" cx="252" cy="70" r="6" fill="%s"/>`, green)
	p.text(mono, fmt.Sprintf("LEVEL %d", a.Level), 556, 78, 24, 1, "end", `fill="`+amber+`"`)
	p.text(semi, a.role("en"), 300, 142, 34, 5, "middle", `class="in" fill="`+ice+`"`)
	name, size := bold.fit(strings.ToUpper(a.Name), 150, 48, 3, 530)
	y := 222 + size*.35
	p.glow(bold, name, 300, y, size, 3, "middle", cyan)
	p.text(bold, name, 300, y, size, 3, "middle", `fill="url(#steel)"`)
	p.add(`<g class="in" style="animation-delay:.35s"><path d="M74 304h468l-18 50H56Z" fill="%s"/><path d="M42 304h20l-18 50H24ZM554 304h20l-18 50h-20Z" fill="%s"/></g>`, cyan, amber)
	p.mark(24, 304, 550, 50, "band", true)
	p.text(bold, "MAXIMUM EDITION", 300, 341, 35, 7, "middle", `fill="`+dark+`"`)
	for i, m := range modes {
		at := fmt.Sprintf(`class="%s" style="animation-delay:%ds" fill="`, turn(i), i*3)
		p.turn = i + 1
		p.text(bold, m.word+".", 300, 424, 54, 3, "middle", at+cyan+`"`)
		p.text(semi, m.claim, 300, 468, 31, 1, "middle", at+white+`"`)
	}
	p.turn = 0
	for i, m := range modes {
		p.chip(m.word, 44+float64(i%2)*262, 500+float64(i/2)*76, 250, 62, 31, i)
	}
	p.bar(150, 654, 340, 18, 20, 20, .3, cyan)
	p.text(mono, "ENERGY", 44, 671, 24, 1, "start", `fill="`+dim+`"`)
	p.text(bold, "100", 556, 673, 28, 1, "end", `fill="`+white+`"`)
	p.screen()
	return p.bytes()
}

// radar draws one dot for each repository. Its place comes from its name.
func (a *account) radar(p *pic, x, y, r float64) {
	p.def(`<linearGradient id="sweep" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#4fd8ff" stop-opacity=".55"/><stop offset="1" stop-color="#4fd8ff" stop-opacity="0"/></linearGradient>`)
	p.add(`<g fill="none" stroke="%s"><circle cx="%s" cy="%s" r="%s" stroke-width="1.5" opacity=".6"/><circle cx="%[2]s" cy="%[3]s" r="%[5]s" stroke-width="1.2" opacity=".4"/><path d="M%[2]s %[6]sv%[7]sM%[8]s %[3]sh%[7]s" stroke-width="1" opacity=".35"/></g>`,
		cyan, n(x), n(y), n(r), n(r/2), n(y-r-8), n(2*r+16), n(x-r-8))
	p.add(`<g class="spin"><circle cx="%s" cy="%s" r="%s" fill="none" stroke="%s" stroke-width="7" stroke-dasharray="2 9.6"/><path d="M%[1]s %[2]sV%[5]sA%[6]s %[6]s 0 0 1 %[7]s %[8]sZ" fill="url(#sweep)"/></g>`,
		n(x), n(y), n(r+10), cyan, n(y-r), n(r), n(x+r*math.Cos(math.Pi/6)), n(y-r/2))
	p.add(`<g class="back"><path d="M%s %sa%[3]s %[3]s 0 0 1 %[4]s %[5]sM%[1]s %[6]sa%[3]s %[3]s 0 0 1-%[4]s-%[5]s" fill="none" stroke="%[7]s" stroke-width="3"/></g>`,
		n(x), n(y-r-24), n(r+24), n((r+24)*math.Sin(math.Pi/3)), n((r+24)/2), n(y+r+24), ice)
	p.mark(x-r-26, y-r-26, 2*r+52, 2*r+52, "radar", false)
	colour := map[string]string{"desktop": amber, "web": green, "mobile": ice, "other": dim}
	class := map[string]string{}
	for _, q := range a.Projects {
		class[q.repo.Name] = q.Class
	}
	for i, q := range a.Public {
		if i == 120 {
			break
		}
		h := fnv.New64a()
		h.Write([]byte(q.Name))
		v := h.Sum64()
		turn, far := 2*math.Pi*float64(v%997)/997, (r-7)*math.Sqrt(.03+.97*float64(v/997%991)/991)
		c := class[q.Name]
		size := 2.6
		if c == "desktop" || c == "web" {
			size = 3.8
		} else if c == "" { // a lab, a fork, or this page
			c, size = "other", 1.9
		}
		blink := ""
		if a.Latest != nil && a.Latest.repo.Name == q.Name {
			blink = ` class="blink"`
		}
		p.add(`<circle%s cx="%s" cy="%s" r="%s" fill="%s"/>`, blink, n(x+far*math.Cos(turn)), n(y+far*math.Sin(turn)), n(size), colour[c])
	}
}

// band opens a section of the page.
func band(word, icon, count string) []byte {
	title := "Maximum " + strings.ToLower(word)
	p := newPic(1200, 130, title, strings.TrimSpace(title+" "+count))
	p.backdrop(260, 65, 620)
	p.style(cssIn + cssBlink + ".run{animation:run 1.6s .3s both cubic-bezier(.2,.7,.2,1)}@keyframes run{from{transform:scaleX(0)}}")
	p.add(`<path d="M2 104L26 128H1174L1198 104" fill="none" stroke="%s" stroke-width="2.5"/>`, cyan)
	for i := range 3 {
		p.add(`<path class="in" style="animation-delay:%ss" d="M%s 36h15l-22 58h-15Z" fill="%s" opacity="%s"/>`, n(float64(i)*.12), n(60+float64(i)*25), amber, n(.45+float64(i)*.27))
	}
	p.mark(38, 36, 87, 58, "slashes", false)
	x := 148.0
	size := 68.0
	for size > 40 && medium.width("MAXIMUM", size, 5)+bold.width(word, size, 5)+bold.width(count, size, 2) > 780 {
		size--
	}
	y := 65 + size*.355
	x += p.text(medium, "MAXIMUM", x, y, size, 5, "start", `fill="`+ice+`"`) + 28
	x += p.text(bold, word, x, y, size, 5, "start", `fill="`+white+`"`) + 14
	p.add(`<rect class="blink" x="%s" y="%s" width="%s" height="%s" fill="%s"/>`, n(x), n(y-size*.72), n(size*.36), n(size*.74), cyan)
	p.mark(x, y-size*.72, size*.36, size*.74, "cursor", false)
	x += size*.36 + 34
	end := 1140.0
	if count != "" {
		end -= p.text(bold, count, end, y, size, 2, "end", `fill="`+cyan+`"`) + 24
	}
	p.icon(icon, end-30, 65, 60, 4, cyan)
	p.mark(end-60, 35, 60, 60, "icon", false)
	end -= 88
	if end-x > 30 {
		p.add(`<g class="run" style="transform-origin:%spx 65px"><path d="M%s 65H%s" stroke="%s" stroke-width="2"/><path d="M%s 65H%s" stroke="%s" stroke-width="10" stroke-dasharray="3 17" opacity=".7"/></g>`, n(x), n(x), n(end), line, n(x), n(end), cyan)
	}
	p.screen()
	return p.bytes()
}

// card is the button that leads to a mode.
func card(i int, claim string, count int, unit ...string) []byte {
	m := modes[i]
	p := newPic(600, 250, m.word, fmt.Sprintf("%s. %d %s", claim, count, strings.Join(unit, ", ")))
	p.shell(120, 125, 330)
	p.style(cssIn + cssSpin + ".c{animation:turn 12s infinite}@keyframes turn{0%{opacity:0}3%{opacity:1}22%{opacity:1}25%{opacity:0}100%{opacity:0}}")
	p.add(`<path class="c" style="animation-delay:%ds" d="%s" fill="#12506a" fill-opacity=".35" stroke="%s" stroke-width="3" opacity="0"/>`, i*3, chamfer(12, 12, 576, 226, 30), cyan)
	p.add(`<path d="%s" fill="#0a2230" stroke="%s" stroke-width="3"/><path d="%s" fill="none" stroke="%s" stroke-width="1.5"/>`, hexagon(122, 125, 72), cyan, hexagon(122, 125, 84), line)
	p.icon(m.class, 122, 125, 74, 4.5, white)
	p.mark(49, 41, 146, 168, "icon", false)
	p.text(bold, m.word, 232, 92, 52, 2, "start", `fill="`+white+`"`)
	s, size := medium.fit(claim, 27, 20, 0, 330)
	p.text(medium, s, 232, 132, size, 0, "start", `fill="`+ice+`"`)
	w := p.text(bold, fmt.Sprintf("%02d", count), 232, 208, 62, 1, "start", `class="in" fill="`+cyan+`"`)
	for i, s := range unit {
		p.text(mono, s, 248+w, 207-float64(len(unit)-1-i)*27, 27, 1, "start", `fill="`+dim+`"`)
	}
	p.add(`<path d="M518 170h30l20 20-20 20h-30l20-20Z" fill="%s"/><path d="M486 170h16l20 20-20 20h-16l20-20Z" fill="%s" opacity=".45"/>`, amber, amber)
	p.mark(486, 170, 82, 40, "arrows", false)
	p.screen()
	return p.bytes()
}
