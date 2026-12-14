# hud

This folder draws the [profile page](../README.md) and its [Indonesian edition](../README.id.md). Once a day a small Go program reads the public GitHub account, counts what it finds, and redraws the page and its panels when something has changed. Neither page has to be edited by hand.

[Ringkasan dalam Bahasa Indonesia](#ringkasan-dalam-bahasa-indonesia)

## What the page follows

| On GitHub | On the page |
| --- | --- |
| A new public repository | A tile at the front of its section, marked NEW for 120 days |
| A release | The "Latest mission" panel, the version on the tile, the mission log |
| Another description, name, topic or set of files | The text, title, section or tool on the tile |
| A picture in a folder such as `docs/screenshots` | A framed screenshot next to the tile |
| A homepage that is not on GitHub | A "Live now" link under the section |
| A repository that is deleted or made private | It leaves the page |
| A new year, tool, course lab, licence or star | Campaign, loadout, achievements, XP and level |

Only public information is used. Private repositories are never read or counted.

The total on the page is the number that GitHub shows on the Repositories tab. It is made of own projects, course labs, other forks and the repository of this page. An empty repository, or one with the topic `no-profile`, is counted but not named. The tests check that the parts always add up.

## Topics

Topics on a repository decide where it goes:

| Topic | Meaning |
| --- | --- |
| `desktop-app`, `windows`, `linux-app` | Desktop |
| `web-app`, `website` | Web |
| `mobile-app`, `android`, `ios` | Mobile |
| `learning`, `game`, `futuristic`, `retro` | A theme on the tile and in the list of themes |
| `no-profile` | Keep this repository off the page |

Without a topic the files decide (`pubspec.yaml` means Flutter, `artisan` means Laravel, and so on), and after them the description.

## profile.json

Everything works without an entry here. An entry makes a project look better:

| Field | Use |
| --- | --- |
| `title`, `class`, `stack`, `themes` | Replace what was found automatically |
| `order` | Place in the section. Without it, a project from before `edition` is only in the full list |
| `text` | A description in English and Indonesian |
| `about` | The GitHub description that `text` was written for. When the description on GitHub changes, the new one is shown |
| `pictures` | `tile`, `banner` (for the latest mission), `learning` and `game`: paths in that repository; `{lang}` becomes `en` or `id` |

Work that is newer than `edition` comes first in its section. `courses` lists the accounts whose forks count as course labs, and `years` holds the titles of the campaign. The words of the page itself are in [page.en.md](page.en.md) and [page.id.md](page.id.md).

## Run it

```sh
cd hud
go test ./...
go run .
```

`GITHUB_TOKEN` is optional; it raises the hourly limit of the API.

## Made to last

- No badge service, no widget server, no font download: every picture is an SVG in this repository.
- Everything is made in memory first and written last. If GitHub has a bad moment, the page stays as it was.
- Every panel checks its own layout. Two things that touch are reported as a warning on the run, and the tests try it with long names, other alphabets, ninety projects and empty accounts.
- The [workflow](../.github/workflows/redraw.yml) uses only git, Go and curl.
- Movement stops for visitors who have asked their system for less of it.

## Lettering

Chakra Petch and Share Tech Mono, both under the SIL Open Font License 1.1. The licences are in [fonts](fonts).

## Ringkasan dalam Bahasa Indonesia

Folder ini menggambar halaman profil dan edisi Indonesianya. Setiap hari sebuah program Go membaca akun GitHub publik, menghitung isinya, lalu menggambar ulang halaman bila ada yang berubah. README tidak perlu disunting tangan.

- **Proyek baru** muncul sendiri di bagian yang sesuai. Rilis, deskripsi, nama, topik, tangkapan layar, lisensi, dan bintang juga terbaca otomatis.
- **Jumlah repositori** di halaman sama dengan angka di tab Repositories GitHub: proyek sendiri, lab kursus, fork lain, dan repositori halaman ini. Repositori privat tidak dibaca dan tidak dihitung.
- **Topik repositori** menentukan tempatnya: `desktop-app`, `web-app`, `mobile-app`, serta tema `learning`, `game`, `futuristic`, `retro`. Topik `no-profile` menyembunyikan repositori dari halaman.
- **`profile.json`** untuk mempercantik: judul, urutan, teks dua bahasa, dan gambar.
- **Kalimat halaman** ada di `page.en.md` dan `page.id.md`.
- Jangan menyunting `README.md` dan `README.id.md` di halaman depan, karena pembaruan berikutnya akan menimpanya.
