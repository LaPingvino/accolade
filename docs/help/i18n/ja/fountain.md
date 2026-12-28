# Fountain リファレンス

Fountain は、少しのルールのあるプレーンテキストです。行の位置と大文字が、それが何かを示します。空行のあとの大文字の行は役名になり、INT. で始まる行は柱になります。Accolade はタイプしながら各要素に色を付け、映画脚本のレイアウトで印刷します。短い版は [Fountain の構文](cheat-fountain.md) の早見表です。

以下の例はすべて、タイプしたとおりの .fountain ファイルの一部です。

Accolade はこれらのルールを Fountain の仕様どおりに読みます。脚本を印刷する Lexington は、以前（バージョン 1.19）はそのうち四つをより緩く読んでいました。ト書きの行のすぐ下にある柱や役名、TO: で終わるどんな行も場面転換として、スペースだけの行を発話の終わりとして、です。その読み方で書かれた脚本は、開いたときに一度だけその旨を示します。*元のままにする* は、以前のように読めるよう空行と強制マークを追加し（元に戻す 1 回で取り消せます）、*新しい読み方にする* はそのままにし、*各か所を確認* は二つの読み方が違う各か所にメモを付けて、一つずつ決められるようにします。各か所はその行のインポートメモになり（元に戻す 1 回ですべて取り除けます）、**改稿** タブがそれらをたどり、**インポートメモ** ペインが一覧します（「Old, looser reading — Transition → Dialogue」）。**取り込む** はその行を以前のように読み、**残す** は仕様どおりに読みます（[疑わしい読み方](fixing-imports.md#readings-in-doubt-import-notes)）。

## 表紙

表紙は、ファイルのいちばん上、他の何よりも前にある `Key: value` の行の集まりです。空行で終わります。値はそのキーの下の行に、インデントして続けることができます。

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

編集 > 表紙…（Ctrl+Shift+T）がこれらを埋めてくれます。

## 柱

INT.、EXT.、INT./EXT.、I/E、EST. のいずれかで始まり、前後に空行のある行は柱です。Enter を押すと、Accolade が大文字で書きます。

```
INT. KITCHEN - NIGHT

Rain against the window.
```

他の言語の脚本には独自の言葉があります。エスペラントでは EN./EKST.、オランダ語では BIN./BUI.、などです。ヒンディー語は三つの形で来ます。英語の Fountain の INT./EXT. で、ラテン文字で書かれたヒンディー語のための Hindi (Latin)（`hi-Latn`）、ヒンディー語の脚本が書くように書かれた柱のための Hindi (Devanagari)（`घर का आँगन/रात/बाहर`、INT./EXT. も読まれます）（`hi-Deva`）、そしてどちらか、または両方のための Hindi (both)（`hi`）です。編集 > 脚本の言語… がそれらを選び、`scene.eo.fountain` や `scene.hi-Deva.fountain` のような名前のファイルは自分の言語を示します（バンドルはその中に保持します。[ファイル形式](formats.md#a-script-in-another-language) を参照）。

### 強制した柱

行頭のピリオドは、どんな行も柱にします。ピリオド二つはそうしません。`...` はト書きのままです。

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### シーン番号

柱の末尾で `#` 記号に挟まれた番号は、そのシーンの番号です。Fountain は数字だけでなく、どんなラベルも許します。

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

制作 > シーン番号を固定 がすべてのシーンにこれらを書きます。以下の [シーン番号と固定](#scene-numbers-and-locks) を参照してください。

## ト書き

他の何かでない段落はすべてト書きです。改行と空行はタイプしたとおりに保持されます。

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

行頭の感嘆符はト書きを強制します。そうしなければ役名や柱として読まれる行のために：

```
!BANG. The door slams.
```

## 登場人物と台詞

前に空行があり、すぐ下にテキストのある大文字の行は役名です。その下の行が台詞で、次の空行まで続きます。スペース二つの行は発話を続けさせます。その中の空行です。

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### 大文字のない脚本

ヘブライ語、アラビア語、中国語、日本語には大文字がないので、その役名は脚本の言語のルールで読まれます（Lexington の設定、`[Languages]`）。脚本の登場人物リスト（登場人物タブ）にある名前、すぐ下にカッコ書きのある名前、その言語の拡張の一つが付いた名前（`张三（画外音）`）、あるいは名前として二度以上戻ってくる名前です。アラビア語では、Hekaya のやり方で、最初の `@` のあとの名前です。ルールが役名として読まない行で書式 > 役名 を使うと、その名前を登場人物リストに入れます（元に戻す 1 回で両方取り消せます）。Hekaya ファイル（`.hekaya`）では `@` を書きます。柱もその言語独自の語順に従うことができ（`场景1 咖啡馆 日 内`、`18. GERICHTSSAAL INNEN/TAG`）、場面転換もその言葉に従えます（`- قطع -`、`淡出`）。

### 強制した役名

行頭の `@` は、小文字が入っていてもその行を役名にします。McBride のような名前や、大文字のない脚本（ヘブライ語、アラビア語、中国語）に使ってください。

```
@McBRIDE
You're late.
```

### 拡張

名前のあとに括弧で続くものがその拡張です。V.O.、O.S.、CONT'D などです。

```
ANNA (V.O.)
I left the next morning.
```

### カッコ書き

発話の中の括弧の行はカッコ書きです。

```
TOM
(quietly)
Don't.
```

### 同時台詞

2 つ目の役名のあとの `^` は、二つの発話を並べて印刷します。

```
ANNA
Now!

TOM ^
Now!
```

発話とその翻訳を並べるのは、両側に同じ名前のある同時台詞です：

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

このペアは一つの発話として数えられ（登場人物タブ、詳細、本読み。本読みは名前を一度だけ示します）、`(TRANSLATION)` や `(SUBTITLE)` と印された役名は、それ自体では数えられません。**ページ設定**（PDF）では、**発話とその翻訳：名前を一度** が両方の列の上に名前を一度だけ印刷し、**同時台詞の共通のカッコ書き** が両側にあるカッコ書きを中央に一度、両方の列にまたがって印刷します。名前を一度だけにすることは脚本自体の選択です。翻訳を一つの名前の下に印刷する PDF（翻訳された脚本の中にはそうするものがあります）は、それをオンにしてインポートされ、ページ設定がその脚本についてオフにします。.accolade はその選択を info.json に保持し、他のファイルはこのコンピュータに保持します。ページ設定で変更されると、それは自分の選択を持たない脚本の既定にもなります。それが Lexington の設定 `DualNames` です。共通のカッコ書きは Lexington の `ParenMerge` なので、`lexington` コマンドも同じように印刷し、PDF のインポートも同じ設定で共通のカッコ書きを読み戻します。

### 歌詞

`~` で始まる行は歌詞です。

```
~Row, row, row your boat
~Gently down the stream
```

## 場面転換

`TO:` で終わる大文字の行で、前後に空行があるものは場面転換です。他の場面転換には行頭に `>` が必要です。FADE OUT. などのあとで Enter を押すと、Accolade が追加します。

```
CUT TO:

> FADE OUT.
```

## 中央揃えのテキスト

`>` と `<` の間にある行は中央揃えです。

```
> THE END <
```

## 強調

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B、Ctrl+I、Ctrl+U が選択範囲の周りにマークを付けます。

## 改ページ

`=` 記号が三つ以上ある行は、新しいページを始めます。

```
===
```

## メモ

二重の角括弧の間にあるテキストはメモです。決して印刷されません。行の中に置くことも、独自の行を占めることもできます。

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade は一部のメモに独自の意味を与えます。色と原作へのリンクです。[Accolade 独自のマークアップ](#accolades-own-markup) を参照してください。

## ボツ

`/*` と `*/` の間にあるテキストは、脚本から完全に除かれます。印刷されず、数えられません。カットしたけれど保持したいシーンに使ってください。

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## セクション

`#` で始まる行はセクションです。幕、シークエンス、章です。`#` 記号が多いほど深いレベルになります。アウトラインとカードに表示され、印刷には決して表示されません。[構成](structure.md) が、それらで計画する方法を示します。

```
# ACT ONE

## The flood
```

## あらすじ

`=` で始まる行はあらすじです。セクションや柱の下の最初のものは、その見出し自体のものです。もっと下に単独で立つものはビートや計画された瞬間で、アウトラインでは独自の行、独自のカードになります（[構成](structure.md) を参照）。印刷されません。

```
= Anna decides to leave.
```

## Accolade 独自のマークアップ

以下はすべて通常の Fountain です。メモとボツです。他の Fountain アプリ（Highland、Beat、Slugline、Fade In、あるいは Fountain 拡張のある Zed エディタ）はファイルを開き、それを単に印刷しません。Accolade はそこからもっと読み取ります。

### シーンとセクションの色

柱やセクションの行にある色のメモは、アウトライン、カード、そして頼めばエクスポートで、それにその色を与えます。Beat が書くように書かれます。書式 > シーンまたはセクションの色…（Ctrl+Shift+L）がそれを入れます。

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

名前のある色は red、blue、green、pink、magenta、gray、purple、cyan、teal、yellow、orange、brown です。`#ff8800` のような 16 進の色も使えます。

柱にある `[[London]]` のような他のメモはタグです。エクスポートダイアログは、タグや色のあるシーンだけを印刷できます。

### 原作へのリンク

物語を脚色するとき、`from:` で始まるメモはシーンを、それが由来する原作の一節にリンクします。Accolade はブラウザの Text Fragment の形式を書きます。一節の最初の言葉、そしてコンマのあとに最後の言葉、その一節だけを見つけられるだけ少なく、それぞれから取ります。

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

リンクは前にファイル名を付けることができ（`[[from: story.md#:~:text=…]]`）、似た二つの一節を区別するために、一節のすぐ前やあとの言葉を付けることもできます。古い形式、一節の最初の言葉を引用符で囲んだものも、まだ読まれます：

```
[[from: "She opened the door to the garden and…"]]
```

脚色 > 原作のリンクを更新 が古いリンクを新しい形式に書き直します。詳しくは [物語を脚色する](adapting.md#links) をどうぞ。

### 絵コンテのコマ

絵コンテのコマは、その行に単独で置かれたメモで、それが示す行の下に、Storyboard Fountain の記法で書かれます（他のプログラムが保持できるように）：

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

画像のファイルは脚本の隣、あるいはそのバンドルの中（脚本に `[[dataPath: boards]]` というメモがあれば、そのメモが名指すフォルダの中）にあります。`duration` は秒単位です。`continued` は、そのコマが前のコマから続いていることを示します。エディタではコマはチップです。そのサムネイルと名前です。カーソルがその中に入るとメモが表示され、タップすると画像が大きく表示され、画像が欠けているコマのチップは警告色になります。**書式 > 絵コンテのコマ…**（執筆タブ、画像ボタン）は画像を選び、バンドルの `assets/`（あるいは脚本の隣の `Name.assets/` フォルダ）にコピーし、カーソルの行の下にメモを書きます。**ページ設定 > 絵コンテのコマ（[[board: …]]）を行の下に印刷**（PDF、最初はオフ）は、それらを行の下に、高さ 2 インチで印刷し、ページにまたがって分割することは決してありません。

Storyboarder のボードも読まれますが、決して書かれません。それは各柱に `#3-x2k9q#` と番号を付け、シーンのボードを脚本の隣の `storyboards/Scene-3-…-x2k9q/` に保持します。ボードのある柱は、その番号にチップを持ちます。最初のボードとその数です。タップすると、ショット、時間、テキストとともにすべてが表示されます。

### シーン番号と固定

シーン番号を固定すると（制作 > シーン番号を固定）、すべての柱がその番号を持ち、脚本が発行されると、10 と 11 の間にあとで書かれたシーンは 10A になります（あるいは環境設定 > 制作 が言うように A11）。最初の発行の前は PDF がその文字を示し、発行がそれを書きます。番号はラベルです。Accolade は 10、10A、A11 のような番号からだけ数え続け、他のラベル（`#I-1-A#`、`#PROLOGUE#`）はそのままにします。

### OMITTED シーン

制作 > シーンを欠番にする は、固定された脚本でカットしたシーンの番号を保持します。柱は OMITTED になり、シーンはそのすぐ下のボツに入るので、制作 > シーンを復元 がそれを戻せます。

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

欠番になった各シーンは、テキストの中に自分の柱を保持します。それらを一続きで一行として印刷すること（「12-14 OMITTED」）は設定で、制作 > シーン番号を振り直す… で選ばれ、制作ブロックに保持されます。

### 末尾のブロック

脚本の末尾で、Accolade は最大五つのボツブロックを保持します。各ブロックは `/*` と、最初の行にあるその名前で始まります。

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

- **Production** は、シーン番号の固定、現在の改訂、ページの固定、OMITTED の印刷設定を保持します。
- **Adaptation** は、意図的にカットした一節と、脚色しながら Accolade が学んだことを保持します。名前、場所、飛ばしたリンクです。
- **Characters** は登場人物リストです（表示 > 登場人物）。行頭の名前、コロンのあとのメモ、そしてその下にインデントされた `age:`、`look:`、`arc:`、`actor:`、`photo:` のフィールド（キャスト写真：登場人物のページにある **写真を選択…** が画像を脚本と一緒に保持し、登場人物リストが名前の隣にそれを表示します）と、メモのさらなる行です。名前だけのものは、まだ何も書かれていない登場人物です。名前は書かれた大文字小文字を保持するので、小文字の名前のリストも使えます。役名はどんな大文字小文字でもその項目に一致します。
- **Fix-Up** は、編集 > 同様の行を整形… がインポートした脚本に適用したルールを、一行に一つ保持し（`heading: Scene <number> - <text> → <text> #<number>#`）、再インポートのあとにもう一度適用できるようにします（[インポートした脚本を整える](fixing-imports.md)）。
- **Source** は、脚色 > 原作を脚本内に保存 を選んだとき、物語自体を保持します。そうでなければ、原作は脚本の隣、あるいはバンドルの中にあります。
- **Notes** は未整理のメモを保持します。特定の場所に結び付かない、脚本全体についてのメモです。メモペイン（表示 > メモ）はそれらを最後に、一段落ずつ一覧します。その **未整理** ボタンが一つ追加します。

Notes は常に最後に来ます。Accolade は新しい Production、Adaptation、Characters、Fix-Up ブロックを脚本のすぐあとに置き、Source ブロックを Notes のすぐ前に置き、他のものはどんな順序でも読みます。ブロックは手で読んで編集できます。Accolade が知らない行は保持されます。

他のアプリはブロックを無視しますが、それらはファイルと一緒に移動します。脚本をそれらなしで渡すには、ファイル > クリーンな Fountain をエクスポート… を使ってください（[ファイル形式](formats.md#clean-fountain) を参照）。

### ブレイクダウンのタグ

ブレイクダウンのタグは脚本には書かれません。Accolade はそれらをその隣のファイル（バンドルの中、あるいは独自のデータフォルダの中）に保持し、その言葉で再び見つけます。[制作](production.md#breakdown) を参照してください。

## 他の場所で Fountain を編集する

Fountain の脚本はプレーンテキストなので、どんなエディタでも開くことができ、Accolade は残されたとおりに読み戻します。Fountain を知っているものの一部：

- **Zed** — 柱、役名、台詞、場面転換、メモのハイライトのために、Zed の Extensions パネルから **Fountain** 拡張をインストールしてください（Zed の公式レジストリにあります。ソースは [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)）。
- **Highland**、**Beat**、**Slugline**、**Fade In** — .fountain ファイルを開く映画脚本アプリ。
- **[Porcupine](https://porcupine.oli.digital/)** — ブラウザで使える無料の脚本執筆アプリ。脚本は Fountain で、ブラウザのローカルストレージに保持されます。
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — Fountain を書くための Visual Studio Code 拡張。プレビューとエクスポート付き。

末尾にある Accolade 独自のブロックはファイルと一緒に移動し、他のアプリはそれらに触れません。脚本をそれらなしで渡すには、ファイル > クリーンな Fountain をエクスポート… を使ってください（[ファイル形式](formats.md#clean-fountain) を参照）。他の場所で編集したコピーが戻ってきたとき、ファイル > 変更を統合… が変わったところを取り込みます（[変更を統合する](merging.md) を参照）。
