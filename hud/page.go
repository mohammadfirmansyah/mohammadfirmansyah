package main

import (
	"bytes"
	"cmp"
	"embed"
	"fmt"
	"html"
	"sort"
	"strings"
	"text/template"
)

// The words of the page. They can be changed by hand: everything in {{ }}
// is filled in from the account.
//
//go:embed page.en.md page.id.md
var scripts embed.FS

// The README column of a GitHub profile is 831 to 846 wide on a large screen
// and shows two halves side by side. On a phone they follow each other.
const (
	wide = 828
	half = 412
)

// page is one language of the profile page. English is the main one and is
// what GitHub shows on the profile; the other one is a page of its own.
type page struct {
	*account
	Lang string
	hub  hub
	art  map[string][]byte // the panels, by file name
}

// document makes the README, its Indonesian edition, and all panels.
func document(h hub, a *account) (map[string][]byte, error) {
	art := map[string][]byte{"art/hero.svg": a.hero(false), "art/hero-phone.svg": a.hero(true)}
	got, all := a.unlocked()
	hero := fmt.Sprintf("%s, %s, level %d, %d of %d achievements. Maximum Edition. Desktop, web, mobile and learning.", a.Name, strings.ToLower(a.role("en")), a.Level, got, all)
	for lang, file := range map[string]string{"en": "README.md", "id": "README.id.md"} {
		t, err := template.ParseFS(scripts, "page."+lang+".md")
		if err != nil {
			return nil, err
		}
		p := page{a, lang, h, art}
		var b bytes.Buffer
		if err := t.Execute(&b, p); err != nil {
			return nil, err
		}
		art[file] = fmt.Appendf(nil, `<!-- This page draws itself. Change profile.json or hud/page.*.md, not this file: the next update would undo it. -->

%s

%s

%s
`, row(picture("art/hero.svg", hero, "https://github.com/"+a.User+"?tab=repositories", wide, true)),
			p.say("**English** · [Bahasa Indonesia]("+p.home("id")+")", "[English]("+p.home("en")+") · **Bahasa Indonesia**"), strings.TrimSpace(b.String()))
	}
	return art, nil
}

// home is the address of a page in its repository. Links to a section have to
// lead there: on a profile, GitHub does not scroll to the sections of a README.
func (p page) home(lang string) string {
	u := "https://github.com/" + p.User + "/" + p.User
	if lang == "id" {
		u += "/blob/main/README.id.md"
	}
	return u
}

// picture shows a panel. A panel with a phone edition changes on small screens.
func picture(file, alt, link string, width int, phone bool) string {
	s := fmt.Sprintf(`<img src="%s" alt="%s" width="%d">`, file, html.EscapeString(strings.Join(strings.Fields(alt), " ")), width)
	if phone {
		s = fmt.Sprintf(`<source media="(max-width: 1000px)" srcset="%s-phone.svg">`, strings.TrimSuffix(file, ".svg")) + s
	}
	if phone || link == "" { // without a link of its own, GitHub would link a bare picture to its file
		s = "<picture>" + s + "</picture>"
	}
	if link != "" {
		s = fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(link), s)
	}
	return s
}

func row(pictures ...string) string {
	return "<p>\n" + strings.Join(pictures, "\n") + "\n</p>"
}

// safe keeps a name from GitHub from being read as Markdown or HTML.
func safe(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune("\\`*_{}[]<>()#+!|&\"'~", r) {
			fmt.Fprintf(&b, "&#%d;", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (p page) say(en, id string) string { return words{en, id}.in(p.Lang) }

// plural is the English word for count things.
func plural(count int, word string) string {
	if count == 1 {
		return word
	}
	return word + "S"
}

// several writes a number with its word: "1 star", "2 stars".
func several(count int, word string) string {
	if count != 1 {
		word += "s"
	}
	return fmt.Sprintf("%d %s", count, word)
}

// file keeps a panel and returns its name.
func (p page) file(name string, svg []byte) string {
	name = "art/" + p.Lang + "/" + name + ".svg"
	p.art[name] = svg
	return name
}

// Cards are the four buttons at the top.
func (p page) Cards() string {
	claims := []words{
		{"Built. Tested. Published.", "Dibangun. Diuji. Terbit."},
		{"From goal to launch.", "Dari tujuan sampai terbit."},
		{"One code. Every screen.", "Satu kode. Semua layar."},
		{"Every mission teaches.", "Setiap misi mengajar."},
	}
	var list []string
	for i, m := range modes {
		claim, count := claims[i].in(p.Lang), p.Counts[m.class]
		if !p.Has(m.class) {
			continue
		}
		unit := []string{p.say(plural(count, "APP"), "APLIKASI")}
		if labs := len(p.Labs); m.class == "learning" && labs > 0 {
			unit = append(unit, fmt.Sprintf("%d %s", labs, p.say(plural(labs, "LAB"), "LAB")))
		}
		f := p.file("card-"+m.class, card(i, claim, count, unit...))
		list = append(list, picture(f, fmt.Sprintf("%s: %s %d %s.", m.word, claim, count, strings.ToLower(strings.Join(unit, ", "))), p.home(p.Lang)+"#"+m.class, half, false))
	}
	if len(list) == 0 {
		return ""
	}
	return row(list...)
}

// Band opens a section.
func (p page) Band(class, word string) string {
	f, count := "art/max-"+class+".svg", ""
	if c := p.Counts[class]; c > 0 {
		count = fmt.Sprintf("%02d", c)
	} else if class == "medals" {
		got, all := p.unlocked()
		count = fmt.Sprintf("%d/%d", got, all)
	}
	p.art[f] = band(word, class, count)
	return fmt.Sprintf(`<h3 id="%s">%s</h3>`, class, picture(f, "Maximum "+strings.ToLower(word), "", wide, false))
}

// Has reports whether a section has something to show.
func (p page) Has(class string) bool {
	return len(p.section(class)) > 0 || class == "learning" && p.Counts[class] > 0
}

// Since is the year of the first project of a class.
func (p page) Since(class string) int {
	first := p.Now.Year()
	for _, q := range p.Projects {
		if q.Class == class {
			first = min(first, q.repo.Created.Year())
		}
	}
	return first
}

// Tiles shows the projects of a section. One with a screenshot fills a row;
// the others share one.
func (p page) Tiles(class string) (string, error) {
	var list []string
	wait := ""
	for _, q := range p.section(class) {
		tile := picture(p.file("app-"+q.repo.Name, p.tile(q, p.Lang)), q.Title+": "+q.Text.in(p.Lang), q.repo.URL, half, false)
		s, err := p.shot(q, "tile", 360)
		switch {
		case err != nil:
			return "", err
		case s != "":
			list = append(list, tile, s)
		case wait == "":
			wait = tile
		default:
			list = append(list, wait, tile)
			wait = ""
		}
	}
	if wait != "" {
		list = append(list, wait)
	}
	s := row(list...)
	var live []string
	for _, q := range p.Projects {
		if u := q.live(); u != "" && q.Class == class {
			live = append(live, fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(u), safe(q.Title)))
		}
	}
	if len(live) > 0 {
		s += "\n\n<b>" + p.say("Live now:", "Sudah daring:") + "</b> " + strings.Join(live, " · ")
	}
	return s, nil
}

func (p page) shot(q project, place string, height float64) (string, error) {
	ph, err := q.photo(p.hub, p.User, place, p.Lang)
	if err != nil || ph == nil {
		return "", err
	}
	label := p.say("REAL SCREENSHOT", "LAYAR ASLI")
	f := p.file("shot-"+q.repo.Name+"-"+place, shot(q.Title, label, ph, height))
	return picture(f, q.Title+", "+strings.ToLower(label), q.repo.URL, half, false), nil
}

// Shots shows the pictures that projects have for these places.
func (p page) Shots(places ...string) (string, error) {
	var list []string
	for _, place := range places {
		for _, q := range p.Projects {
			s, err := p.shot(q, place, 398)
			if err != nil {
				return "", err
			}
			if s != "" {
				list = append(list, s)
			}
		}
	}
	if len(list) == 0 {
		return "", nil
	}
	return row(list...), nil
}

// Mission shows the newest release.
func (p page) Mission() (string, error) {
	q := p.Latest
	if q == nil {
		return "", nil
	}
	ph, err := q.photo(p.hub, p.User, "banner", p.Lang)
	if err == nil && ph == nil {
		ph, err = q.photo(p.hub, p.User, "tile", p.Lang)
	}
	if err != nil {
		return "", err
	}
	f := p.file("mission", p.mission(ph, p.Lang, false))
	p.file("mission-phone", p.mission(ph, p.Lang, true))
	when := date(q.Release.Published, p.Lang)
	alt := fmt.Sprintf("%s: %s %s, %s", p.say("Latest mission", "Misi terbaru"), q.Title, q.Release.Tag, when)
	return row(picture(f, alt, q.Release.URL, wide, true)) + fmt.Sprintf("\n\n<a href=\"%s\"><b>%s %s %s</b></a> · %s",
		html.EscapeString(q.Release.URL), p.say("Get", "Ambil"), safe(q.Title), safe(q.Release.Tag), when), nil
}

// Panels puts two drawn panels side by side.
func (p page) Panels(names ...string) (string, error) {
	var list []string
	for _, name := range names {
		var f, alt string
		switch name {
		case "player":
			f = p.file(name, p.player(p.Lang))
			alt = fmt.Sprintf(p.say("Level %d, %s. %s of %s XP. ", "Level %d, %s. %s dari %s XP. "), p.Level, strings.ToLower(p.Rank.in(p.Lang)), number(p.XP, p.Lang), number(p.NextXP, p.Lang)) +
				p.say(fmt.Sprintf("%d public repositories, %s, %s, %d released, %s.", len(p.Public), several(len(p.Projects), "project"), several(len(p.Labs), "course lab"), p.Released, several(p.Stars, "star")),
					fmt.Sprintf("%d repositori publik, %d proyek, %d lab kursus, %d dirilis, %d bintang.", len(p.Public), len(p.Projects), len(p.Labs), p.Released, p.Stars))
		case "campaign":
			f, alt = p.file(name, p.campaign(p.Lang)), p.say("New repositories by year: ", "Repositori baru per tahun: ")
			for i, y := range p.Years {
				if i > 0 {
					alt += ", "
				}
				alt += fmt.Sprintf("%d: %d", y.Year, y.Repos)
			}
		case "loadout":
			f, alt = p.file(name, p.loadout(p.Lang)), p.say("Projects by tool", "Proyek per alat")
			count := map[string]int{}
			for _, q := range p.Projects {
				count[q.tool()]++
			}
			for i, t := range ranked(count) {
				alt += fmt.Sprintf("%s %s %d", map[bool]string{true: ":", false: ","}[i == 0], t, count[t])
			}
		case "notes":
			f = p.file(name, p.notes(p.Lang))
			alt = fmt.Sprintf(p.say("A text editor from the eighties: %s, %s, Maximum Edition. Free and open source.", "Text editor tahun delapan puluhan: %s, %s, Maximum Edition. Gratis dan open source."), p.Full, strings.ToLower(p.role(p.Lang)))
		case "duo":
			f, alt = p.file(name, p.duo(p.Lang)), fmt.Sprintf(p.say("%s delivers the goal. Claude AI, the digital assistant, essential and magical, delivers the result.", "%s mengantar tujuan. Claude AI, asisten digital yang esensial dan magis, mengantar hasil."), p.Name)
		case "steps":
			f, alt = p.file(name, p.steps(p.Lang)), p.say("Goal, result, test, build, release, maintenance.", "Tujuan, hasil, uji coba, build, rilis, pemeliharaan.")
		default:
			return "", fmt.Errorf("no panel %q", name)
		}
		list = append(list, picture(f, alt, "", half, false))
	}
	return row(list...), nil
}

// Medals hangs up the achievements, the best ones first.
func (p page) Medals() string {
	list := p.medals()
	sort.SliceStable(list, func(i, j int) bool { return list[i].tier() > list[j].tier() })
	var all []string
	for i := 0; i < len(list); i += 3 {
		part := list[i:min(i+3, len(list))]
		var alt []string
		for _, m := range part {
			alt = append(alt, fmt.Sprintf("%s, %s, %d/%d. %s", strings.ToLower(m.name.in(p.Lang)), strings.ToLower(tiers[m.tier()].name.in(p.Lang)), m.have, m.next(), m.lesson.in(p.Lang)))
		}
		all = append(all, picture(p.file(fmt.Sprintf("medals-%d", i/3+1), wall(part, p.Lang)), strings.Join(alt, " "), "", half, false))
	}
	return row(all...)
}

// Unlocked says how many achievements there are already.
func (p page) Unlocked() string {
	got, all := p.unlocked()
	return fmt.Sprintf(p.say("%d of %d", "%d dari %d"), got, all)
}

// Goals explains what the achievements count.
func (p page) Goals() string {
	var b strings.Builder
	fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n| --- | --- | --- | --- | --- |\n", p.say("Achievement", "Pencapaian"), p.say("What counts", "Yang dihitung"), p.say("Now", "Kini"), p.say("Medal", "Medali"), p.say("Next goal", "Target berikutnya"))
	for _, m := range p.medals() {
		goal := fmt.Sprint(m.next())
		if m.tier() == 4 {
			goal = p.say("reached", "tercapai")
		}
		name := strings.ToLower(m.name.in(p.Lang))
		fmt.Fprintf(&b, "| %s | %s | %d | %s | %s |\n", strings.ToUpper(name[:1])+name[1:], m.counts.in(p.Lang), m.have, strings.ToLower(tiers[m.tier()].name.in(p.Lang)), goal)
	}
	return strings.TrimSpace(b.String())
}

// Editor introduces the account as a file in a text editor.
func (p page) Editor() string {
	f := p.file("editor", p.editor(p.Lang, false))
	p.file("editor-phone", p.editor(p.Lang, true))
	alt := fmt.Sprintf(p.say("A text editor in maximum mode: %s is an expert, with %d desktop, %d web and %d mobile apps. Free, open source and built to last.",
		"Text editor dalam mode maksimum: %s adalah ahlinya, dengan %d aplikasi desktop, %d web, dan %d mobile. Gratis, open source, dan dibuat untuk bertahan lama."),
		p.Name, p.Counts["desktop"], p.Counts["web"], p.Counts["mobile"])
	return row(picture(f, alt, "", wide, true))
}

// Share is the last panel: everything is there to be taken.
func (p page) Share() string {
	f := p.file("share", p.share(p.Lang, false))
	p.file("share-phone", p.share(p.Lang, true))
	return row(picture(f, p.say("Free. Open source. For everyone. Open my GitHub.", "Gratis. Open source. Untuk semua. Buka GitHub saya."), "https://github.com/"+p.User+"?tab=repositories", wide, true))
}

// Tools names what the apps of a class are mostly built with.
func (p page) Tools(class string) string {
	count := map[string]int{}
	for _, q := range p.Projects {
		if q.Class == class {
			count[q.tool()]++
		}
	}
	list := ranked(count)
	list = list[:min(3, len(list))]
	for i := range list {
		list[i] = safe(list[i])
	}
	return p.join(list)
}

func (p page) join(list []string) string {
	if len(list) < 2 {
		return strings.Join(list, "")
	}
	last := len(list) - 1
	return strings.Join(list[:last], ", ") + p.say(" and ", " dan ") + list[last]
}

// Theme links the projects that have a theme.
func (p page) Theme(theme string) string {
	var list []string
	for _, class := range classes {
		for _, q := range p.section(class) {
			if has(q.Themes, theme) && len(list) < 5 {
				list = append(list, fmt.Sprintf("[%s](%s)", safe(q.Title), q.repo.URL))
			}
		}
	}
	return p.join(list)
}

// Log tells what happened last.
func (p page) Log() string {
	var b strings.Builder
	fmt.Fprintf(&b, "| %s | %s | %s |\n| --- | --- | --- |\n", p.say("Date", "Tanggal"), p.say("Mission", "Misi"), p.say("What happened", "Yang terjadi"))
	for _, e := range p.log(6) {
		what := ""
		switch e.What {
		case "release":
			what = p.say("Released ", "Dirilis ") + fmt.Sprintf("[%s](%s), +%d XP", safe(e.Release.Tag), e.Release.URL, xpRelease)
		case "start":
			what = p.say("New project", "Proyek baru") + fmt.Sprintf(", +%d XP", xpProject)
		default:
			what = p.say("Updated", "Diperbarui")
		}
		fmt.Fprintf(&b, "| %s | [%s](%s) | %s |\n", strings.ReplaceAll(shortDate(e.When, p.Lang), " ", "&nbsp;"), safe(e.Title), e.repo.URL, what)
	}
	return strings.TrimSpace(b.String())
}

// List names every repository, by kind.
func (p page) List() string {
	names := map[string]string{"desktop": "Desktop", "web": "Web", "mobile": "Mobile", "other": p.say("More", "Lainnya")}
	var b strings.Builder
	for _, class := range classes {
		if p.Counts[class] == 0 {
			continue
		}
		fmt.Fprintf(&b, "**%s (%d)**\n\n| %s | %s | %s | %s | %s |\n| --- | --- | --- | --- | --- |\n", names[class], p.Counts[class], p.say("Project", "Proyek"), p.say("Built with", "Dibuat dengan"), p.say("Since", "Sejak"), p.say("Release", "Rilis"), p.say("Licence", "Lisensi"))
		for _, q := range p.Projects {
			if q.Class != class {
				continue
			}
			tag := ""
			if q.Release.Tag != "" {
				tag = fmt.Sprintf("[%s](%s)", safe(q.Release.Tag), q.Release.URL)
			}
			fmt.Fprintf(&b, "| [%s](%s) | %s | %d | %s | %s |\n", safe(q.Title), q.repo.URL, safe(q.Stack), q.repo.Created.Year(), tag, safe(cmp.Or(q.license(), "–")))
		}
		b.WriteString("\n")
	}
	p.forks(&b, p.say("Course labs", "Lab kursus"), p.Labs)
	p.forks(&b, p.say("Other forks", "Fork lain"), p.Forks)
	if p.Page {
		fmt.Fprintf(&b, "**%s (1)**\n\n[%s](https://github.com/%s/%s): %s\n", p.say("This page", "Halaman ini"), safe(p.User), p.User, p.User, p.say("the engine that draws it.", "mesin yang menggambarnya."))
	}
	return strings.TrimSpace(b.String())
}

// forks lists repositories that began as somebody else's, with their origin.
func (p page) forks(b *strings.Builder, name string, list []repo) {
	if len(list) == 0 {
		return
	}
	fmt.Fprintf(b, "**%s (%d)**\n\n| %s | %s | %s |\n| --- | --- | --- |\n", name, len(list), p.say("Repository", "Repositori"), p.say("Forked from", "Fork dari"), p.say("Since", "Sejak"))
	for _, r := range list {
		from := "–"
		if r.Parent != nil {
			from = fmt.Sprintf("[%s](%s)", safe(r.Parent.Owner.Login), r.Parent.URL)
		}
		fmt.Fprintf(b, "| [%s](%s) | %s | %d |\n", safe(p.labTitle(r)), r.URL, from, r.Created.Year())
	}
	b.WriteString("\n")
}

// Total is the number of public repositories.
func (p page) Total() int { return len(p.Public) }

// Month says when the account was last looked at. It changes the page at
// least once a month: GitHub stops a schedule that has been quiet for 60 days.
func (p page) Month() string {
	return fmt.Sprintf("%s %d", months[p.Lang][p.Now.Month()-1], p.Now.Year())
}

// Worth explains the XP.
func (p page) Worth(what string) int {
	return map[string]int{"project": xpProject, "release": xpRelease, "lab": xpLab, "star": xpStar}[what]
}

// Status is the size of the account in one line. Its parts add up.
func (p page) Status() string {
	parts := []string{p.say(several(len(p.Projects), "project"), fmt.Sprintf("%d proyek", len(p.Projects)))}
	if n := len(p.Labs); n > 0 {
		parts = append(parts, p.say(several(n, "course lab"), fmt.Sprintf("%d lab kursus", n)))
	}
	if n := len(p.Forks); n > 0 {
		parts = append(parts, p.say(several(n, "fork"), fmt.Sprintf("%d fork", n)))
	}
	if n := p.others(); n > 0 {
		parts = append(parts, fmt.Sprintf(p.say("%d more", "%d lainnya"), n))
	}
	if p.Page {
		parts = append(parts, p.say("this page", "halaman ini"))
	}
	total := fmt.Sprintf(p.say("**%d public repositories**", "**%d repositori publik**"), len(p.Public))
	if len(p.Public) == 1 {
		total = p.say("**1 public repository**", "**1 repositori publik**")
	}
	list := []string{total, p.join(parts)}
	if p.Released > 0 {
		list = append(list, fmt.Sprintf(p.say("%d released", "%d sudah dirilis"), p.Released))
	}
	list = append(list, fmt.Sprintf(p.say("on GitHub since %d", "di GitHub sejak %d"), p.Years[0].Year))
	return strings.Join(list, " · ")
}
