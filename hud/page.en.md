### Systems online.

I am **{{.Name}}**, expert developer. I publish apps for the **desktop**, lead **web apps** from the first goal to publication, and forge **mobile apps** for every screen. I deliver the goal. **Claude AI**, my digital assistant, essential and magical, carries it to the result: test, build, release and maintenance.

Everything here is built to last. Learning. Game. Futuristic. Retro. One text editor, one mode: maximum. The rhythm is Crysis Maximum Edition. Completed missions unlock achievements, and every achievement carries a lesson.

{{.Status}}

{{.Editor}}

{{.Band "medals" "ACHIEVEMENTS"}}

**{{.Unlocked}} unlocked.** Every medal is earned with public work, verified every day, and carries one lesson.

{{.Medals}}

### Select your mode

{{.Cards}}

{{.Mission}}
{{if .Has "desktop"}}
{{.Band "desktop" "DESKTOP"}}

Power that stays on your own machine, published with source code and a field manual.

{{.Tiles "desktop"}}
{{end}}{{if .Has "web"}}
{{.Band "web" "WEB"}}

I lead web apps from the first goal to the day of publication. Claude AI carries every goal to its result.

{{.Tiles "web"}}
{{end}}{{if .Has "mobile"}}
{{.Band "mobile" "MOBILE"}}

{{.Tools "mobile"}}. In the field since {{.Since "mobile"}}. Today every goal I deliver becomes a result through Claude AI.

{{.Tiles "mobile"}}
{{end}}{{if .Has "other"}}
{{.Band "other" "LAB"}}

Tools, scripts and experiments. Classified under no other mode.

{{.Tiles "other"}}
{{end}}
{{.Band "learning" "LEARNING"}}

What is played is never forgotten. The lesson lives inside the mission. These forces run through my work:

{{with .Theme "learning"}}- **Learning.** The app teaches while it works: {{.}}.
{{end}}{{with .Theme "game"}}- **Game.** Levels, medals, missions: {{.}}.
{{end}}{{with .Theme "futuristic"}}- **Futuristic.** The screen becomes a visor: {{.}}.
{{end}}{{with .Theme "retro"}}- **Retro.** Classic machines, still in service: {{.}}.
{{end}}
{{.Shots "learning" "game"}}

#### Training mission

Five questions. 25 XP each. Answer first. Then open the file.

<details>
<summary><b>1.</b> Your modem reports a SINR of 25 dB. Strong or weak?</summary>

Strong. SINR measures how far the signal stands above noise and interference. From 20 dB up, the link can run at full speed. **+25 XP**

</details>

<details>
<summary><b>2.</b> Ctrl+Z, three times. The text editor takes back three changes, newest first. How does it know the order?</summary>

Every change is placed on a stack, one on top of the other. Undo removes the top one first. **+25 XP**

</details>

<details>
<summary><b>3.</b> One press. Two letters. What happened inside the keyboard?</summary>

The metal contact bounced for several milliseconds, and the computer counted every touch. A debounce filter rejects any press that follows too soon. **+25 XP**

</details>

<details>
<summary><b>4.</b> A chat shows "typing..." at the very moment it happens. Which technology makes that possible?</summary>

A WebSocket: one line, open in both directions. The server speaks first, without being asked. **+25 XP**

</details>

<details>
<summary><b>5.</b> One Flutter project. How many platforms can it reach?</summary>

Six: Android, iOS, web, Windows, macOS and Linux. **+25 XP**

</details>

**Your medal.** 25 to 50 XP: bronze. 75 to 100 XP: silver. 125 XP: maximum.

{{.Band "magic" "MAGIC"}}

**I deliver the goal. Claude AI carries it to the result.** It is my digital assistant, essential and magical. It turns the goal into code, runs the tests, completes the build, prepares the release and stands guard over maintenance.

{{.Panels "duo" "steps"}}

{{.Band "progress" "PROGRESS"}}

Every number is counted from public repositories. The page scans them every day and redraws itself when the account moves forward.

{{.Panels "player" "campaign"}}

{{.Panels "notes" "loadout"}}

#### Mission log

{{.Log}}

<details>
<summary><b>All {{.Total}} projects</b></summary>

{{.List}}

</details>

<details>
<summary><b>How XP and achievements are counted</b></summary>

{{.Worth "project"}} XP for a public project, {{.Worth "release"}} more once it has a release, {{.Worth "lab"}} for a course lab and {{.Worth "star"}} for a star. Private work is not counted.

{{.Goals}}

The engine that draws this page is in the [hud](hud) folder.

</details>

### Free for everyone

These projects are given voluntarily: free of charge, public and open source. Use them. Learn from them. Build on them. The licence of each one is in the list above. When a project serves you, mark it with a star, and others will find it.

{{.Share}}

### Bahasa Indonesia

<details>
<summary><b>Buka halaman ini dalam Bahasa Indonesia</b></summary>

{{.Indonesian}}

</details>

<sub>An independent tribute to the rhythm of Crysis Maximum Edition. Every picture on this page is original and drawn by [the engine in this repository](hud), apart from the screenshots of my own apps. Not connected with Crytek, Electronic Arts or Anthropic. Lettering: Chakra Petch and Share Tech Mono, SIL Open Font License. Last scan: {{.Month}}.</sub>
