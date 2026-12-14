package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// github is a small GitHub that holds one account.
type github struct {
	name    string
	repos   []*stored
	renamed map[string]string
	broken  string // requests for this path fail
	asked   int
}

type stored struct {
	repo
	tree    []string
	release string // tag
	when    time.Time
	course  string // the account that a fork comes from
	license string
}

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

// add puts a repository into the account. The files decide what it is.
func (g *github) add(name, created, language, about string, files ...string) *stored {
	s := &stored{repo: repo{Name: name, URL: "https://github.com/someone/" + name, Description: about, Language: language, Branch: "main", Created: day(created), Pushed: day(created)}, tree: files}
	g.repos = append(g.repos, s)
	return s
}

func (g *github) find(name string) *stored {
	if n, ok := g.renamed[name]; ok {
		name = n
	}
	for _, s := range g.repos {
		if s.Name == name {
			return s
		}
	}
	return nil
}

func (g *github) remove(name string) {
	for i, s := range g.repos {
		if s.Name == name {
			g.repos = append(g.repos[:i], g.repos[i+1:]...)
			return
		}
	}
}

func (s *stored) json() map[string]any {
	m := map[string]any{"name": s.Name, "html_url": s.URL, "description": s.Description, "homepage": s.Homepage, "language": s.Language, "default_branch": s.Branch,
		"topics": s.Topics, "fork": s.course != "", "stargazers_count": s.Stars, "created_at": s.Created, "pushed_at": s.Pushed}
	if s.license != "" {
		m["license"] = map[string]string{"spdx_id": s.license}
	}
	return m
}

func (g *github) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.asked++
	if g.broken != "" && strings.Contains(r.URL.Path, g.broken) {
		http.Error(w, "a bad moment", http.StatusBadGateway)
		return
	}
	answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	p := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch {
	case len(p) == 2 && p[0] == "users":
		answer(map[string]string{"login": "someone", "name": g.name, "blog": "https://elsewhere.example/someone"})
		return
	case len(p) == 3 && p[0] == "users" && p[2] == "repos":
		list := []any{}
		if r.URL.Query().Get("page") == "1" {
			for _, s := range g.repos {
				list = append(list, s.json())
			}
		}
		answer(list)
		return
	}
	var s *stored
	if len(p) >= 3 && p[0] == "repos" {
		s = g.find(p[2])
	}
	switch {
	case s == nil:
	case len(p) == 3:
		m := s.json()
		if s.course != "" {
			m["parent"] = map[string]any{"name": s.Name, "html_url": "https://github.com/" + s.course + "/" + s.Name, "owner": map[string]string{"login": s.course}}
		}
		answer(m)
		return
	case p[3] == "git":
		if len(s.tree) == 0 {
			http.Error(w, "Git Repository is empty.", http.StatusConflict)
			return
		}
		list := []file{}
		seen := map[string]bool{}
		for _, f := range s.tree {
			for i := range f {
				if f[i] == '/' && !seen[f[:i]] {
					seen[f[:i]] = true
					list = append(list, file{Path: f[:i], Type: "tree"})
				}
			}
			list = append(list, file{f, "blob", 50 << 10})
		}
		answer(map[string]any{"tree": list, "truncated": false})
		return
	case p[3] == "releases" && s.release != "":
		answer(map[string]any{"tag_name": s.release, "html_url": s.URL + "/releases/tag/" + s.release, "published_at": s.when})
		return
	case p[3] == "contents":
		im := image.NewRGBA(image.Rect(0, 0, 640, 400))
		im.Set(5, 5, color.White)
		_ = png.Encode(w, im)
		return
	}
	http.NotFound(w, r)
}

// small is an account like the one this page was made for.
func small() *github {
	g := &github{name: "Ada", renamed: map[string]string{}}
	modem := g.add("modem-dashboard", "2026-12-04", "Go", "A dashboard for modems", "main.go", "docs/screenshots/en/main.png", "docs/screenshots/id/main.png")
	modem.Topics, modem.release, modem.when, modem.license = []string{"windows"}, "v2026.1", day("2026-12-14"), "Apache-2.0"
	g.add("shop", "2026-02-13", "Blade", "", "artisan", "composer.json")
	chat := g.add("chat_app", "2025-11-04", "Dart", "Chat", "pubspec.yaml", "android/build.gradle", "web/index.html")
	chat.Topics, chat.release, chat.when, chat.license = []string{"web-app", "mobile-app", "desktop-app"}, "v1.0.0", day("2025-11-05"), "MIT"
	g.add("myTodoApp", "2025-10-27", "JavaScript", "Todo", "app.json", "App.js")
	class := g.add("class-room", "2022-09-28", "CSS", "", "application/config/autoload.php", "license.txt")
	class.license = "MIT"
	g.add("someone", "2025-01-01", "", "", "README.md") // the page itself
	g.add("nothing-yet", "2026-01-01", "", "")
	g.add("lab-one", "2025-10-20", "JavaScript", "", "App.js").course = "a-school"
	g.add("a-library", "2025-10-21", "Go", "", "main.go").course = "somebody-else"
	return g
}

const settingsFile = `{
  "user": "someone", "fullName": "Ada L.", "edition": "2026-12-15T23:59:59Z", "courses": ["a-school"],
  "projects": {
    "modem-dashboard": {"title": "Modem Dashboard", "class": "desktop", "stack": "Go · Windows", "themes": ["learning", "game", "futuristic", "retro"], "order": 1,
      "pictures": {"banner": "docs/screenshots/{lang}/main.png", "learning": "docs/screenshots/{lang}/gone.png"},
      "text": {"en": "Explains modems.", "id": "Menjelaskan modem."}, "about": "A dashboard for modems"},
    "shop": {"title": "Shop", "class": "web", "stack": "Laravel · Bootstrap", "order": 1, "text": {"en": "A cash register.", "id": "Aplikasi kasir."}, "about": ""},
    "class-room": {"title": "Classroom", "class": "web", "themes": ["learning"], "order": 2, "text": {"en": "Ask without fear.", "id": "Berani bertanya."}, "about": ""},
    "chat_app": {"title": "ChatHub", "class": "mobile", "stack": "Flutter · Socket.IO", "order": 1, "text": {"en": "Talk.", "id": "Ngobrol."}, "about": "Chat"}
  },
  "years": {"2022": {"en": "THE START", "id": "AWAL"}}
}`

// site is a profile repository on disk with a GitHub behind it.
type site struct {
	t    *testing.T
	g    *github
	root string
	hub  hub
	now  time.Time
}

func newSite(t *testing.T, g *github) *site {
	t.Setenv("GITHUB_REPOSITORY_OWNER", "")
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	s := &site{t, g, t.TempDir(), hub{srv.URL, "", time.Millisecond}, day("2026-12-16")}
	if err := os.WriteFile(filepath.Join(s.root, "profile.json"), []byte(settingsFile), 0o644); err != nil {
		t.Fatal(err)
	}
	old := look
	look = func(p *pic) {
		for _, c := range p.crowded() {
			t.Errorf("%s: %s", p.title, c)
		}
	}
	t.Cleanup(func() { look = old })
	return s
}

// draw makes both pages, checks what is always true, and returns them, the
// English one first.
func (s *site) draw() string {
	s.t.Helper()
	if err := run(s.root, s.hub, s.now); err != nil {
		s.t.Fatal(err)
	}
	english := s.read("README.md")
	indonesian := s.read("README.id.md")
	if strings.Contains(english, "Semua sistem") || strings.Contains(indonesian, "Systems online") {
		s.t.Error("the languages are mixed")
	}
	addsUp(s.t, english)
	page := english + indonesian
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?:src|srcset)="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		used[m[1]] = true
		if _, err := os.Stat(filepath.Join(s.root, filepath.FromSlash(m[1]))); err != nil {
			s.t.Errorf("the page shows %s, which is not there", m[1])
		}
	}
	err := filepath.WalkDir(filepath.Join(s.root, "art"), func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name, _ := filepath.Rel(s.root, file)
		if !used[filepath.ToSlash(name)] {
			s.t.Errorf("%s is not used", name)
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		checkPanel(s.t, name, b)
		return nil
	})
	if err != nil {
		s.t.Fatal(err)
	}
	for text, home := range map[string]string{english: "https://github.com/someone/someone", indonesian: "https://github.com/someone/someone/blob/main/README.id.md"} {
		for _, m := range regexp.MustCompile(`href="([^"#]*)#([^"]+)"`).FindAllStringSubmatch(text, -1) {
			if m[1] != home || !strings.Contains(text, `id="`+m[2]+`"`) {
				s.t.Errorf("%s leads to no section", m[0])
			}
		}
	}
	for _, bad := range []string{"{{", "}}", "<no value>", "%!", "AT+"} {
		if strings.Contains(page, bad) {
			s.t.Errorf("the page holds %q", bad)
		}
	}
	// the page leads to GitHub, to its own parts, and to apps that are online
	for _, m := range regexp.MustCompile(`href="([^"]*)"|\]\(([^)]*)\)`).FindAllStringSubmatch(page, -1) {
		to := m[1] + m[2]
		if !strings.HasPrefix(to, "https://github.com/") && to != "hud" && to != "https://game.example" {
			s.t.Errorf("the page leads to %s", to)
		}
	}
	if o, c := strings.Count(page, "<details>"), strings.Count(page, "</details>"); o != c {
		s.t.Errorf("%d folds are opened and %d closed", o, c)
	}
	return page
}

// addsUp checks that the parts of the account make up the number that GitHub
// shows: in the first line and in the full list.
func addsUp(t *testing.T, page string) {
	t.Helper()
	m := regexp.MustCompile(`\*\*(\d+) public repositor(?:y|ies)\*\* · ([^·\n]*)`).FindStringSubmatch(page)
	if m == nil {
		t.Error("the page does not say how many repositories there are")
		return
	}
	sum := func(numbers [][]string) (n int) {
		for _, v := range numbers {
			k, _ := strconv.Atoi(v[1])
			n += k
		}
		return n
	}
	total, _ := strconv.Atoi(m[1])
	parts := sum(regexp.MustCompile(`(\d+) `).FindAllStringSubmatch(m[2], -1))
	if strings.Contains(m[2], "this page") {
		parts++
	}
	if parts != total {
		t.Errorf("%q adds up to %d", m[0], parts)
	}
	listed := sum(regexp.MustCompile(`(?m)^\*\*[A-Z][a-z ]+ \((\d+)\)\*\*$`).FindAllStringSubmatch(page, -1))
	if more := regexp.MustCompile(`(\d+) more`).FindStringSubmatch(m[2]); more != nil { // empty or kept off the page
		k, _ := strconv.Atoi(more[1])
		listed += k
	}
	if listed != total {
		t.Errorf("the full list has %d of %d repositories", listed, total)
	}
}

func (s *site) read(name string) string {
	s.t.Helper()
	b, err := os.ReadFile(filepath.Join(s.root, name))
	if err != nil {
		s.t.Fatal(err)
	}
	return string(b)
}

func checkPanel(t *testing.T, name string, b []byte) {
	t.Helper()
	ids := map[string]bool{}
	var want []string
	for d := xml.NewDecoder(bytes.NewReader(b)); ; {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return
		}
		e, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if e.Name.Local == "script" || e.Name.Local == "foreignObject" {
			t.Errorf("%s: holds <%s>", name, e.Name.Local)
		}
		for _, a := range e.Attr {
			switch a.Name.Local {
			case "id":
				ids[a.Value] = true
			case "href":
				if strings.HasPrefix(a.Value, "#") {
					want = append(want, a.Value[1:])
				} else if !strings.HasPrefix(a.Value, "data:image/") {
					t.Errorf("%s: leads to %.60s", name, a.Value)
				}
			default:
				if m := regexp.MustCompile(`url\(#([^)]+)\)`).FindStringSubmatch(a.Value); m != nil {
					want = append(want, m[1])
				}
			}
		}
	}
	for _, id := range want {
		if !ids[id] {
			t.Errorf("%s: nothing has the id %q", name, id)
		}
	}
	for _, bad := range []string{"NaN", "Inf", "%!"} {
		if bytes.Contains(bytes.ReplaceAll(b, []byte("base64"), nil), []byte(`"`+bad)) {
			t.Errorf("%s: holds %s", name, bad)
		}
	}
}

func holds(t *testing.T, page string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(page, w) {
			t.Errorf("the page does not hold %q", w)
		}
	}
}

func lacks(t *testing.T, page string, bad ...string) {
	t.Helper()
	for _, w := range bad {
		if strings.Contains(page, w) {
			t.Errorf("the page still holds %q", w)
		}
	}
}

func TestPage(t *testing.T) {
	s := newSite(t, small())
	page := s.draw()
	holds(t, page, "I am **Ada**, expert developer", "Saya **Ada**, developer ahli", "**9 public repositories** · 5 projects, 1 course lab, 1 fork, 1 more and this page · 2 released",
		"**Course labs (1)**", "[Lab One](https://github.com/someone/lab-one) | [a-school]", "**Other forks (1)**", "[A Library]",
		`href="https://github.com/someone/someone#desktop"`, `href="https://github.com/someone/someone/blob/main/README.id.md#mobile"`,
		"Modem Dashboard: Explains modems.", "Modem Dashboard: Menjelaskan modem.", "Classroom: Ask without fear.", "Get Modem Dashboard v2026.1", "art/en/shot-modem-dashboard-tile.svg")
	lacks(t, page, "nothing-yet", "shot-modem-dashboard-learning") // empty, and a picture that is gone

	// nothing has happened: nothing may change
	if err := run(s.root, s.hub, s.now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if n, err := write(s.root, map[string][]byte{}); err != nil || n == 0 {
		t.Errorf("panels without a page stay: %d, %v", n, err)
	}
}

func TestNothingChanges(t *testing.T) {
	s := newSite(t, small())
	s.draw()
	before := snapshot(t, s.root)
	s.now = s.now.Add(26 * time.Hour)
	s.draw()
	for name, b := range snapshot(t, s.root) {
		if before[name] != b {
			t.Errorf("%s has changed on a quiet day", name)
		}
	}
	s.now = day("2027-01-20") // the stamp of a new month keeps the schedule alive
	if page := s.draw(); page == before["README.md"]+before["README.id.md"] {
		t.Error("nothing tells the new month")
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	m := map[string]string{}
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(file)
		name, _ := filepath.Rel(root, file)
		m[filepath.ToSlash(name)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// The account goes on, and the page goes with it.
func TestFuture(t *testing.T) {
	g := small()
	s := newSite(t, g)
	s.draw()

	game := g.add("super-ultra-mega-long-game-name-that-never-ends-and-still-goes-on", "2027-03-01", "TypeScript", `A game 🎮 with "quotes", <tags> & a | bar, for people who like very long descriptions that go on and on until nobody knows how they began, which happens more often than one would like`, "package.json", "vite.config.ts", "index.html", "docs/screenshots/home.png", "docs/screenshots/about.png")
	game.Topics, game.Homepage = []string{"retro"}, "https://game.example"
	g.add("nihongo", "2027-03-02", "Python", "日本語を学ぶための小さな道具です", "main.py")
	desk := g.add("notes", "2027-03-03", "C#", "A desktop app for notes", "notes.sln", "src/notes.cs")
	desk.release, desk.when, desk.license = "v1.0.0-the-first-real-release-candidate-of-many", day("2027-03-09"), "MIT"
	g.add("secret-plan", "2027-03-04", "Go", "Not for this page", "main.go").Topics = []string{"no-profile"}
	g.find("shop").Description = "The shop, now for everybody"
	g.find("chat_app").release, g.find("chat_app").when, g.find("chat_app").Pushed = "v2.0.0", day("2027-03-05"), day("2027-03-05")
	g.find("class-room").Name = "open-classroom"
	g.renamed["class-room"] = "open-classroom"
	g.remove("myTodoApp")
	s.now = day("2027-03-10")

	page := s.draw()
	holds(t, page,
		"**12 public repositories** · 7 projects, 1 course lab, 1 fork, 2 more and this page", // four came, one went
		`A game 🎮 with &#34;quotes&#34;, &lt;tags&gt; &amp; a | bar`, "shot-super-ultra-mega-long-game-name-that-never-ends-and-still-goes-on-tile.svg", `<a href="https://game.example">`,
		"Nihongo: Built with Python. The mission files are in its repository.", "Nihongo: Dibuat dengan Python.",
		"Get Notes v1.0.0", // the newest release of all
		"Shop: The shop, now for everybody",
		"Open Classroom: Ask without fear.",
		"[v2.0.0](https://github.com/someone/chat_app/releases/tag/v2.0.0)",
		"| 9&nbsp;Mar&nbsp;2027 |", "| 5&nbsp;Mar&nbsp;2027 |",
		"New repositories by year: 2022: 1, 2025: 4, 2026: 3, 2027: 4",
	)
	lacks(t, page, "Todo", "Not for this page", "A cash register.", "secret-plan")
}

// A small account, a huge one, and one without a name.
func TestSizes(t *testing.T) {
	g := &github{name: "", renamed: map[string]string{}}
	g.add("first", "2026-12-16", "", "", "readme.txt")
	s := newSite(t, g)
	holds(t, s.draw(), "I am **someone**", "**1 public repository** · 1 project ·")
	g.name = "Mohammad Firman Syah"
	holds(t, s.draw(), "I am **Mohammad Firman Syah**")

	g = small()
	g.name = "Maximiliana Wolfeschlegelsteinhausenbergerdorff"
	for i := range 90 {
		p := g.add(fmt.Sprintf("app-number-%d", i), fmt.Sprintf("%d-%02d-11", 2027+i%7, i%12+1), []string{"Go", "Dart", "Kotlin", "PHP", "Rust", "Zig", "C#", "Swift", "Ruby"}[i%9], "One of many", "main.go")
		p.Topics = []string{[]string{"windows", "website", "android", "learning"}[i%4]}
		p.Stars = i * 40
		p.license, p.release, p.when = "MIT", fmt.Sprintf("v%d", i), p.Created
	}
	s = newSite(t, g)
	s.now = day("2033-12-30")
	page := s.draw()
	holds(t, page, "**99 public repositories** · 95 projects", "Level ")
	if n := strings.Count(page, `<img src="art/en/app-`); n > 4*maxTiles {
		t.Errorf("%d projects are shown at once", n)
	}
}

// When GitHub has a bad moment, the page stays as it was.
func TestTrouble(t *testing.T) {
	g := small()
	s := newSite(t, g)
	s.draw()
	before := snapshot(t, s.root)
	g.add("new-thing", "2027-01-01", "Go", "New", "main.go")
	for _, part := range []string{"/users/someone", "/repos/someone/shop/git", "/repos/someone/new-thing/releases", "/contents/"} {
		g.broken = part
		if err := run(s.root, s.hub, s.now); err == nil {
			t.Errorf("no word about the trouble with %s", part)
		}
		for name, b := range snapshot(t, s.root) {
			if before[name] != b {
				t.Errorf("%s has changed in spite of the trouble with %s", name, part)
			}
		}
	}
	g.broken = ""
	g.repos = nil
	if err := run(s.root, s.hub, s.now); err == nil {
		t.Error("an account without projects is not believable, but it was drawn")
	}
}

func TestDetect(t *testing.T) {
	list := func(names ...string) (f []file) {
		for _, n := range names {
			f = append(f, file{Path: n})
		}
		return f
	}
	for _, c := range []struct {
		r            repo
		class, stack string
	}{
		{repo{Language: "C++", files: list("pubspec.yaml", "android", "ios", "web", "windows")}, "mobile", "Flutter"},
		{repo{Language: "Dart", files: list("pubspec.yaml", "web")}, "web", "Flutter"},
		{repo{Language: "Dart", files: list("pubspec.yaml", "linux")}, "desktop", "Flutter"},
		{repo{Language: "JavaScript", files: list("app.json", "App.js")}, "mobile", "React Native"},
		{repo{Language: "PHP", files: list("app.json", "artisan", "vite.config.js")}, "web", "Laravel"},
		{repo{Language: "CSS", files: list("application/config/autoload.php", "index.php")}, "web", "CodeIgniter"},
		{repo{Language: "Kotlin", files: list("settings.gradle", "app/src/main/AndroidManifest.xml")}, "mobile", "Kotlin · Android"},
		{repo{Language: "Go", files: list("main.go", "wails.json")}, "desktop", "Go · Wails"},
		{repo{Language: "TypeScript", files: list("next.config.ts")}, "web", "Next.js"},
		{repo{Language: "Go", Topics: []string{"windows-app"}, files: list("main.go")}, "desktop", "Go"},
		{repo{Language: "Python", Description: "Solusi dengan mode GUI", files: list("main.py")}, "desktop", "Python"},
		{repo{Language: "PHP", Description: "Website transaksi tiket", files: list("x.php")}, "web", "PHP"},
		{repo{Language: "Shell", files: list("run.sh")}, "other", "Shell"},
		{repo{files: list("notes.txt")}, "other", ""},
	} {
		if class, stack := detect(c.r); class != c.class || stack != c.stack {
			t.Errorf("%v %v: %s, %s; want %s, %s", c.r.files, c.r.Topics, class, stack, c.class, c.stack)
		}
	}
}

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{
		"my_todo-app": "My Todo App", "whatACatch": "What A Catch", "universal-pos": "Universal POS", "myGitHubApp": "My GitHub App",
		"USBDashboard": "USB Dashboard", "FireBase-DB": "Firebase DB", "x": "X", "api.server": "API Server", "日本語": "日本語",
	} {
		if got := title(in); got != want {
			t.Errorf("title(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLevels(t *testing.T) {
	if levelStart(1) != 0 || levelStart(2) != 250 || levelStart(6) != 3750 || levelStart(7) != 5250 {
		t.Error("the levels have moved")
	}
	for level, want := range map[int]string{1: "EXPERT DEVELOPER", 5: "EXPERT DEVELOPER", 9: "MASTER DEVELOPER", 20: "LEGEND DEVELOPER"} {
		a := &account{Level: level, Rank: rank(level)}
		if got := a.role("en"); got != want {
			t.Errorf("level %d is %s, want %s", level, got, want)
		}
	}
	m := medal{goals: [4]int{1, 10, 25, 60}}
	for have, want := range map[int]int{0: 0, 1: 1, 9: 1, 10: 2, 25: 3, 59: 3, 60: 4, 500: 4} {
		if m.have = have; m.tier() != want {
			t.Errorf("%d gives tier %d, want %d", have, m.tier(), want)
		}
	}
}

func TestLettering(t *testing.T) {
	if got := medium.clean("Héllo 🎮 “wörld” — 日本 ok…"); got != `Héllo “wörld” — ok…` {
		t.Errorf("clean: %q", got)
	}
	if s, size := bold.fit("a name that is much too long for this place", 40, 20, 0, 200); size != 20 || !strings.HasSuffix(s, "...") || bold.width(s, size, 0) > 200 {
		t.Errorf("fit: %q at %v is %v wide", s, size, bold.width(s, size, 0))
	}
	lines, all := medium.wrap("one two three four five six seven eight nine ten", 30, 150, 3)
	if all || len(lines) != 3 || !strings.HasSuffix(lines[2], "...") {
		t.Errorf("wrap: %q %v", lines, all)
	}
	for _, l := range lines {
		if medium.width(l, 30, 0) > 150 {
			t.Errorf("wrap: %q is too wide", l)
		}
	}
	if number(1234567, "en") != "1,234,567" || number(1234567, "id") != "1.234.567" || number(12, "en") != "12" {
		t.Error("number")
	}
	if safe("a_b|c*[d]<e>") != "a&#95;b&#124;c&#42;&#91;d&#93;&#60;e&#62;" {
		t.Error("safe:", safe("a_b|c*[d]<e>"))
	}
	if variable("Ada Lovelace") != "ada" || variable("日本") != "dev" {
		t.Error("variable")
	}
}
