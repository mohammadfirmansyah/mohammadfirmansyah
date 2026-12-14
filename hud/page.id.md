### Semua sistem menyala.

Saya **{{.Name}}**, developer ahli. Saya menerbitkan aplikasi **desktop**, memimpin **aplikasi web** dari tujuan pertama sampai terbit, dan menempa **aplikasi mobile** untuk setiap layar. Saya mengantar tujuan. **Claude AI**, asisten digital saya yang esensial dan magis, mengantarnya menjadi hasil: uji coba, build, rilis, dan pemeliharaan.

Semua di sini dibangun untuk abadi. Belajar. Game. Futuristik. Jadul. Satu text editor, satu mode: maksimum. Iramanya Crysis Maximum Edition. Misi yang tuntas membuka pencapaian, dan setiap pencapaian membawa pelajaran.

{{.Status}}

{{.Editor}}

{{.Band "medals" "ACHIEVEMENTS"}}

**{{.Unlocked}} terbuka.** Setiap medali diraih dengan karya publik, diverifikasi setiap hari, dan membawa satu pelajaran.

{{.Medals}}

{{with .Cards}}### Pilih mode Anda

{{.}}
{{end}}
{{.Mission}}
{{if .Has "desktop"}}
{{.Band "desktop" "DESKTOP"}}

Kekuatan yang tinggal di mesin Anda sendiri, terbit bersama kode sumber dan panduan lapangan.

{{.Tiles "desktop"}}
{{end}}{{if .Has "web"}}
{{.Band "web" "WEB"}}

Saya memimpin aplikasi web dari tujuan pertama sampai hari penerbitannya. Claude AI mengantar setiap tujuan menjadi hasil.

{{.Tiles "web"}}
{{end}}{{if .Has "mobile"}}
{{.Band "mobile" "MOBILE"}}

{{.Tools "mobile"}}. Di lapangan sejak {{.Since "mobile"}}. Kini setiap tujuan yang saya antar menjadi hasil melalui Claude AI.

{{.Tiles "mobile"}}
{{end}}{{if .Has "other"}}
{{.Band "other" "LAB"}}

Alat, skrip, dan eksperimen. Tidak tergolong dalam mode lain.

{{.Tiles "other"}}
{{end}}
{{.Band "learning" "LEARNING"}}

Yang dimainkan tidak akan terlupakan. Pelajarannya hidup di dalam misi. Kekuatan ini mengalir di karya saya:

{{with .Theme "learning"}}- **Belajar.** Aplikasinya mengajar sambil bekerja: {{.}}.
{{end}}{{with .Theme "game"}}- **Game.** Level, medali, misi: {{.}}.
{{end}}{{with .Theme "futuristic"}}- **Futuristik.** Layar menjadi visor: {{.}}.
{{end}}{{with .Theme "retro"}}- **Jadul.** Mesin klasik, tetap bertugas: {{.}}.
{{end}}
{{.Shots "learning" "game"}}

#### Misi latihan

Lima pertanyaan. Masing-masing 25 XP. Jawab dulu. Lalu buka berkasnya.

<details>
<summary><b>1.</b> Modem Anda melaporkan SINR 25 dB. Kuat atau lemah?</summary>

Kuat. SINR mengukur seberapa tinggi sinyal berdiri di atas derau dan gangguan. Mulai 20 dB, koneksi bisa melaju penuh. **+25 XP**

</details>

<details>
<summary><b>2.</b> Ctrl+Z, tiga kali. Text editor membatalkan tiga perubahan, mulai dari yang terbaru. Dari mana ia tahu urutannya?</summary>

Setiap perubahan diletakkan di atas tumpukan. Undo mengambil yang paling atas lebih dulu. **+25 XP**

</details>

<details>
<summary><b>3.</b> Satu tekanan. Dua huruf. Apa yang terjadi di dalam keyboard?</summary>

Kontak logamnya memantul beberapa milidetik, dan komputer menghitung setiap sentuhan. Filter debounce menolak tekanan yang menyusul terlalu cepat. **+25 XP**

</details>

<details>
<summary><b>4.</b> Obrolan menampilkan "sedang mengetik..." tepat saat itu juga. Teknologi apa yang memungkinkannya?</summary>

WebSocket: satu jalur, terbuka ke dua arah. Server berbicara lebih dulu, tanpa ditanya. **+25 XP**

</details>

<details>
<summary><b>5.</b> Satu proyek Flutter. Berapa platform yang bisa dijangkaunya?</summary>

Enam: Android, iOS, web, Windows, macOS, dan Linux. **+25 XP**

</details>

**Medali Anda.** 25 sampai 50 XP: perunggu. 75 sampai 100 XP: perak. 125 XP: maksimum.

{{.Band "magic" "MAGIC"}}

**Saya mengantar tujuan. Claude AI mengantarnya menjadi hasil.** Ia asisten digital saya, esensial dan magis. Ia mengubah tujuan menjadi kode, menjalankan uji coba, menyelesaikan build, menyiapkan rilis, dan menjaga pemeliharaan.

{{.Panels "duo" "steps"}}

{{.Band "progress" "PROGRESS"}}

Setiap angka dihitung dari repositori publik. Halaman ini memindainya setiap hari dan menggambar ulang dirinya saat akun bergerak maju.

{{.Panels "player" "campaign"}}

{{.Panels "notes" "loadout"}}

#### Log misi

{{.Log}}

<details>
<summary><b>Semua repositori publik ({{.Total}})</b></summary>

{{.List}}

</details>

<details>
<summary><b>Cara XP dan pencapaian dihitung</b></summary>

{{.Worth "project"}} XP untuk setiap proyek publik, {{.Worth "release"}} lagi setelah dirilis, {{.Worth "lab"}} untuk setiap lab kursus, dan {{.Worth "star"}} untuk setiap bintang. Karya privat tidak dihitung.

{{.Goals}}

Mesin yang menggambar halaman ini ada di folder [hud](hud).

</details>

### Gratis untuk semua

Proyek-proyek ini diberikan dengan sukarela: gratis, publik, dan open source. Pakai. Pelajari. Kembangkan. Lisensi tiap proyek ada di daftar di atas. Bila sebuah proyek berguna bagi Anda, tandai dengan bintang, dan orang lain akan menemukannya.

{{.Share}}

<sub>Penghormatan independen untuk irama Crysis Maximum Edition. Semua gambar di halaman ini orisinal dan digambar oleh [mesin di repositori ini](hud), kecuali tangkapan layar aplikasi saya sendiri. Tidak terkait dengan Crytek, Electronic Arts, maupun Anthropic. Huruf: Chakra Petch dan Share Tech Mono, SIL Open Font License. Pemindaian terakhir: {{.Month}}.</sub>
