# Referensi Fountain

Fountain adalah teks biasa dengan beberapa aturan. Tempat sebuah baris dan huruf kapitalnya mengatakan apa baris itu: baris kosong sebelum baris berhuruf kapital menjadikan nama tokoh, baris yang dimulai dengan INT. menjadikan judul adegan. Accolade mewarnai tiap elemen saat Anda mengetik dan mencetaknya dalam tata letak skenario. Versi singkatnya adalah lembar contekan [Sintaks Fountain](cheat-fountain.md).

Setiap contoh di bawah adalah potongan berkas .fountain, persis seperti diketik.

Accolade membaca aturan ini seperti dalam spesifikasi Fountain. Lexington, yang mencetak skenario, sebelumnya membaca empat di antaranya lebih longgar (versi 1.19): judul adegan atau nama tokoh tepat di bawah baris aksi, baris apa pun yang berakhiran TO: sebagai transisi, baris spasi sebagai akhir ujaran. Skenario yang ditulis menurut bacaan itu mengatakannya saat dibuka, sekali: *Pertahankan Seperti Semula* menambahkan baris kosong dan tanda paksa yang membuatnya terbaca seperti sebelumnya (satu Urungkan menariknya kembali), *Baca dengan Cara Baru* membiarkannya seperti adanya, dan *Periksa Tiap Tempat* mencatat tiap tempat kedua bacaan berbeda, untuk diselesaikan satu per satu: masing-masing menjadi catatan impor pada barisnya (satu Urungkan mengeluarkan semuanya), yang ditelusuri tab **Revisi** dan didaftar panel **Catatan Impor** ("Bacaan lama, lebih longgar — Transisi → Dialog"), **Terima** membaca baris seperti sebelumnya dan **Pertahankan** seperti spesifikasi ([Bacaan yang diragukan](fixing-imports.md#readings-in-doubt-import-notes)).

## Halaman judul

Halaman judul adalah sekumpulan baris `Key: value` di paling atas berkas, sebelum apa pun. Baris kosong mengakhirinya. Nilai dapat berada pada baris-baris di bawah kuncinya, berindentasi.

```
Title: The Long Rain
Credit: Written by
Author: Anna Kovač
Source: Based on the story by Tom Reed
Draft date: 20 November 2026
Contact:
    anna@example.com
    +31 6 1234 5678
```

Sunting > Halaman Judul… (Ctrl+Shift+T) mengisinya untuk Anda.

## Judul adegan

Baris yang dimulai dengan INT., EXT., INT./EXT., I/E atau EST., dengan baris kosong sebelum dan sesudahnya, adalah judul adegan. Accolade menulisnya dalam huruf kapital saat Anda menekan Enter.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Skenario dalam bahasa lain punya kata-katanya sendiri: EN./EKST. dalam Esperanto, BIN./BUI. dalam bahasa Belanda, dan seterusnya. Hindi datang dalam tiga cara: Hindi (Latin) untuk Hindi yang ditulis dalam huruf Latin dengan INT./EXT. Fountain Inggris (`hi-Latn`), Hindi (Devanagari) untuk judul yang ditulis seperti skenario Hindi menuliskannya, `घर का आँगन/रात/बाहर`, dengan INT./EXT. tetap dibaca (`hi-Deva`), dan Hindi (keduanya) untuk salah satu atau keduanya (`hi`). Sunting > Bahasa Skenario… memilihnya, dan berkas bernama seperti `scene.eo.fountain` atau `scene.hi-Deva.fountain` menyebutkan bahasanya sendiri (bundel menyimpannya di dalam; lihat [Format Berkas](formats.md#a-script-in-another-language)).

### Judul adegan paksa

Titik di awal menjadikan baris apa pun judul. Dua titik tidak: `...` tetap aksi.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Nomor adegan

Angka di antara tanda `#` di akhir judul adalah nomor adegan. Fountain mengizinkan label apa pun, bukan hanya angka.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Produksi > Kunci Nomor Adegan menulis ini untuk setiap adegan. Lihat [Nomor adegan dan kunci](#scene-numbers-and-locks) di bawah.

## Aksi

Paragraf apa pun yang bukan hal lain adalah aksi. Pemisah baris dan baris kosong dijaga seperti diketik.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Tanda seru di awal memaksa aksi, untuk baris yang jika tidak akan terbaca sebagai nama tokoh atau judul:

```
!BANG. The door slams.
```

## Tokoh dan dialog

Baris berhuruf kapital dengan baris kosong sebelumnya dan teks tepat di bawahnya adalah nama tokoh. Baris-baris di bawahnya adalah dialog, sampai baris kosong berikutnya. Baris dua spasi menjaga ujaran tetap berjalan: baris kosong di dalamnya.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Skenario tanpa huruf kapital

Ibrani, Arab, Tionghoa dan Jepang tidak punya huruf kapital, jadi nama tokohnya dibaca menurut aturan bahasa skenario (konfigurasi Lexington, `[Languages]`): nama dalam daftar tokoh skenario (tab Karakter), nama dengan parentetikal tepat di bawahnya, dengan salah satu ekstensi bahasa itu (`张三（画外音）`), atau nama yang kembali sebagai nama lebih dari sekali; dalam bahasa Arab, cara Hekaya, nama setelah `@` pertamanya. Format > Tokoh pada baris yang tidak akan dibaca aturan sebagai nama tokoh menaruh nama itu dalam daftar tokoh (satu Urungkan menarik keduanya kembali); dalam berkas Hekaya (`.hekaya`) itu menulis `@`. Judul juga dapat mengikuti urutan kata bahasa itu sendiri (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), dan transisi kata-katanya (`- قطع -`, `淡出`).

### Nama tokoh paksa

`@` di awal menjadikan baris itu nama tokoh, bahkan dengan huruf kecil di dalamnya. Pakai untuk nama seperti McBride, dan untuk skenario tanpa huruf kapital (Ibrani, Arab, Tionghoa).

```
@McBRIDE
You're late.
```

### Ekstensi

Yang mengikuti nama dalam kurung adalah ekstensinya: V.O., O.S., CONT'D dan seterusnya.

```
ANNA (V.O.)
I left the next morning.
```

### Parentetikal

Baris dalam kurung di dalam ujaran adalah parentetikal.

```
TOM
(quietly)
Don't.
```

### Dialog ganda

`^` setelah nama tokoh kedua mencetak dua ujaran berdampingan.

```
ANNA
Now!

TOM ^
Now!
```

Ujaran dan terjemahannya berdampingan adalah dialog ganda dengan nama yang sama di kedua sisi:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

Pasangan itu dihitung sebagai satu ujaran (tab Karakter, Detail, Reading Naskah, yang menampilkan namanya sekali), dan nama tokoh yang ditandai `(TRANSLATION)` atau `(SUBTITLE)` sebagai bukan ujarannya sendiri. Dalam **Pengaturan Halaman** (PDF), **Ujaran dan terjemahannya: nama sekali** mencetak nama sekali di atas kedua kolom, dan **Parentetikal bersama dialog ganda** mencetak parentetikal yang dimiliki kedua sisi sekali di tengah, melintasi kedua kolom. Nama sekali adalah pilihan skenario sendiri: PDF yang mencetak terjemahannya di bawah satu nama (seperti beberapa skenario terjemahan) diimpor dengan itu menyala, dan Pengaturan Halaman mematikannya untuk skenario itu. .accolade menjaga pilihan itu dalam info.json-nya, berkas lain apa pun di komputer ini. Diubah dalam Pengaturan Halaman, itu juga bawaan untuk skenario tanpa pilihan sendiri, yang merupakan pengaturan Lexington `DualNames`; parentetikal bersama adalah `ParenMerge` Lexington, jadi perintah `lexington` mencetak dengan cara yang sama, dan impor PDF membaca parentetikal bersama kembali menurut pengaturan yang sama.

### Lirik

Baris yang dimulai dengan `~` adalah lirik.

```
~Row, row, row your boat
~Gently down the stream
```

## Transisi

Baris berhuruf kapital yang berakhiran `TO:`, dengan baris kosong di sekelilingnya, adalah transisi. Transisi lain apa pun membutuhkan `>` di awal; Accolade menambahkannya saat Anda menekan Enter setelah FADE OUT. dan sejenisnya.

```
CUT TO:

> FADE OUT.
```

## Teks tengah

Baris di antara `>` dan `<` berada di tengah.

```
> THE END <
```

## Penekanan

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I dan Ctrl+U menaruh tanda di sekeliling pilihan.

## Pemisah halaman

Baris tiga tanda `=` atau lebih memulai halaman baru.

```
===
```

## Catatan

Teks di antara kurung siku ganda adalah catatan. Tidak pernah dicetak. Dapat berada di dalam baris atau mengambil barisnya sendiri.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade memberi beberapa catatan makna sendiri: warna dan tautan sumber. Lihat [Markup Accolade sendiri](#accolades-own-markup).

## Boneyard

Teks di antara `/*` dan `*/` ditinggalkan dari skenario sama sekali: tidak dicetak dan tidak dihitung. Pakai untuk adegan yang Anda potong tetapi ingin disimpan.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Bagian

Baris yang dimulai dengan `#` adalah bagian: babak, sekuen, bab. Lebih banyak tanda `#` menjadikan tingkat lebih dalam. Tampil dalam kerangka dan kartu, tidak pernah dalam cetakan. [Struktur](structure.md) menunjukkan cara merencanakan dengannya.

```
# ACT ONE

## The flood
```

## Sinopsis

Baris yang dimulai dengan `=` adalah sinopsis. Yang pertama di bawah bagian atau judul adegan adalah milik judul itu; yang berdiri sendiri lebih jauh di bawah adalah beat atau momen terencana, barisnya sendiri dalam kerangka dan kartunya sendiri (lihat [Struktur](structure.md)). Tidak dicetak.

```
= Anna decides to leave.
```

## Markup Accolade sendiri

Semua di bawah adalah Fountain biasa: catatan dan boneyard. Aplikasi Fountain lain (Highland, Beat, Slugline, Fade In, atau editor Zed dengan ekstensi Fountain-nya) membuka berkas dan sekadar tidak mencetaknya. Accolade membaca lebih banyak darinya.

### Warna adegan dan bagian

Catatan warna pada baris judul atau bagian memberinya warna itu dalam kerangka, kartu dan, jika Anda memintanya, ekspor. Ditulis seperti Beat menuliskannya. Format > Warna Adegan atau Bagian… (Ctrl+Shift+L) memasukkannya.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

Warna bernama adalah red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange dan brown. Warna hex seperti `#ff8800` juga bekerja.

Catatan lain pada judul, seperti `[[London]]`, adalah tag: dialog Ekspor dapat mencetak hanya adegan dengan tag atau warna.

### Tautan sumber

Saat Anda mengadaptasi cerita, catatan yang dimulai dengan `from:` menautkan adegan ke bagian sumber asalnya. Accolade menulis bentuk Text Fragment peramban: kata-kata pertama bagian itu, lalu kata-kata terakhirnya setelah koma, sesedikit mungkin dari masing-masing yang menemukan bagian itu dan bukan yang lain.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Tautan dapat menyebut berkas di depan, `[[from: story.md#:~:text=…]]`, dan kata-kata tepat sebelum atau sesudah bagian itu, untuk membedakan dua bagian yang mirip. Bentuk lama, kata-kata pertama bagian itu dalam tanda kutip, masih dibaca:

```
[[from: "She opened the door to the garden and…"]]
```

Adaptasi > Perbarui Tautan Sumber menulis ulang tautan lama dalam bentuk baru. Lebih lanjut dalam [Mengadaptasi Cerita](adapting.md#links).

### Bingkai storyboard

Bingkai storyboard adalah catatan sendirian pada barisnya, di bawah baris yang ditunjukkannya, dalam notasi Storyboard Fountain (jadi program lain menyimpannya):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

Berkas gambar berada di samping skenario atau dalam bundelnya (dalam folder yang disebut catatan `[[dataPath: boards]]`, jika skenario punya satu); `duration` dalam detik; `continued` mengatakan bingkai berlanjut dari yang sebelumnya. Dalam editor bingkai adalah chip — gambar mini dan namanya; kursor masuk ke dalamnya untuk menunjukkan catatan, ketukan menunjukkan gambar besar, chip gambar yang hilang berwarna peringatan. **Format > Bingkai Storyboard…** (tab Tulis, tombol gambar) memilih gambar, menyalinnya ke `assets/` bundel (atau folder `Name.assets/` di samping skenario) dan menulis catatan di bawah baris kursor. **Pengaturan Halaman > Cetak bingkai storyboard** (PDF, mati pada awalnya) mencetaknya di bawah barisnya, setinggi dua inci, tidak pernah terpisah antarhalaman.

Board Storyboarder juga dibaca, tidak pernah ditulis: ia menomori tiap judul `#3-x2k9q#` dan menyimpan board adegan dalam `storyboards/Scene-3-…-x2k9q/` di samping skenario. Judul dengan board punya chip pada nomornya — board pertama dan berapa banyak; ketukan menunjukkan semuanya dengan bidikan, waktu dan teksnya.

### Nomor adegan dan kunci

Setelah Anda mengunci nomor adegan (Produksi > Kunci Nomor Adegan), setiap judul membawa nomornya, dan setelah skenario diterbitkan, adegan yang ditulis kemudian antara 10 dan 11 mendapat 10A (atau A11, seperti kata Preferensi > Produksi); sebelum terbitan pertama PDF menunjukkan hurufnya dan terbitan menulisnya. Nomor adalah label: Accolade hanya menghitung lanjut dari nomor seperti 10, 10A atau A11, dan membiarkan label lain apa pun (`#I-1-A#`, `#PROLOGUE#`) persis seperti adanya.

### Adegan OMITTED

Produksi > Hilangkan Adegan menjaga nomor adegan yang dipotong dalam skenario terkunci. Judul menjadi OMITTED, dan adegan masuk ke boneyard tepat di bawahnya, jadi Produksi > Pulihkan Adegan dapat membawanya kembali.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Setiap adegan yang dihilangkan menjaga judulnya sendiri dalam teks. Mencetak rangkaian adegan seperti itu sebagai satu baris ("12-14 OMITTED") adalah pengaturan, dipilih dalam Produksi > Nomori Ulang Adegan… dan disimpan dalam blok Produksi.

### Blok akhir

Di akhir skenario Accolade menyimpan sampai lima blok boneyard. Masing-masing dimulai dengan `/*` dan namanya pada baris pertama.

```
/* Production
scene numbers: locked, 10A
revision: Blue, 2026-11-20
*/

/* Adaptation
characters: ANNA = Anna, Annie
cut:
  #:~:text=It was late.
*/

/* Characters
ANNA: the lead, thirty-four
  age: 34
  look: a red coat, always
  arc: from fear to trust
  actor: Jane Doe
  photo: assets/anna.jpg
  She keeps the letters she never sends.
ben
*/

/* Source
# The Long Rain

She opened the door to the garden and stepped out into the rain.
*/

/* Notes
Ask Tom about the ending.
*/
```

- **Production** menyimpan kunci nomor adegan, revisi saat ini, kunci halaman dan pengaturan cetak OMITTED.
- **Adaptation** menyimpan bagian yang Anda potong dengan sengaja dan yang dipelajari Accolade saat Anda mengadaptasi: nama, tempat, tautan yang dilewati.
- **Characters** adalah daftar tokoh (Tampilan > Karakter): nama di awal baris, catatannya setelah titik dua, dan di bawahnya, berindentasi, kolom `age:`, `look:`, `arc:`, `actor:` dan `photo:` (foto pemeran: **Pilih Foto…** dalam halaman tokoh menjaga gambar bersama skenario, dan daftar Karakter menunjukkannya di samping nama) dan baris catatan lebih lanjut. Nama sendirian adalah tokoh yang belum ada yang ditulis. Nama menjaga huruf besar-kecil seperti ditulis, jadi daftar nama dalam huruf kecil juga bekerja; nama tokoh cocok dengan entri-nya dalam huruf besar-kecil apa pun.
- **Fix-Up** menyimpan aturan yang diterapkan Sunting > Perbaiki Baris Seperti Ini… pada skenario impor, satu per baris (`heading: Scene <number> - <text> → <text> #<number>#`), untuk diterapkan lagi setelah impor ulang ([Memperbaiki Skenario Impor](fixing-imports.md)).
- **Source** menyimpan cerita itu sendiri, saat Anda memilih Adaptasi > Simpan Sumber di Skenario. Jika tidak, sumber hidup di samping skenario atau dalam bundel.
- **Notes** menyimpan catatan yang belum diurutkan: catatan tentang seluruh skenario, tidak terikat pada tempat. Panel Catatan (Tampilan > Catatan) mendaftarnya terakhir, satu paragraf masing-masing; tombol **Belum Diurutkan**-nya menambahkan satu.

Notes selalu datang terakhir. Accolade menaruh blok Production, Adaptation, Characters atau Fix-Up baru tepat setelah skenario dan blok Source tepat sebelum Notes, dan membaca yang lain dalam urutan apa pun. Anda dapat membaca dan menyunting blok dengan tangan; baris yang tidak dikenal Accolade dijaga.

Aplikasi lain mengabaikan blok, tetapi blok berjalan bersama berkas. Untuk menyerahkan skenario tanpanya, pakai Berkas > Ekspor Fountain Bersih… (lihat [Format Berkas](formats.md#clean-fountain)).

### Tag breakdown

Tag breakdown tidak ditulis dalam skenario. Accolade menyimpannya dalam berkas di sampingnya (dalam bundel, atau dalam folder datanya sendiri), ditemukan lagi menurut kata-katanya. Lihat [Produksi](production.md#breakdown).

## Menyunting Fountain di tempat lain

Skenario Fountain adalah teks biasa, jadi editor apa pun dapat membukanya, dan Accolade membacanya kembali seperti ditinggalkan. Beberapa yang mengenal Fountain:

- **Zed** — pasang ekstensi **Fountain** dari panel Ekstensi Zed (ada dalam registri resmi Zed; sumber di [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) untuk penyorotan judul, nama tokoh, dialog, transisi dan catatan.
- **Highland**, **Beat**, **Slugline**, **Fade In** — aplikasi skenario yang membuka berkas .fountain.
- **[Porcupine](https://porcupine.oli.digital/)** — aplikasi penulisan skenario gratis di peramban; skenario adalah Fountain, disimpan dalam penyimpanan lokal peramban.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — ekstensi Visual Studio Code untuk menulis Fountain, dengan pratinjau dan ekspor.

Blok Accolade sendiri di akhir berjalan bersama berkas dan aplikasi lain membiarkannya. Untuk menyerahkan skenario tanpanya, pakai Berkas > Ekspor Fountain Bersih… (lihat [Format Berkas](formats.md#clean-fountain)). Saat salinan yang disunting di tempat lain kembali, Berkas > Gabungkan Perubahan… membawa masuk yang berubah (lihat [Menggabungkan Perubahan](merging.md)).
