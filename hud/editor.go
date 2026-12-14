package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// role never goes below expert: that is the promise of this page.
func (a *account) role(lang string) string {
	r := a.Rank
	if a.Level < 5 {
		r = rank(5)
	}
	if lang == "id" {
		return "DEVELOPER " + r.ID
	}
	return r.EN + " DEVELOPER"
}

var lexer = regexp.MustCompile(`//.*|"[^"]*"|\d+|[A-Za-z]+:?|[^\sA-Za-z0-9"]`)

// code writes one line of a program in the colours of an editor and returns
// where it ends.
func (p *pic) code(s string, x, y, size float64) float64 {
	step := mono.glyph('0').advance * size / 1000
	end := x + float64(utf8.RuneCountInString(s))*step
	p.mark(x, y-size*.72, end-x, size*.92, s, false) // the line counts as one
	p.loose = true
	defer func() { p.loose = false }()
	for _, at := range lexer.FindAllStringIndex(s, -1) {
		w, colour := s[at[0]:at[1]], white
		switch {
		case strings.HasPrefix(w, "//"):
			colour = "#79a38c"
		case w[0] == '"':
			colour = amber
		case w[0] >= '0' && w[0] <= '9':
			colour = green
		case strings.HasSuffix(w, ":"):
			colour = ice
		case at[1] < len(s) && s[at[1]] == '(', w == "Expert":
			colour = cyan
		case !unicode.IsLetter(rune(w[0])):
			colour = dim
		}
		p.text(mono, w, x+float64(utf8.RuneCountInString(s[:at[0]]))*step, y, size, 0, "start", `fill="`+colour+`"`)
	}
	return end
}

// variable makes a short name that a program could use.
func variable(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r == ' ' && b.Len() > 0 {
			break
		}
		if r >= 'a' && r <= 'z' && b.Len() < 10 {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "dev"
	}
	return b.String()
}

const cssTyped = ".t{animation:t .01s both}@keyframes t{from{opacity:.3}}"

// editor shows the account as a program in a text editor that has one mode:
// maximum. The numbers in it are counted.
func (a *account) editor(lang string, phone bool) []byte {
	say := func(en, id string) string { return words{en, id}.in(lang) }
	me := variable(a.Name)
	got, all := a.unlocked()
	mode := say("MAXIMUM MODE", "MODE MAKSIMUM")
	title := say("Text editor, maximum mode", "Text editor, mode maksimum")
	desc := fmt.Sprintf("%s.go: %s, level %d, %d public repositories, %d/%d achievements", me, strings.ToLower(a.role("en")), a.Level, len(a.Public), got, all)
	if phone {
		list := []string{
			me + " := Expert{",
			fmt.Sprintf("  Desktop: Publish(%d),", a.Counts["desktop"]),
			fmt.Sprintf("  Web:     Launch(%d),", a.Counts["web"]),
			fmt.Sprintf("  Mobile:  Build(%d),", a.Counts["mobile"]),
			"  Magic:   ClaudeAI,",
			`  Themes: {"learning", "game",`,
			`    "futuristic", "retro"},`,
			`  Edition: "Maximum",`,
			"  Price:   Free,",
			"  Built:   ToLast,",
			"}",
			me + ".Share(Everyone)",
		}
		p := newPic(600, 640, title, desc)
		p.backdrop(300, 260, 460)
		p.style(cssTyped + cssBlink)
		p.window(me+".go", 12)
		for i, s := range list {
			y := 118 + float64(i)*38
			p.text(mono, fmt.Sprint(i+1), 66, y, 25, 0, "end", `fill="#5f8799"`)
			p.add(`<g class="t" style="animation-delay:%ss">`, n(.2+float64(i)*.18))
			end := p.code(s, 92, y, 28)
			p.add("</g>")
			if i == len(list)-1 {
				p.add(`<rect class="blink" x="%s" y="%s" width="15" height="28" fill="%s"/>`, n(end+4), n(y-23), cyan)
				p.mark(end+4, y-23, 15, 28, "cursor", false)
			}
		}
		p.statusBar(580, mode, "", fmt.Sprintf("%s %d/%d", say("MEDALS", "MEDALI"), got, all))
		p.screen()
		return p.bytes()
	}
	list := []string{
		say("// Systems online. Maximum mode engaged.", "// Sistem menyala. Mode maksimum aktif."),
		me + " := Expert{",
		fmt.Sprintf("%-27s// %s", fmt.Sprintf("    Desktop: Publish(%d),", a.Counts["desktop"]), a.platforms(lang)),
		fmt.Sprintf("%-27s// %s", fmt.Sprintf("    Web:     Launch(%d),", a.Counts["web"]), say("from goal to publication", "dari tujuan sampai terbit")),
		fmt.Sprintf("%-27s// %s", fmt.Sprintf("    Mobile:  Build(%d),", a.Counts["mobile"]), say("one code, every screen", "satu kode, semua layar")),
		fmt.Sprintf("%-27s// %s", "    Magic:   ClaudeAI,", say("carries the goal to the result", "mengantar tujuan jadi hasil")),
		`    Themes:  {"learning", "game", "futuristic", "retro"},`,
		`    Edition: "Maximum",`,
		fmt.Sprintf("%-27s// %s", "    Price:   Free,", say("open source, given voluntarily", "open source, sukarela")),
		"    Built:   ToLast,",
		"}",
		me + ".Share(Everyone)",
	}
	p := newPic(1200, 606, title, desc)
	p.backdrop(700, 260, 760)
	p.style(cssTyped + cssBlink)
	p.window(me+".go  -  MAXIMUM EDITOR", 12)
	// the files that are open
	x := 300.0
	for i, f := range []string{me + ".go", "desktop.go", "web.php", "mobile.dart", "learning.md"} {
		w := mono.width(f, 24, 0) + 44
		if i == 0 {
			p.add(`<path d="M%s 68h%sv46h-%sZ" fill="#123646"/><path d="M%s 69.5h%s" stroke="%s" stroke-width="3"/>`, n(x), n(w), n(w), n(x), n(w), cyan)
			p.text(mono, f, x+w/2, 99, 24, 0, "middle", `fill="`+white+`"`)
		} else {
			p.text(mono, f, x+w/2, 99, 24, 0, "middle", `fill="`+dim+`"`)
		}
		p.add(`<path d="M%s 68v46" stroke="%s" stroke-width="1.5"/>`, n(x+w), line)
		p.mark(x+2, 68, w-4, 46, "tab", true)
		x += w
	}
	p.add(`<path d="M300 68V550M12 114H1188" stroke="%s" stroke-width="1.5"/>`, line)
	// the tree of repositories: its branches add up to its root
	p.text(mono, say("EXPLORER", "PENJELAJAH"), 40, 99, 24, 1, "start", `fill="`+green+`"`)
	type entry struct {
		name   string
		count  string
		indent float64
	}
	tree := []entry{{say("repositories", "repositori"), fmt.Sprint(len(a.Public)), 0}}
	branch := func(name string, count int) {
		if count > 0 {
			tree = append(tree, entry{name, fmt.Sprint(count), 1})
		}
	}
	branch("desktop", a.Counts["desktop"])
	branch("web", a.Counts["web"])
	branch("mobile", a.Counts["mobile"])
	branch(say("more", "lainnya"), a.Counts["other"]+len(a.Forks)+a.others())
	branch(say("course labs", "lab kursus"), len(a.Labs))
	if a.Page {
		branch(say("this page", "halaman ini"), 1)
	}
	tree = append(tree, entry{say("releases", "rilis"), fmt.Sprint(a.Released), 0}, entry{say("medals", "medali"), fmt.Sprintf("%d/%d", got, all), 0})
	for i, t := range tree {
		y := 156 + float64(i)*44
		tx := 40 + t.indent*24
		if t.indent == 0 {
			p.add(`<path d="M%s %sh14l-7 9Z" fill="%s"/>`, n(tx), n(y-12), amber)
		} else {
			p.add(`<path d="M%s %sv-24M%[1]s %[4]sh14" stroke="%[3]s" stroke-width="1.5"/>`, n(tx-16), n(y+2), line, n(y-8))
		}
		p.text(mono, t.name, tx+24, y, 25, 0, "start", `fill="`+white+`"`)
		p.text(mono, t.count, 278, y, 25, 0, "end", `fill="`+green+`"`)
	}
	for i, s := range list {
		y := 152 + float64(i)*34.5
		p.text(mono, fmt.Sprint(i+1), 344, y, 23, 0, "end", `fill="#5f8799"`)
		p.add(`<g class="t" style="animation-delay:%ss">`, n(.2+float64(i)*.18))
		end := p.code(s, 366, y, 24.5)
		p.add("</g>")
		if i == len(list)-1 {
			p.add(`<rect class="blink" x="%s" y="%s" width="13" height="25" fill="%s"/>`, n(end+3), n(y-20), cyan)
			p.mark(end+3, y-20, 13, 25, "cursor", false)
		}
	}
	p.statusBar(550, mode, "main", fmt.Sprintf("LEVEL %d   UTF-8   %s", a.Level, say(fmt.Sprintf("Ln %d, Col 1", len(list)), fmt.Sprintf("Brs %d, Kol 1", len(list)))))
	p.screen()
	return p.bytes()
}

// platforms names the systems that the desktop apps run on.
func (a *account) platforms(lang string) string {
	var list []string
	for _, s := range []string{"Windows", "Linux", "macOS"} {
		for _, q := range a.Projects {
			if q.Class == "desktop" && strings.Contains(q.Stack, s) {
				list = append(list, s)
				break
			}
		}
	}
	if len(list) == 0 {
		return words{"for your own computer", "untuk komputer Anda"}.in(lang)
	}
	last := len(list) - 1
	if last == 0 {
		return list[0]
	}
	return strings.Join(list[:last], ", ") + words{" and ", " dan "}.in(lang) + list[last]
}

// window is the frame of the editor: a visor with a title bar.
func (p *pic) window(title string, at float64) {
	w, h := p.w, p.h
	p.add(`<path d="%s" fill="#050d13" fill-opacity=".55" stroke="%s" stroke-width="1.5"/>`, chamfer(at, at, w-2*at, h-2*at, 30), line)
	p.add(`<path d="M%s 110V42L42 %[1]sH%s" fill="none" stroke="%s" stroke-width="3"/>`, n(at), n(w*.28), cyan)
	for i, c := range []string{amber, green, cyan} {
		p.add(`<path d="%s" fill="%s"/>`, hexagon(58+float64(i)*28, 41, 9), c)
	}
	p.mark(50, 32, 73, 18, "buttons", false)
	p.text(mono, title, w/2, 50, 25, 1, "middle", `fill="`+ice+`"`)
	p.add(`<path d="M%s 68H%s" stroke="%s" stroke-width="1.5"/>`, n(at), n(w-at), line)
}

// statusBar is the last line of the editor. It tells the mode.
func (p *pic) statusBar(y float64, mode, branch, right string) {
	end := p.w - 12
	p.add(`<path d="M12 %sH%sV%sL%s %sH12Z" fill="#0d2a38"/>`, n(y), n(end), n(p.h-42), n(end-30), n(p.h-12))
	mid := y + (p.h-12-y)/2 + 9
	w := bold.width(mode, 25, 2) + 62
	p.add(`<path d="M12 %sh%sl16 %sl-16 %sH12Z" fill="%s"/>`, n(y), n(w-16), n((p.h-12-y)/2), n((p.h-12-y)/2), cyan)
	p.mark(12, y, w, p.h-12-y, "mode", true)
	p.text(bold, mode, 36, mid, 25, 2, "start", `fill="`+dark+`"`)
	if branch != "" {
		p.add(`<path d="M%s %sv18M%[1]s %[3]sc0 -8 16 -3 16 -12" fill="none" stroke="%[4]s" stroke-width="2.5"/><circle cx="%[1]s" cy="%[2]s" r="4" fill="%[4]s"/><circle cx="%[1]s" cy="%[5]s" r="4" fill="%[4]s"/><circle cx="%[6]s" cy="%[7]s" r="4" fill="%[4]s"/>`,
			n(w+44), n(mid-18), n(mid-4), amber, n(mid), n(w+60), n(mid-16))
		p.mark(w+40, mid-22, 24, 26, "branch", false)
		p.text(mono, branch, w+78, mid, 24, 0, "start", `fill="`+white+`"`)
	}
	p.text(mono, right, end-44, mid, 24, 0, "end", `fill="`+ice+`"`)
}

// notes is an editor from the eighties on a glass tube.
func (a *account) notes(lang string) []byte {
	say := func(en, id string) string { return words{en, id}.in(lang) }
	got, all := a.unlocked()
	role := strings.ToLower(a.role(lang))
	list := [][2]string{
		{say("Name", "Nama"), a.Full},
		{say("Role", "Peran"), strings.ToUpper(role[:1]) + role[1:]},
		{say("Edition", "Edisi"), "Maximum"},
		{say("Assistant", "Asisten"), "Claude AI"},
		{say("Apps", "Aplikasi"), fmt.Sprintf("%d desktop, %d web, %d mobile", a.Counts["desktop"], a.Counts["web"], a.Counts["mobile"])},
		{say("Medals", "Medali"), fmt.Sprintf(say("%d of %d unlocked", "%d dari %d terbuka"), got, all)},
		{say("Price", "Harga"), say("Free, open source", "Gratis, open source")},
	}
	var desc []string
	for _, l := range list {
		desc = append(desc, l[0]+": "+l[1])
	}
	p := newPic(600, 420, say("A text editor from the eighties", "Text editor tahun delapan puluhan"), strings.Join(desc, ". "))
	p.def(`<linearGradient id="case" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#e2d9c0"/><stop offset=".85" stop-color="#c3b797"/><stop offset="1" stop-color="#9d9172"/></linearGradient>`)
	p.def(`<radialGradient id="tube" cx=".5" cy=".45" r=".75"><stop offset="0" stop-color="#0f3a22"/><stop offset=".7" stop-color="#06180e"/><stop offset="1" stop-color="#020a05"/></radialGradient>`)
	p.def(`<linearGradient id="glass" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".13"/><stop offset=".35" stop-color="#fff" stop-opacity=".03"/><stop offset=".36" stop-color="#fff" stop-opacity="0"/></linearGradient>`)
	p.def(`<pattern id="scan" width="4" height="4" patternUnits="userSpaceOnUse"><rect width="4" height="1.6"/></pattern><clipPath id="tubecut"><rect x="36" y="34" width="528" height="314" rx="30"/></clipPath>`)
	p.style(cssTyped + cssBlink)
	const glow, ink = "#63ff9c", "#04150b"
	p.add(`<rect width="600" height="420" rx="26" fill="url(#case)"/><rect x="1.5" y="1.5" width="597" height="417" rx="25" fill="none" stroke="#fff" stroke-opacity=".35" stroke-width="2"/>`)
	p.add(`<rect x="22" y="20" width="556" height="342" rx="24" fill="#4a4433"/><rect x="26" y="25" width="548" height="333" rx="22" fill="#2b281f"/><rect x="36" y="34" width="528" height="314" rx="30" fill="url(#tube)"/>`)
	p.add(`<g clip-path="url(#tubecut)"><rect x="36" y="34" width="528" height="36" fill="%s" opacity=".9"/><rect x="36" y="314" width="528" height="34" fill="%s" opacity=".9"/></g>`, glow, glow)
	p.mark(36, 34, 528, 36, "menu", true)
	p.mark(36, 314, 528, 34, "status", true)
	p.text(mono, say("File  Edit  Search  Help", "Berkas Edit Cari Bantuan"), 62, 60, 24, 0, "start", `fill="`+ink+`"`)
	file := variable(a.Name)
	p.text(mono, strings.ToUpper(file[:min(8, len(file))])+".TXT", 538, 60, 24, 0, "end", `fill="`+ink+`"`) // names were short in those days
	for i, l := range list {
		y := 101 + float64(i)*29.5
		p.add(`<g class="t" style="animation-delay:%ss">`, n(.3+float64(i)*.28))
		p.text(mono, l[0], 58, y, 24, 0, "start", `fill="#d2ffdf"`)
		s, size := mono.fit(l[1], 24, 15, 0, 352)
		p.text(mono, s, 190, y, size, 0, "start", `fill="`+glow+`"`)
		p.add("</g>")
	}
	p.add(`<rect class="blink" x="58" y="%s" width="14" height="5" fill="%s"/>`, n(101+29.5*float64(len(list))-5), glow)
	p.mark(58, 101+29.5*float64(len(list))-5, 14, 5, "cursor", false)
	p.text(bold, say("MAXIMUM MODE", "MODE MAKSIMUM"), 62, 339, 22, 2, "start", `fill="`+ink+`"`)
	p.text(mono, say(fmt.Sprintf("Ln %d Col 1", len(list)+1), fmt.Sprintf("Brs %d Kol 1", len(list)+1)), 538, 339, 23, 0, "end", `fill="`+ink+`"`)
	p.add(`<rect x="36" y="34" width="528" height="314" rx="30" fill="url(#scan)" opacity=".28"/><rect x="36" y="34" width="528" height="314" rx="30" fill="url(#glass)"/>`)
	plate, size := bold.fit(strings.ToUpper(a.Name)+" SYSTEMS", 21, 13, 2, 300)
	p.text(bold, plate, 44, 399, size, 2, "start", `fill="#4a4433"`)
	p.text(mono, fmt.Sprintf(say("SINCE %d", "SEJAK %d"), a.Years[0].Year), 470, 398, 20, 0, "end", `fill="#6b6249"`)
	p.add(`<circle class="blink" cx="494" cy="391" r="6" fill="#39d977"/><path d="M516 384h40M516 391h40M516 398h40" stroke="#6b6249" stroke-width="3" stroke-linecap="round"/>`)
	return p.bytes()
}

// share closes the file: everything in it is free.
func (a *account) share(lang string, phone bool) []byte {
	say := func(en, id string) string { return words{en, id}.in(lang) }
	list := []string{say("FREE.", "GRATIS."), say("OPEN SOURCE.", "OPEN SOURCE."), say("FOR EVERYONE.", "UNTUK SEMUA.")}
	to := say("OPEN MY GITHUB", "BUKA GITHUB SAYA")
	w, h := 1200.0, 300.0
	if phone {
		w, h = 600, 440
	}
	p := newPic(w, h, strings.Join(list, " "), to)
	p.backdrop(w/2, h/2-20, w*.6)
	p.style(cssIn + cssBlink + ".beat{animation:beat 2.4s steps(24) infinite}@keyframes beat{50%{opacity:.25}}")
	p.add(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5"/><path d="M12 84V42L42 12H%s" fill="none" stroke="%s" stroke-width="3"/>`, chamfer(12, 12, w-24, h-24, 30), line, n(w*.28), cyan)
	by := 0.0
	if phone {
		for i, s := range list {
			p.text(bold, s, 300, 88+float64(i)*62, 54, 1, "middle", fmt.Sprintf(`class="in" style="animation-delay:%ss" fill="%s"`, n(float64(i)*.2), []string{green, white, cyan}[i]))
		}
		by = 262
	} else {
		size := 60.0
		gap := 26.0
		total := func() float64 {
			t := -gap
			for _, s := range list {
				t += bold.width(s, size, 1) + gap
			}
			return t
		}
		for size > 30 && total() > 1060 {
			size--
		}
		x := (w - total()) / 2
		for i, s := range list {
			x += p.text(bold, s, x, 100, size, 1, "start", fmt.Sprintf(`class="in" style="animation-delay:%ss" fill="%s"`, n(float64(i)*.2), []string{green, white, cyan}[i])) + gap
		}
		by = 138
	}
	bw := bold.width(to, 32, 2) + 130
	p.add(`<path class="beat" d="%s" fill="none" stroke="%s" stroke-width="2"/><path d="%s" fill="%s"/>`, chamfer(w/2-bw/2-8, by-8, bw+16, 80, 24), cyan, chamfer(w/2-bw/2, by, bw, 64, 20), cyan)
	p.mark(w/2-bw/2-8, by-8, bw+16, 80, "button", true)
	p.text(bold, to, w/2-18, by+43, 32, 2, "middle", `fill="`+dark+`"`)
	p.add(`<path d="M%s %sl20 12-20 12Z" fill="%s"/>`, n(w/2+bw/2-56), n(by+20), dark)
	p.statusBar(h-68, say("MAXIMUM MODE", "MODE MAKSIMUM"), "", say("END OF FILE", "AKHIR BERKAS"))
	p.screen()
	return p.bytes()
}
