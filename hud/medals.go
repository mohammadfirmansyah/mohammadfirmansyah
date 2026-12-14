package main

import (
	"fmt"
	"strings"
)

// medal is something the account has earned with public work. It carries the
// lesson that came with it.
type medal struct {
	icon   string
	name   words
	counts words // what is counted
	have   int
	goals  [4]int // bronze, silver, gold, maximum
	lesson words
}

var tiers = []struct {
	name   words
	colour string
}{
	{words{"LOCKED", "TERKUNCI"}, "#5f8799"},
	{words{"BRONZE", "PERUNGGU"}, "#e09a62"},
	{words{"SILVER", "PERAK"}, "#d3e1ea"},
	{words{"GOLD", "EMAS"}, "#ffcf5e"},
	{words{"MAXIMUM", "MAKSIMUM"}, cyan},
}

// tier is 0 for a locked medal and 4 for the highest one.
func (m medal) tier() int {
	t := 0
	for t < 4 && m.have >= m.goals[t] {
		t++
	}
	return t
}

// next is the goal that leads to the next tier.
func (m medal) next() int { return m.goals[min(m.tier(), 3)] }

// medals counts what the account has done. Everything comes from public
// repositories, so the medals grow with them.
func (a *account) medals() []medal {
	tools := map[string]bool{}
	licensed, pictured, best, screens := 0, 0, 0, 0
	for _, p := range a.Projects {
		if t := p.tool(); t != "" {
			tools[t] = true
		}
		if p.license() != "" {
			licensed++
		}
		if p.Pictures["tile"] != "" {
			pictured++
		}
	}
	for _, y := range a.Years {
		best = max(best, y.Count)
	}
	for _, c := range classes[:3] {
		if a.Counts[c] > 0 {
			screens++
		}
	}
	first := a.Projects[len(a.Projects)-1].repo.Created
	years := a.Now.Year() - first.Year()
	if a.Now.YearDay() < first.YearDay() {
		years--
	}
	list := []medal{
		{"screens", words{"EVERY SCREEN", "SEMUA LAYAR"}, words{"of desktop, web and mobile", "dari desktop, web, dan mobile"}, screens, [4]int{1, 2, 3, 3}, words{"Design for the thumb, the mouse and the keyboard.", "Rancang untuk jempol, tetikus, dan keyboard."}},
		{"bolt", words{"SPEED MODE", "MODE KECEPATAN"}, words{"new projects in one year", "proyek baru dalam setahun"}, best, [4]int{5, 10, 20, 40}, words{"Speed comes from repeating the basics.", "Kecepatan datang dari dasar yang diulang."}},
		{"rocket", words{"PUBLISHER", "PENERBIT"}, words{"projects with a release", "proyek yang sudah dirilis"}, a.Released, [4]int{1, 10, 25, 60}, words{"An app is finished when someone else can run it.", "Aplikasi selesai saat orang lain bisa memakainya."}},
		{"blocks", words{"BUILDER", "PERAKIT"}, words{"public projects", "proyek publik"}, len(a.Projects), [4]int{5, 20, 50, 100}, words{"Small projects that get finished teach the most.", "Proyek kecil yang selesai mengajar paling banyak."}},
		{"learning", words{"CADET", "KADET"}, words{"course labs", "lab kursus"}, a.Labs, [4]int{5, 20, 50, 100}, words{"Type it yourself. Reading is only the first step.", "Ketik sendiri. Membaca baru langkah pertama."}},
		{"book", words{"HIDDEN TEACHER", "GURU TERSEMBUNYI"}, words{"apps that teach or play", "aplikasi belajar atau game"}, a.Counts["learning"], [4]int{1, 3, 10, 25}, words{"People remember what they play.", "Orang mengingat apa yang mereka mainkan."}},
		{"other", words{"POLYGLOT", "POLIGLOT"}, words{"languages and frameworks", "bahasa dan framework"}, len(tools), [4]int{2, 5, 10, 15}, words{"A new language is often an old idea in new words.", "Bahasa baru sering kali ide lama berkata baru."}},
		{"open", words{"OPEN ARMORY", "GUDANG TERBUKA"}, words{"projects with an open-source licence", "proyek berlisensi open source"}, licensed, [4]int{5, 15, 30, 75}, words{"Shared code gets read, and that makes it better.", "Kode yang dibagikan dibaca, lalu jadi lebih baik."}},
		{"shield", words{"VETERAN", "VETERAN"}, words{"years since the first project", "tahun sejak proyek pertama"}, years, [4]int{1, 3, 5, 10}, words{"Keep old projects. They show how far you came.", "Simpan proyek lama. Ia bukti sejauh mana melangkah."}},
		{"camera", words{"SHOWTIME", "TAMPIL"}, words{"projects with a screenshot", "proyek dengan tangkapan layar"}, pictured, [4]int{1, 5, 15, 40}, words{"One picture saves ten questions.", "Satu gambar menghemat sepuluh pertanyaan."}},
		{"star", words{"FIRST CONTACT", "KONTAK PERTAMA"}, words{"stars", "bintang"}, a.Stars, [4]int{1, 10, 100, 1000}, words{"The first star is the hardest to earn.", "Bintang pertama paling sulit didapat."}},
	}
	gold := 0
	for _, m := range list {
		if m.tier() >= 3 {
			gold++
		}
	}
	return append(list, medal{"crown", words{"COLLECTOR", "KOLEKTOR"}, words{"medals in gold or better", "medali emas atau lebih tinggi"}, gold, [4]int{3, 6, 9, 11}, words{"There is always one more mode to master.", "Selalu ada satu mode lagi untuk dikuasai."}})
}

// unlocked counts the medals that have been earned.
func (a *account) unlocked() (got, all int) {
	list := a.medals()
	for _, m := range list {
		if m.tier() > 0 {
			got++
		}
	}
	return got, len(list)
}

// wall hangs three medals on one panel.
func wall(list []medal, lang string) []byte {
	var all []string
	for _, m := range list {
		all = append(all, fmt.Sprintf("%s, %s, %d/%d: %s", strings.ToLower(m.name.in(lang)), strings.ToLower(tiers[m.tier()].name.in(lang)), m.have, m.next(), m.lesson.in(lang)))
	}
	p := newPic(600, 420, words{"Achievements", "Pencapaian"}.in(lang), strings.Join(all, " "))
	p.shell(90, 210, 480)
	p.style(cssIn + ".grow{animation:grow .9s both cubic-bezier(.2,.7,.2,1);transform-origin:150px 0}@keyframes grow{from{transform:scaleX(.2)}}.shine{animation:shine 4.5s steps(40) infinite}@keyframes shine{0%,70%{opacity:0}80%{opacity:.8}92%{opacity:0}}")
	for i, m := range list {
		t := m.tier()
		c := tiers[t].colour
		y := 24 + float64(i)*126
		if i > 0 {
			p.add(`<path d="M36 %sH564" stroke="%s" stroke-width="1.5"/>`, n(y-1), line)
		}
		cx, cy := 84.0, y+62
		p.mark(cx-46, cy-53, 92, 106, "medal", false)
		p.mark(150, y+103, 412, 8, "bar", false)
		if t > 0 {
			p.def(`<linearGradient id="m%d" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="%s" stop-opacity=".55"/><stop offset="1" stop-color="%s" stop-opacity=".08"/></linearGradient>`, i, c, c)
			p.add(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5" opacity=".6"/><path d="%s" fill="url(#m%d)" stroke="%s" stroke-width="3.5"/>`, hexagon(cx, cy, 53), c, hexagon(cx, cy, 45), i, c)
			p.icon(m.icon, cx, cy-4, 42, 3.4, white)
			p.add(`<path class="shine" style="animation-delay:%ss" d="%s" fill="none" stroke="#fff" stroke-width="3.5" opacity="0"/>`, n(1.2+float64(i)*.5), hexagon(cx, cy, 45))
		} else {
			p.add(`<path d="%s" fill="#0a1c27" stroke="%s" stroke-width="3" stroke-dasharray="7 6"/>`, hexagon(cx, cy, 45), c)
			p.icon("lock", cx, cy-4, 38, 3.2, c)
		}
		for k := range 4 { // one dot for each tier, so it can be told without colour
			fill := line
			if k < t {
				fill = c
			}
			p.add(`<circle cx="%s" cy="%s" r="3.2" fill="%s"/>`, n(cx-13.5+float64(k)*9), n(cy+28), fill)
		}
		have := p.text(mono, fmt.Sprintf("%d/%d", m.have, m.next()), 562, y+38, 25, 0, "end", `fill="`+ice+`"`)
		tier := p.text(mono, tiers[t].name.in(lang), 562-have-14, y+38, 22, 0, "end", `fill="`+c+`"`)
		name, size := bold.fit(m.name.in(lang), 31, 20, .5, 562-have-tier-14-18-150)
		p.text(bold, name, 150, y+38, size, .5, "start", `fill="`+white+`"`)
		lines, _ := medium.wrap(m.lesson.in(lang), 23, 412, 2)
		for k, s := range lines {
			p.text(medium, s, 150, y+76-float64(len(lines)-1)*10+float64(k)*25, 23, 0, "start", `fill="`+ice+`"`)
		}
		share := min(1, float64(m.have)/float64(m.next()))
		p.add(`<path d="M150 %sh412" stroke="%s" stroke-width="7"/><path class="grow" style="animation-delay:%ss" d="M150 %sh%s" stroke="%s" stroke-width="7"/>`, n(y+107), line, n(.2+float64(i)*.15), n(y+107), n(max(4, 412*share)), c)
	}
	p.screen()
	return p.bytes()
}
