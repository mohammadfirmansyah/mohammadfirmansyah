package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

// config is profile.json: things GitHub cannot know. A project that is not in
// it appears by itself, with the description, topics and files it has on GitHub.
type config struct {
	User     string             `json:"user"`
	FullName string             `json:"fullName"`
	Edition  time.Time          `json:"edition"` // work that is newer than this is placed first, as news
	Courses  []string           `json:"courses"` // forks from these accounts are course labs
	Projects map[string]project `json:"projects"`
	Years    map[string]words   `json:"years"`
}

type words struct {
	EN string `json:"en"`
	ID string `json:"id"`
}

func (w words) in(lang string) string {
	if lang == "id" && w.ID != "" {
		return w.ID
	}
	return w.EN
}

type project struct {
	Title    string            `json:"title"`
	Class    string            `json:"class"` // desktop, web, mobile or other
	Stack    string            `json:"stack"`
	Themes   []string          `json:"themes"` // learning, game, futuristic, retro
	Text     words             `json:"text"`
	About    *string           `json:"about"`    // the description on GitHub that Text was written for
	Pictures map[string]string `json:"pictures"` // place on the page: file in the project
	Order    int               `json:"order"`    // place in its section; 0 = only in the full list

	repo    repo
	Release release
	News    bool
}

var (
	classes = []string{"desktop", "web", "mobile", "other"}
	themes  = []string{"learning", "game", "futuristic", "retro"}
)

// account is everything the page is made from.
type account struct {
	User, Name, Full string
	Public           []repo    // every public repository: the number that GitHub shows
	Projects         []project // own work, newest first
	Labs             []repo    // forks of course exercises, with their origin
	Forks            []repo    // all other forks
	Page             bool      // the repository of this page is one of them
	Stars, Released  int
	Counts           map[string]int // by class and by theme; "learning" also counts games
	XP, Level        int
	NextXP           int
	Rank             words
	Years            []year
	Latest           *project // the newest release
	Now              time.Time

	cfg config
}

type year struct {
	Year, Repos, Projects int
	Stacks                []string
	Text                  words
}

func settings(file string) (config, error) {
	var c config
	b, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	if err != nil {
		return c, fmt.Errorf("%s: %w", file, err)
	}
	// the workflow knows the account, also after it has been renamed
	if o := os.Getenv("GITHUB_REPOSITORY_OWNER"); o != "" {
		c.User = o
	}
	return c, nil
}

// read asks GitHub about the account. Any failure ends the update, so a bad
// moment of the network never damages the page.
func read(h hub, cfg config, now time.Time) (*account, error) {
	a := &account{User: cfg.User, Full: cfg.FullName, Now: now.UTC(), cfg: cfg}
	var who person
	if err := h.get("/users/"+cfg.User, &who); err != nil {
		return nil, err
	}
	a.Name = strings.TrimSpace(who.Name)
	if a.Name == "" {
		a.Name = who.Login
	}
	if a.Full == "" {
		a.Full = a.Name
	}
	var repos []repo
	for p := 1; ; p++ {
		var list []repo
		if err := h.get(fmt.Sprintf("/users/%s/repos?type=owner&per_page=100&page=%d", cfg.User, p), &list); err != nil {
			return nil, err
		}
		repos = append(repos, list...)
		if len(list) < 100 {
			break
		}
	}
	if err := a.follow(h, repos); err != nil {
		return nil, err
	}
	for _, r := range repos {
		if r.Private {
			continue
		}
		a.Public = append(a.Public, r)
		if strings.EqualFold(r.Name, cfg.User) { // this page itself
			a.Page = true
			continue
		}
		a.Stars += r.Stars
		if r.Fork && a.cfg.Projects[r.Name].Order == 0 {
			var full repo // the list does not say what a fork was made from
			if err := h.get("/repos/"+cfg.User+"/"+r.Name, &full); err != nil {
				return nil, err
			}
			if o := full.Parent; o != nil && (has(cfg.Courses, o.Owner.Login) || course.MatchString(o.Owner.Login+"/"+o.Name)) {
				a.Labs = append(a.Labs, full)
			} else {
				a.Forks = append(a.Forks, full)
			}
			continue
		}
		var tree struct {
			Tree      []file `json:"tree"`
			Truncated bool   `json:"truncated"`
		}
		err := h.get("/repos/"+cfg.User+"/"+r.Name+"/git/trees/"+url.PathEscape(r.Branch)+"?recursive=1", &tree)
		if errors.Is(err, errNotFound) {
			continue // still empty
		} else if err != nil {
			return nil, err
		}
		r.files = tree.Tree
		if has(r.Topics, "no-profile") {
			continue
		}
		p := a.describe(r, !tree.Truncated)
		if err := h.get("/repos/"+cfg.User+"/"+r.Name+"/releases/latest", &p.Release); err != nil && !errors.Is(err, errNotFound) {
			return nil, err
		}
		a.Projects = append(a.Projects, p)
	}
	if len(a.Projects) == 0 {
		return nil, errors.New("no projects found")
	}
	a.sum()
	return a, nil
}

// course tells a course lab from other forks by where it came from.
var course = regexp.MustCompile(`(?i)(^|[-_/])(labs?|courses?|learn|learning|academy|bootcamp|training|skills|dicoding|coursera|edx)([-_/]|$)`)

// labTitle names a lab. Some courses put a code of five letters in front.
func (a *account) labTitle(r repo) string {
	if t := a.cfg.Projects[r.Name].Title; t != "" {
		return t
	}
	return title(labCode.ReplaceAllString(r.Name, ""))
}

var labCode = regexp.MustCompile(`^[a-z]{5}-`)

// others counts what is in no list of its own: repositories that are still
// empty or are kept off the page.
func (a *account) others() int {
	n := len(a.Public) - len(a.Projects) - len(a.Labs) - len(a.Forks)
	if a.Page {
		n--
	}
	return n
}

// follow keeps the settings of a project that has got a new name: GitHub
// still answers to the old one.
func (a *account) follow(h hub, repos []repo) error {
	known := map[string]bool{}
	for _, r := range repos {
		known[r.Name] = true
	}
	names := make([]string, 0, len(a.cfg.Projects))
	for name := range a.cfg.Projects {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, old := range names {
		if known[old] {
			continue
		}
		var r repo
		if err := h.get("/repos/"+a.cfg.User+"/"+old, &r); errors.Is(err, errNotFound) {
			continue // deleted or private now
		} else if err != nil {
			return err
		}
		if _, taken := a.cfg.Projects[r.Name]; known[r.Name] && !taken {
			p := a.cfg.Projects[old]
			p.Title = "" // the new name is the new title
			a.cfg.Projects[r.Name] = p
		}
	}
	return nil
}

// describe joins what GitHub knows with what profile.json says. Where the
// project has changed since then, GitHub is right.
func (a *account) describe(r repo, allFiles bool) project {
	p := a.cfg.Projects[r.Name]
	p.repo = r
	class, stack := detect(r)
	if said := topicClasses(r); p.Class == "" || len(said) == 1 && said[0] != p.Class {
		p.Class = class
	}
	if tool, _, _ := strings.Cut(stack, " · "); p.Stack == "" || tool != "" && tool != p.tool() {
		p.Stack = stack
	}
	about := strings.Join(strings.Fields(r.Description), " ")
	if p.About != nil && about != "" && about != *p.About {
		p.Text = words{}
	}
	if p.Title == "" {
		p.Title = title(r.Name)
	}
	p.Themes = slices.Clone(p.Themes)
	for _, t := range themes {
		if !has(p.Themes, t) && (has(r.Topics, themeTopics[t]...) || themeWords[t].MatchString(r.Description)) {
			p.Themes = append(p.Themes, t)
		}
	}
	if p.Text.EN == "" && medium.knows(about) {
		p.Text = words{EN: about}
	}
	if p.Text.EN == "" {
		p.Text = words{"A public project. The mission files are in its repository.", "Proyek publik. Berkas misinya ada di repositorinya."}
		if p.Stack != "" {
			p.Text = words{"Built with " + p.Stack + ". The mission files are in its repository.", "Dibuat dengan " + p.Stack + ". Berkas misinya ada di repositorinya."}
		}
	}
	pictures := map[string]string{}
	for place, f := range p.Pictures {
		if !allFiles || slices.ContainsFunc(r.files, func(g file) bool { return g.Path == strings.ReplaceAll(f, "{lang}", "en") }) {
			pictures[place] = f
		}
	}
	if f := screenshot(r.files); pictures["tile"] == "" && f != "" {
		pictures["tile"] = f
	}
	p.Pictures = pictures
	return p
}

func has(list []string, want ...string) bool {
	for _, w := range want {
		if slices.Contains(list, w) {
			return true
		}
	}
	return false
}

var themeTopics = map[string][]string{
	"learning":   {"learning", "learn", "education", "educational", "e-learning", "elearning", "quiz", "belajar", "edukasi"},
	"game":       {"game", "games", "game-development", "gamification", "mobile-game", "permainan"},
	"futuristic": {"futuristic", "futuristik", "hud", "sci-fi"},
	"retro":      {"retro", "jadul", "vintage", "pixel-art", "8-bit"},
}

var themeWords = map[string]*regexp.Regexp{
	"learning":   regexp.MustCompile(`(?i)\b(belajar|pembelajaran|edukasi|educational|e-learning|quiz|kuis)\b`),
	"game":       regexp.MustCompile(`(?i)\b(game|permainan)\b`),
	"futuristic": regexp.MustCompile(`(?i)\b(futuristic|futuristik)\b`),
	"retro":      regexp.MustCompile(`(?i)\b(retro|jadul)\b`),
}

// signs tell from its files what an app is built with. The first one found
// wins; a pattern without "/" looks in the main folder.
var signs = []struct{ file, class, stack string }{
	{"pubspec.yaml", "mobile", "Flutter"},
	{"src-tauri", "desktop", "Tauri"},
	{"wails.json", "desktop", "Go · Wails"},
	{"electron-builder.*", "desktop", "Electron"},
	{"project.godot", "desktop", "Godot"},
	{"ProjectSettings", "desktop", "Unity"},
	{"artisan", "web", "Laravel"},
	{"spark", "web", "CodeIgniter"},
	{"application/config/autoload.php", "web", "CodeIgniter"},
	{"next.config.*", "web", "Next.js"},
	{"nuxt.config.*", "web", "Nuxt"},
	{"astro.config.*", "web", "Astro"},
	{"svelte.config.*", "web", "Svelte"},
	{"angular.json", "web", "Angular"},
	{"manage.py", "web", "Django"},
	{"metro.config.js", "mobile", "React Native"},
	{"app.json", "mobile", "React Native"},
	{"app/src/main/AndroidManifest.xml", "mobile", "Android"},
	{"settings.gradle*", "mobile", "Android"},
	{"*.xcodeproj", "mobile", "iOS"},
	{"vite.config.*", "web", ""},
	{"index.html", "web", ""},
	{"index.php", "web", ""},
	{"*.sln", "desktop", ""},
	{"*.csproj", "desktop", ""},
}

// topicClass: what a repository says about itself on GitHub.
var topicClass = map[string][]string{
	"desktop": {"desktop", "desktop-app", "desktop-application", "windows", "windows-app", "linux-app", "macos-app", "gui"},
	"web":     {"web", "web-app", "webapp", "web-application", "website"},
	"mobile":  {"mobile", "mobile-app", "android", "android-app", "ios", "ios-app"},
}

var wordClass = map[string]*regexp.Regexp{
	"desktop": regexp.MustCompile(`(?i)\b(desktop|windows|linux|gui)\b`),
	"web":     regexp.MustCompile(`(?i)\b(web|website|web app|situs)\b`),
	"mobile":  regexp.MustCompile(`(?i)\b(mobile|android|ios|iphone)\b`),
}

// detect finds out what kind of app a repository holds and what it is built
// with: from its files first, then its topics, then its description.
func detect(r repo) (class, stack string) {
	class, stack = "other", r.Language
	for _, s := range signs {
		if !contains(r.files, s.file) || s.file == "app.json" && r.Language != "JavaScript" && r.Language != "TypeScript" {
			continue
		}
		class = s.class
		if s.stack != "" {
			stack = s.stack
		}
		break
	}
	switch stack {
	case "Android", "iOS":
		if r.Language != "" {
			stack = r.Language + " · " + stack
		}
	case "Flutter": // a project says with its folders where it runs
		if !contains(r.files, "android") && !contains(r.files, "ios") {
			if contains(r.files, "web") {
				class = "web"
			} else if contains(r.files, "windows") || contains(r.files, "linux") || contains(r.files, "macos") {
				class = "desktop"
			}
		}
	}
	if said := topicClasses(r); len(said) > 0 {
		if !has(said, class) {
			class = said[0]
		}
		return class, stack
	}
	if class == "other" {
		for _, c := range classes[:3] {
			if wordClass[c].MatchString(r.Description) {
				return c, stack
			}
		}
	}
	return class, stack
}

// topicClasses lists the classes that the topics of a repository name.
func topicClasses(r repo) []string {
	var list []string
	for _, c := range classes[:3] {
		if has(r.Topics, topicClass[c]...) {
			list = append(list, c)
		}
	}
	return list
}

func contains(files []file, pattern string) bool {
	return slices.ContainsFunc(files, func(f file) bool {
		ok, _ := path.Match(pattern, f.Path)
		return ok
	})
}

var (
	shotPath = regexp.MustCompile(`(?i)(screenshot|screen-shot|tangkapan)[^/]*(/.*)?\.(png|jpe?g|webp)$`)
	shotMain = regexp.MustCompile(`(?i)(dashboard|home|main|utama|beranda)[^/]*$`)
)

// screenshot looks for a picture of the running app among the files.
func screenshot(files []file) string {
	best := ""
	for _, f := range files {
		if !shotPath.MatchString(f.Path) || f.Size < 8<<10 || f.Size > maxPicture {
			continue
		}
		if best == "" || shotMain.MatchString(f.Path) && !shotMain.MatchString(best) {
			best = f.Path
		}
	}
	return best
}

var (
	humps    = regexp.MustCompile(`([a-z0-9])([A-Z])|([A-Z])([A-Z][a-z])`)
	acronyms = map[string]string{"pos": "POS", "api": "API", "ui": "UI", "ai": "AI", "css": "CSS", "html": "HTML", "usb": "USB", "sms": "SMS", "qr": "QR", "crud": "CRUD", "iot": "IoT", "sqlite": "SQLite", "db": "DB", "github": "GitHub", "5g": "5G"}
)

// title turns "my_todo-app" or "myTodoApp" into "My Todo App".
func title(name string) string {
	for range 2 { // a lone capital, as in "whatACatch", needs a second look
		name = humps.ReplaceAllString(name, "$1$3 $2$4")
	}
	list := strings.FieldsFunc(name, func(r rune) bool { return strings.ContainsRune("-_. ", r) })
	for i, w := range list {
		if a, ok := acronyms[strings.ToLower(w)]; ok {
			list[i] = a
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		list[i] = string(r)
	}
	return strings.NewReplacer("Git Hub", "GitHub", "Fire Base", "Firebase").Replace(strings.Join(list, " "))
}

// What counts is work that is there for everybody to see.
const (
	xpProject = 100
	xpRelease = 50
	xpLab     = 10
	xpStar    = 10
)

// levelStart returns the XP at which a level begins.
func levelStart(level int) int { return 125 * level * (level - 1) }

func rank(level int) words {
	switch {
	case level >= 14:
		return words{"LEGEND", "LEGENDA"}
	case level >= 9:
		return words{"MASTER", "MASTER"}
	case level >= 5:
		return words{"EXPERT", "AHLI"}
	case level >= 3:
		return words{"SPECIALIST", "SPESIALIS"}
	}
	return words{"OPERATOR", "OPERATOR"}
}

func (a *account) sum() {
	sort.SliceStable(a.Projects, func(i, j int) bool {
		x, y := a.Projects[i].repo, a.Projects[j].repo
		return x.Created.After(y.Created) || x.Created.Equal(y.Created) && x.Name < y.Name
	})
	a.Counts = map[string]int{}
	years := map[int]*year{}
	stacks := map[int]map[string]int{}
	for _, r := range a.Public {
		y := r.Created.Year()
		if years[y] == nil {
			years[y] = &year{Year: y, Text: a.cfg.Years[fmt.Sprint(y)]}
			stacks[y] = map[string]int{}
		}
		years[y].Repos++
	}
	for i := range a.Projects {
		p := &a.Projects[i]
		p.News = p.Order == 0 && (p.repo.Created.After(a.cfg.Edition) || p.Release.Published.After(a.cfg.Edition))
		a.Counts[p.Class]++
		if has(p.Themes, "learning", "game") {
			a.Counts["learning"]++
		}
		if p.Release.Tag != "" {
			a.Released++
			if a.Latest == nil || p.Release.Published.After(a.Latest.Release.Published) {
				a.Latest = p
			}
		}
		y := p.repo.Created.Year()
		years[y].Projects++
		stacks[y][p.tool()]++
	}
	for y, v := range years {
		v.Stacks = ranked(stacks[y])
		a.Years = append(a.Years, *v)
	}
	sort.Slice(a.Years, func(i, j int) bool { return a.Years[i].Year < a.Years[j].Year })
	a.XP = xpProject*len(a.Projects) + xpRelease*a.Released + xpLab*len(a.Labs) + xpStar*a.Stars
	for a.Level = 1; levelStart(a.Level+1) <= a.XP; a.Level++ {
	}
	a.NextXP, a.Rank = levelStart(a.Level+1), rank(a.Level)
}

// xp is what a project is worth.
func (p project) xp() int {
	v := xpProject + xpStar*p.repo.Stars
	if p.Release.Tag != "" {
		v += xpRelease
	}
	return v
}

// license returns the open-source licence that a project names for itself.
func (p project) license() string {
	l := p.repo.License
	if l == nil || l.ID == "" || l.ID == "NOASSERTION" {
		return ""
	}
	if p.tool() == "CodeIgniter" && contains(p.repo.files, "license.txt") {
		return "" // that file belongs to the framework
	}
	return l.ID
}

// tool is the main thing a project is built with.
func (p project) tool() string {
	s, _, _ := strings.Cut(p.Stack, " · ")
	return s
}

// ranked returns the names with the most projects first.
func ranked(count map[string]int) []string {
	var list []string
	for name := range count {
		if name != "" {
			list = append(list, name)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		m, n := count[list[i]], count[list[j]]
		return m > n || m == n && list[i] < list[j]
	})
	return list
}

const maxTiles = 8

// section returns what a part of the page shows: news first, then the chosen
// projects in their order.
func (a *account) section(class string) []project {
	var news, chosen []project
	for _, p := range a.Projects {
		switch {
		case p.Class != class:
		case p.News:
			news = append(news, p)
		case p.Order > 0:
			chosen = append(chosen, p)
		}
	}
	sort.SliceStable(news, func(i, j int) bool { return news[i].moved().After(news[j].moved()) })
	sort.SliceStable(chosen, func(i, j int) bool { return chosen[i].Order < chosen[j].Order })
	all := append(news, chosen...)
	return all[:min(len(all), maxTiles)]
}

// moved is when a project was born or last released.
func (p project) moved() time.Time {
	if p.Release.Published.After(p.repo.Created) {
		return p.Release.Published
	}
	return p.repo.Created
}

// live returns the address where a web app runs, if it has one of its own.
func (p project) live() string {
	u, err := url.Parse(strings.TrimSpace(p.repo.Homepage))
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || strings.HasSuffix(u.Host, "github.com") {
		return ""
	}
	return u.String()
}

type event struct {
	When time.Time
	What string // release, start or update
	project
}

// log returns the latest thing that happened to each project, newest first.
func (a *account) log(count int) []event {
	var list []event
	for _, p := range a.Projects {
		const day = 24 * time.Hour
		e := event{p.repo.Pushed, "update", p}
		if p.Release.Tag != "" && p.Release.Published.Add(day).After(p.repo.Pushed) {
			e = event{p.Release.Published, "release", p}
		} else if p.repo.Created.Add(day).After(p.repo.Pushed) {
			e = event{p.repo.Created, "start", p}
		}
		list = append(list, e)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].When.After(list[j].When) })
	return list[:min(len(list), count)]
}
