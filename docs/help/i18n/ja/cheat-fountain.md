# Fountain の構文

1 要素に 1 行。空行が大切です。ほとんどの要素は前に空行が必要です。詳しくは [Fountain リファレンス](fountain.md) をどうぞ。

## 脚本

- **表紙** — 先頭に `Title: The Long Rain`。空行で終わります
- **柱** — `INT. KITCHEN - NIGHT`（EXT.、INT./EXT.、I/E、EST. も）
- **強制した柱** — `.FLASHBACK`
- **シーン番号** — `INT. KITCHEN - NIGHT #12A#`
- **ト書き** — それ以外の段落：`Rain against the window.`
- **強制したト書き** — `!BANG. The door slams.`
- **役名** — 大文字の `ANNA`、上に空行、すぐ下に台詞
- **強制した役名** — `@McBRIDE`
- **拡張** — `ANNA (V.O.)`
- **台詞** — 役名のすぐ下の行：`Is it still raining?`
- **カッコ書き** — 発話の中の `(quietly)`
- **同時台詞** — 2 つ目の役名に `TOM ^`
- **歌詞** — `~Row, row, row your boat`
- **場面転換** — `CUT TO:` または `> FADE OUT.`
- **中央揃え** — `> THE END <`
- **改ページ** — `===`

## 強調

- **斜体** — `*word*`（Ctrl+I）
- **太字** — `**word**`（Ctrl+B）
- **太字の斜体** — `***word***`
- **下線** — `_word_`（Ctrl+U）

## 印刷されないもの

- **メモ** — `[[Check the date.]]`
- **ボツ** — 除く行を `/* … */` で囲む
- **セクション** — `# ACT ONE`、`## The flood`
- **あらすじ** — `= Anna decides to leave.`

## 要素のキー

- **Ctrl+1 … Ctrl+8** — 柱、ト書き、役名、カッコ書き、台詞、場面転換、中央揃え、歌詞
- **Tab** — 空行では役名、台詞の中ではカッコ書き

Accolade 独自のブロックとリンク：[Accolade のブロックとリンク](cheat-blocks.md)。
