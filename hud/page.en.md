### Systems online.

I'm **{{.Name}}**, an expert developer. I publish apps for the **desktop**, manage **web apps** from the first idea to publication, and build **mobile apps**. At my side is **Claude AI**, my digital assistant: essential, and a little bit magical.

My apps are made to last. They teach, they play like a game, and they feel like the future met the eighties. This page follows the same rules: a text editor that only knows maximum mode, to the beat of Crysis Maximum Edition. Finished work unlocks achievements, and every achievement brings a lesson.

{{.Status}}

{{.Editor}}

{{.Band "medals" "ACHIEVEMENTS"}}

**{{.Unlocked}} unlocked.** Each medal is earned with public work, counted again every day, and carries the lesson it taught me.

{{.Medals}}

### Select your mode

{{.Cards}}

{{.Mission}}
{{if .Has "desktop"}}
{{.Band "desktop" "DESKTOP"}}

I publish apps that live on your own computer, together with their source code and a guide.

{{.Tiles "desktop"}}
{{end}}{{if .Has "web"}}
{{.Band "web" "WEB"}}

I manage web apps from the first idea to the day they go live. Claude AI assists, and I decide what ships.

{{.Tiles "web"}}
{{end}}{{if .Has "mobile"}}
{{.Band "mobile" "MOBILE"}}

{{.Tools "mobile"}}. I have been building mobile apps since {{.Since "mobile"}}, and today Claude AI and I write the code side by side.

{{.Tiles "mobile"}}
{{end}}{{if .Has "other"}}
{{.Band "other" "LAB"}}

Tools, scripts and experiments that fit no other mode.

{{.Tiles "other"}}
{{end}}
{{.Band "learning" "LEARNING"}}

People remember what they play, so I hide the lesson inside the app. These themes run through my work:

{{with .Theme "learning"}}- **Learning.** The app teaches while you use it: {{.}}.
{{end}}{{with .Theme "game"}}- **Game.** Levels, medals and one more try: {{.}}.
{{end}}{{with .Theme "futuristic"}}- **Futuristic.** A screen that feels like a visor: {{.}}.
{{end}}{{with .Theme "retro"}}- **Retro.** Classic tools that still do their job: {{.}}.
{{end}}
{{.Shots "learning" "game"}}

#### Training mission

Your turn to earn a medal. Five questions, 25 XP each: answer first, then open the card.

<details>
<summary><b>1.</b> Your modem reports a SINR of 25 dB. Good or bad?</summary>

Very good. SINR says how far the signal rises above noise and interference. From 20 dB up, the connection can run at full speed. **+25 XP**

</details>

<details>
<summary><b>2.</b> You press Ctrl+Z three times, and your text editor takes back three changes, newest first. How does it know the order?</summary>

Every change goes onto a stack, one on top of the other. Undo takes the top one off first. **+25 XP**

</details>

<details>
<summary><b>3.</b> You press a key once and get two letters. Why?</summary>

The metal contact bounces for a few milliseconds, and the computer counts every touch. A debounce filter ignores a press that comes too soon after the last one. **+25 XP**

</details>

<details>
<summary><b>4.</b> How does a chat show "typing..." at the very moment it happens?</summary>

With a WebSocket: a line that stays open in both directions. The server can speak first, without being asked. **+25 XP**

</details>

<details>
<summary><b>5.</b> One Flutter project. For how many platforms can it be built?</summary>

Six: Android, iOS, web, Windows, macOS and Linux. **+25 XP**

</details>

**Your medal:** 25 to 50 XP is bronze, 75 to 100 XP is silver, and 125 XP is maximum.

{{.Band "magic" "MAGIC"}}

**Claude AI is my digital assistant**, essential to the way I work, and it still feels like magic. I set the goal, make the rules and decide what ships. Claude AI writes code with me, tests it, and points out what I missed.

{{.Panels "duo" "steps"}}

{{.Band "progress" "PROGRESS"}}

Everything here is counted from my public repositories. The page looks at them every day and redraws itself when something has changed.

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

The code that draws this page is in the [hud](hud) folder.

</details>

### Free for everyone

I share these projects voluntarily and free of charge, in public and as open source. Use them, learn from them, build on them. The licence of each one is in the list above. If a project helps you, leave it a star, so that others find it too.

{{.Share}}

### Bahasa Indonesia

<details>
<summary><b>Buka halaman ini dalam Bahasa Indonesia</b></summary>

{{.Indonesian}}

</details>

<sub>A fan's tribute to the beat of Crysis Maximum Edition. Every picture on this page is original and drawn by [code in this repository](hud), apart from the screenshots of my own apps. Not connected with Crytek, Electronic Arts or Anthropic. Lettering: Chakra Petch and Share Tech Mono, SIL Open Font License. Last scan: {{.Month}}.</sub>
