# Fountain 参考

Fountain 是带几条规则的纯文本。一行的位置和它的大写字母说明它是什么：大写行前的空行使它成为角色名，以 INT. 开头的行成为场景标题。Accolade 在你输入时给每个元素上色，并以剧本版式打印它们。简短版是 [Fountain 语法](cheat-fountain.md)速查表。

下面每个例子都是一个 .fountain 文件的一部分，完全按输入的样子。

Accolade 按 Fountain 规范的规定读取这些规则。打印剧本的 Lexington 以前（1.19 版）把其中四条读得更宽松：紧跟在动作行下面的场景标题或角色名、任何以 TO: 结尾的行作为转场、一行空格作为一段对白的结束。按那种读法写的剧本在打开时会说明一次：*保持原样*添加使它按以前方式读取的空行和强制标记（一次撤销可把它们收回），*按新方式读取*让它保持原样，*逐处检查*把两种读法不同的每一处记下，逐一解决：每一处成为其行上的一条导入备注（一次撤销可把它们全部去掉），**修订**选项卡逐步走过它们，**导入备注**窗格列出它们（“旧的、较宽松的读法 — 转场 → 对白”），**接受**按以前方式读该行，**保留**按规范读（[存疑的读法](fixing-imports.md#readings-in-doubt-import-notes)）。

## 封面页

封面页是文件最顶部的一组 `Key: value` 行，在其他任何内容之前。空行结束它。值可以写在它的键下面的行上，带缩进。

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

编辑 > 封面页…（Ctrl+Shift+T）为你填写这些。

## 场景标题

以 INT.、EXT.、INT./EXT.、I/E 或 EST. 开头、前面和后面都有空行的行，是场景标题。Accolade 在你按 Enter 时把它写成大写。

```
INT. KITCHEN - NIGHT

Rain against the window.
```

其他语言的剧本有自己的词：世界语的 EN./EKST.，荷兰语的 BIN./BUI.，等等。印地语有三种方式：印地语（拉丁字母）用于用拉丁字母写、带英文 Fountain 的 INT./EXT. 的印地语（`hi-Latn`），印地语（天城文）用于按印地语剧本写法写的标题，`घर का आँगन/रात/बाहर`，INT./EXT. 仍可读（`hi-Deva`），以及印地语（两者）用于任一种或两种（`hi`）。编辑 > 剧本语言…选择它们，名为 `scene.eo.fountain` 或 `scene.hi-Deva.fountain` 的文件说明它自己的语言（捆绑包把它保存在内部；见[文件格式](formats.md#a-script-in-another-language)）。

### 强制场景标题

开头的句点使任何行成为标题。两个句点不会：`...` 仍是动作。

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### 场景编号

标题末尾 `#` 号之间的数字是场景的编号。Fountain 允许任何标签，不只是数字。

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

制作 > 锁定场景编号为每个场景写这些。见下面的[场景编号与锁定](#scene-numbers-and-locks)。

## 动作

任何不是其他东西的段落都是动作。换行和空行按输入保留。

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

开头的感叹号强制动作，用于本来会读作角色名或标题的行：

```
!BANG. The door slams.
```

## 角色与对白

前面有空行、下面紧接文字的大写行是角色名。它下面的行是对白，直到下一个空行。一行两个空格使对白继续：它里面的一个空行。

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### 没有大写字母的文字

希伯来语、阿拉伯语、中文和日语没有大写字母，所以它们的角色名按剧本语言的规则读取（Lexington 的配置，`[Languages]`）：剧本角色列表（角色选项卡）中的名字、下面紧接括号提示的名字、带该语言扩展之一的名字（`张三（画外音）`），或多次作为名字出现的名字；在阿拉伯语中，按 Hekaya 的方式，第一次 `@` 之后的名字。格式 > 角色用在规则不会读作角色名的行上，会把名字放入角色列表（一次撤销可把两者收回）；在 Hekaya 文件（`.hekaya`）中它写 `@`。标题也可以跟随该语言自己的词序（`场景1 咖啡馆 日 内`、`18. GERICHTSSAAL INNEN/TAG`），转场跟随它的词（`- قطع -`、`淡出`）。

### 强制角色名

开头的 `@` 使该行成为角色名，即使其中有小写字母。把它用于 McBride 这样的名字，以及没有大写字母的文字（希伯来语、阿拉伯语、中文）。

```
@McBRIDE
You're late.
```

### 扩展

名字后括号中的内容是它的扩展：V.O.、O.S.、CONT'D 等等。

```
ANNA (V.O.)
I left the next morning.
```

### 括号提示

一段对白中括号里的行是括号提示。

```
TOM
(quietly)
Don't.
```

### 双人对白

第二个角色名后的 `^` 把两段对白并排打印。

```
ANNA
Now!

TOM ^
Now!
```

一段对白和它的译文并排是双人对白，两边同名：

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

这一对算作一段对白（角色选项卡、详情、剧本围读，它把名字显示一次），标为 `(TRANSLATION)` 或 `(SUBTITLE)` 的角色名算作没有自己的对白。在**页面设置**（PDF）中，**一段对白和它的译文：名字一次**把名字在两栏上方打印一次，**双人对白共享的括号提示**把两边都有的括号提示在中间跨两栏打印一次。名字一次是剧本自己的选择：把译文打印在一个名字下的 PDF（一些翻译剧本这样做）导入时它开着，页面设置为该剧本把它关掉。.accolade 把选择保存在它的 info.json 中，其他任何文件保存在这台电脑上。在页面设置中更改时，它也是没有自己选择的剧本的默认值，即 Lexington 的设置 `DualNames`；共享括号提示是 Lexington 的 `ParenMerge`，所以 `lexington` 命令以同样方式打印，PDF 导入按同一设置把共享括号提示读回来。

### 歌词

以 `~` 开头的行是歌词。

```
~Row, row, row your boat
~Gently down the stream
```

## 转场

以 `TO:` 结尾、周围有空行的大写行是转场。其他任何转场需要开头的 `>`；Accolade 在你在 FADE OUT. 之类后按 Enter 时添加它。

```
CUT TO:

> FADE OUT.
```

## 居中文本

`>` 和 `<` 之间的行居中。

```
> THE END <
```

## 强调

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B、Ctrl+I 和 Ctrl+U 把标记放在选中内容周围。

## 分页符

三个或更多 `=` 号的一行开始新的一页。

```
===
```

## 备注

双中括号之间的文字是备注。它从不打印。它可以坐在一行内或占自己的行。

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade 给一些备注自己的含义：颜色和原著链接。见 [Accolade 自己的标记](#accolades-own-markup)。

## 弃稿区

`/*` 和 `*/` 之间的文字完全略去在剧本之外：不打印也不计数。把它用于你删掉但想保留的场景。

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## 章节

以 `#` 开头的行是章节：幕、序列、章。更多 `#` 号使层级更深。它们显示在大纲和卡片中，从不打印。[结构](structure.md)展示如何用它们规划。

```
# ACT ONE

## The flood
```

## 梗概

以 `=` 开头的行是梗概。章节或场景标题下的第一条是该标题自己的；更下面单独站立的一条是节拍或计划的时刻，在大纲中有自己的一行，在卡片中有自己的一张卡（见[结构](structure.md)）。不打印。

```
= Anna decides to leave.
```

## Accolade 自己的标记

下面一切都是普通 Fountain：备注和弃稿区。其他 Fountain 应用（Highland、Beat、Slugline、Fade In，或带 Fountain 扩展的 Zed 编辑器）打开文件，只是简单地不打印它。Accolade 从中读出更多。

### 场景与章节颜色

标题或章节行上的颜色备注给它在大纲、卡片中，以及如果你要求，在导出中的那种颜色。它按 Beat 的写法写。格式 > 场景或章节颜色…（Ctrl+Shift+L）把它放入。

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

命名的颜色是 red、blue、green、pink、magenta、gray、purple、cyan、teal、yellow、orange 和 brown。`#ff8800` 这样的十六进制颜色也可以。

标题上的其他备注，如 `[[London]]`，是标签：导出对话框可以只打印带某个标签或颜色的场景。

### 原著链接

当你改编一个故事时，以 `from:` 开头的备注把一个场景链接到它来自的原著段落。Accolade 写浏览器的 Text Fragment 形式：段落的最初几个词，然后逗号后的最后几个词，每边用尽可能少的词找到那一段且没有其他段。

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

链接可以在前面命名一个文件，`[[from: story.md#:~:text=…]]`，以及段落正前或正后的词，以区分两个相似段落。较旧的形式，引号中的段落最初几个词，仍可读：

```
[[from: "She opened the door to the garden and…"]]
```

改编 > 更新原著链接把旧链接重写为新形式。更多见[改编一个故事](adapting.md#links)。

### 分镜画面

分镜画面是单独占一行的备注，在它展示的行下面，用 Storyboard Fountain 的记法（这样其他程序保留它）：

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

图片文件在剧本旁或在它的捆绑包中（在 `[[dataPath: boards]]` 备注命名的文件夹中，如果剧本有的话）；`duration` 以秒为单位；`continued` 说明画面从前一幅继续。在编辑器中画面是一个小块——它的缩略图和名字；光标进入它显示备注，点按把图片显示得很大，缺失图片的小块是警告颜色。**格式 > 分镜画面…**（写作选项卡，图片按钮）选择一张图片，把它复制到捆绑包的 `assets/`（或剧本旁的 `Name.assets/` 文件夹）并把备注写在光标行下面。**页面设置 > 打印分镜画面**（PDF，起初关闭）把它们打印在它们的行下面，两英寸高，从不跨页分割。

Storyboarder 的分镜也被读取，从不写入：它把每个标题编号为 `#3-x2k9q#`，把一个场景的分镜保存在剧本旁的 `storyboards/Scene-3-…-x2k9q/` 中。带分镜的标题在它的编号上有一个小块——第一幅分镜和有多少幅；点按显示全部，带它们的镜头、时间和文字。

### 场景编号与锁定

一旦你锁定场景编号（制作 > 锁定场景编号），每个标题都带它的编号，一旦剧本发布，之后在 10 和 11 之间写的场景得到 10A（或 A11，按偏好设置 > 制作所说）；在第一次发布之前 PDF 显示字母，发布把它写下。编号是标签：Accolade 只从 10、10A 或 A11 这样的编号往后数，把其他任何标签（`#I-1-A#`、`#PROLOGUE#`）完全按原样留下。

### 省略的场景

制作 > 省略场景在锁定剧本中保留删掉场景的编号。标题变成 OMITTED，场景进入它正下方的弃稿区，这样制作 > 恢复场景可以把它带回来。

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

每个省略场景在文本中保留自己的标题。把一串它们打印为一行（“12-14 OMITTED”）是一个设置，在制作 > 重新编号场景…中选择，保存在制作块中。

### 末尾块

在剧本末尾 Accolade 保留多达五个弃稿区块。每个以 `/*` 和它第一行上的名字开始。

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

- **Production** 保存场景编号锁定、当前修订、页面锁定和 OMITTED 打印设置。
- **Adaptation** 保存你故意删掉的段落和 Accolade 在你改编时学到的：名字、地点、跳过的链接。
- **Characters** 是角色列表（视图 > 角色）：一行开头的名，它冒号后的备注，它下面缩进的字段 `age:`、`look:`、`arc:`、`actor:` 和 `photo:`（演员照片：角色页面中的**选择照片…**把图片与剧本保存在一起，角色列表在名字旁显示它）和更多备注行。单独的名字是尚无任何内容的角色。名字保留它们写入的大小写，所以小写名字列表也可以；角色名以任何大小写匹配它的条目。
- **Fix-Up** 保存编辑 > 修整同类行…应用于导入剧本的规则，一行一条（`heading: Scene <number> - <text> → <text> #<number>#`），以便重新导入后再次应用（[修整导入的剧本](fixing-imports.md)）。
- **Source** 保存故事本身，当你选择改编 > 在剧本中保留原著时。否则原著在剧本旁或捆绑包中。
- **Notes** 保存未整理的备注：关于整个剧本的备注，不绑在某个位置。备注窗格（视图 > 备注）把它们列在最后，一段一条；它的**未整理**按钮添加一条。

Notes 总是最后。Accolade 把新的 Production、Adaptation、Characters 或 Fix-Up 块放在剧本正后，Source 块放在 Notes 正前，它以任何顺序读取其他块。你可以手动读取和编辑这些块；Accolade 不认识的行会被保留。

其他应用忽略这些块，但它们随文件一起走。要不带它们交出剧本，使用文件 > 导出纯净 Fountain…（见[文件格式](formats.md#clean-fountain)）。

### 拆解标签

拆解标签不写在剧本中。Accolade 把它们保存在它旁的一个文件中（在捆绑包中，或在它自己的数据文件夹中），凭它们的词再次找到。见[制作](production.md#breakdown)。

## 在别处编辑 Fountain

Fountain 剧本是纯文本，所以任何编辑器都能打开它，Accolade 按它留下的样子把它读回来。一些认识 Fountain 的：

- **Zed** — 从 Zed 的扩展面板安装 **Fountain** 扩展（它在 Zed 的官方注册表中；源码在 [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)），用于标题、角色名、对白、转场和备注的高亮。
- **Highland**、**Beat**、**Slugline**、**Fade In** — 打开 .fountain 文件的剧本应用。
- **[Porcupine](https://porcupine.oli.digital/)** — 浏览器中的免费剧本写作应用；剧本是 Fountain，保存在浏览器的本地存储中。
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — Visual Studio Code 扩展，用于写 Fountain，带预览和导出。

Accolade 自己在末尾的块随文件一起走，其他应用让它们安静待着。要不带它们交出剧本，使用文件 > 导出纯净 Fountain…（见[文件格式](formats.md#clean-fountain)）。当在别处编辑的副本回来时，文件 > 合并更改…带来改了什么（见[合并更改](merging.md)）。
