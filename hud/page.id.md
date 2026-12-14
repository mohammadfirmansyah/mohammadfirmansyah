### Semua sistem menyala.

Saya **{{.Name}}**, developer ahli. Saya menerbitkan aplikasi **desktop**, mengelola **aplikasi web** dari ide pertama sampai terbit, dan membangun **aplikasi mobile**. Di sisi saya ada **Claude AI**, asisten digital saya yang esensial dan terasa magis.

Aplikasi saya dibuat agar abadi. Ia mengajar, terasa seperti game, dan tampil seolah masa depan bertemu zaman jadul. Halaman ini memakai aturan yang sama: sebuah text editor yang hanya mengenal mode maksimum, berirama Crysis Maximum Edition. Karya yang tuntas membuka pencapaian, dan setiap pencapaian membawa satu pelajaran.

{{.Status}}

{{.Editor}}

{{.Band "medals" "ACHIEVEMENTS"}}

**{{.Unlocked}} terbuka.** Setiap medali diraih dengan karya publik, dihitung ulang setiap hari, dan membawa pelajaran yang saya dapat darinya.

{{.Medals}}

### Pilih mode Anda

{{.Cards}}

{{.Mission}}
{{if .Has "desktop"}}
{{.Band "desktop" "DESKTOP"}}

Saya menerbitkan aplikasi yang tinggal di komputer Anda sendiri, lengkap dengan kode sumber dan panduannya.

{{.Tiles "desktop"}}
{{end}}{{if .Has "web"}}
{{.Band "web" "WEB"}}

Saya mengelola aplikasi web dari ide pertama sampai hari terbitnya. Claude AI membantu, dan saya yang memutuskan apa yang terbit.

{{.Tiles "web"}}
{{end}}{{if .Has "mobile"}}
{{.Band "mobile" "MOBILE"}}

{{.Tools "mobile"}}. Saya membangun aplikasi mobile sejak {{.Since "mobile"}}, dan kini saya dan Claude AI menulis kodenya berdampingan.

{{.Tiles "mobile"}}
{{end}}{{if .Has "other"}}
{{.Band "other" "LAB"}}

Alat, skrip, dan percobaan yang tidak masuk mode lain.

{{.Tiles "other"}}
{{end}}
{{.Band "learning" "LEARNING"}}

Orang mengingat apa yang mereka mainkan, jadi pelajarannya saya sembunyikan di dalam aplikasi. Tema-tema ini mengalir di karya saya:

{{with .Theme "learning"}}- **Belajar.** Aplikasinya mengajar sambil dipakai: {{.}}.
{{end}}{{with .Theme "game"}}- **Game.** Level, medali, dan rasa ingin mencoba sekali lagi: {{.}}.
{{end}}{{with .Theme "futuristic"}}- **Futuristik.** Layar yang terasa seperti visor: {{.}}.
{{end}}{{with .Theme "retro"}}- **Jadul.** Perkakas klasik yang masih setia bekerja: {{.}}.
{{end}}
{{.Shots "learning" "game"}}

#### Misi latihan

Giliran Anda meraih medali. Lima pertanyaan, masing-masing 25 XP: jawab dulu, baru buka kartunya.

<details>
<summary><b>1.</b> Modem Anda melaporkan SINR 25 dB. Bagus atau buruk?</summary>

Sangat bagus. SINR menunjukkan seberapa jauh sinyal berdiri di atas derau dan gangguan. Mulai 20 dB, koneksi bisa melaju penuh. **+25 XP**

</details>

<details>
<summary><b>2.</b> Anda menekan Ctrl+Z tiga kali, dan text editor membatalkan tiga perubahan, mulai dari yang terbaru. Dari mana ia tahu urutannya?</summary>

Setiap perubahan diletakkan di atas tumpukan. Undo mengambil yang paling atas lebih dulu. **+25 XP**

</details>

<details>
<summary><b>3.</b> Anda menekan tombol sekali, tetapi muncul dua huruf. Kenapa?</summary>

Kontak logamnya memantul beberapa milidetik, dan komputer menghitung setiap sentuhan. Filter debounce mengabaikan tekanan yang datang terlalu cepat setelah tekanan sebelumnya. **+25 XP**

</details>

<details>
<summary><b>4.</b> Bagaimana obrolan bisa menampilkan "sedang mengetik..." tepat saat itu juga?</summary>

Dengan WebSocket: jalur yang tetap terbuka ke dua arah. Server bisa bicara lebih dulu tanpa ditanya. **+25 XP**

</details>

<details>
<summary><b>5.</b> Satu proyek Flutter. Untuk berapa platform ia bisa dibuat?</summary>

Enam: Android, iOS, web, Windows, macOS, dan Linux. **+25 XP**

</details>

**Medali Anda:** 25 sampai 50 XP adalah perunggu, 75 sampai 100 XP perak, dan 125 XP maksimum.

{{.Band "magic" "MAGIC"}}

**Claude AI adalah asisten digital saya**, esensial dalam cara saya bekerja, dan tetap terasa seperti sihir. Saya menentukan tujuan, membuat aturan, dan memutuskan apa yang terbit. Claude AI menulis kode bersama saya, mengujinya, dan menunjukkan apa yang terlewat.

{{.Panels "duo" "steps"}}

{{.Band "progress" "PROGRESS"}}

Semua angka di sini dihitung dari repositori publik saya. Halaman ini memeriksanya setiap hari dan menggambar ulang dirinya bila ada yang berubah.

{{.Panels "player" "campaign"}}

{{.Panels "notes" "loadout"}}

#### Log misi

{{.Log}}

<details>
<summary><b>Semua proyek ({{.Total}})</b></summary>

{{.List}}

</details>

<details>
<summary><b>Cara XP dan pencapaian dihitung</b></summary>

{{.Worth "project"}} XP untuk setiap proyek publik, {{.Worth "release"}} lagi setelah dirilis, {{.Worth "lab"}} untuk setiap lab kursus, dan {{.Worth "star"}} untuk setiap bintang. Karya privat tidak dihitung.

{{.Goals}}

Kode yang menggambar halaman ini ada di folder [hud](hud).

</details>

### Gratis untuk semua

Proyek-proyek ini saya bagikan dengan sukarela dan gratis, terbuka untuk umum sebagai open source. Pakai, pelajari, dan kembangkan. Lisensi tiap proyek ada di daftar di atas. Kalau ada yang membantu Anda, beri bintang supaya orang lain ikut menemukannya.

{{.Share}}

<sub>Penghormatan seorang penggemar untuk irama Crysis Maximum Edition. Semua gambar di halaman ini orisinal dan digambar oleh [kode di repositori ini](hud), kecuali tangkapan layar aplikasi saya sendiri. Tidak terkait dengan Crytek, Electronic Arts, maupun Anthropic. Huruf: Chakra Petch dan Share Tech Mono, SIL Open Font License. Pemindaian terakhir: {{.Month}}.</sub>
