# Fountain 참조

Fountain은 규칙이 몇 가지 있는 일반 텍스트입니다. 줄의 위치와 대문자가 그것이 무엇인지 말해 줍니다. 빈 줄 뒤의 대문자 줄은 인물명이 되고, INT.로 시작하는 줄은 씬 헤딩이 됩니다. Accolade는 입력하는 동안 각 요소에 색을 입히고 시나리오 배치로 인쇄합니다. 짧은 판은 [Fountain 문법](cheat-fountain.md) 요약표입니다.

아래 예시는 모두 입력한 그대로의 .fountain 파일 조각입니다.

Accolade는 이 규칙들을 Fountain 사양대로 읽습니다. 대본을 인쇄하는 Lexington은 이전(버전 1.19)에는 그중 네 가지를 더 느슨하게 읽었습니다. 지문 줄 바로 아래의 씬 헤딩이나 인물명, TO:로 끝나는 어떤 줄이든 장면 전환으로, 공백만 있는 줄을 대사 단락의 끝으로 읽는 것입니다. 그 읽기로 쓰인 대본은 열릴 때 한 번 그 사실을 알립니다. *예전대로 두기*는 예전처럼 읽히도록 빈 줄과 강제 표시를 더하고(실행 취소 한 번으로 되돌립니다), *새 방식으로 읽기*는 그대로 두고, *각 위치 확인*은 두 읽기가 다른 각 위치에 메모를 달아 하나씩 정할 수 있게 합니다. 각 위치는 그 줄의 가져오기 메모가 되고(실행 취소 한 번으로 모두 빼냅니다), **수정** 탭이 그것들을 따라가며 **가져오기 메모** 패널이 나열합니다(“Old, looser reading — Transition → Dialogue”). **반영**은 그 줄을 예전처럼 읽고, **남기기**는 사양대로 읽습니다([의심스러운 읽기](fixing-imports.md#readings-in-doubt-import-notes)).

## 표지

표지는 파일 맨 위, 다른 무엇보다 앞에 있는 `Key: value` 줄들의 모음입니다. 빈 줄에서 끝납니다. 값은 그 키 아래 줄에 들여써서 이어질 수 있습니다.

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

편집 > 표지…(Ctrl+Shift+T)가 이것들을 채워 줍니다.

## 씬 헤딩

INT., EXT., INT./EXT., I/E, EST. 중 하나로 시작하고 앞뒤에 빈 줄이 있는 줄은 씬 헤딩입니다. Enter를 누르면 Accolade가 대문자로 씁니다.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

다른 언어의 대본에는 고유한 단어가 있습니다. 에스페란토에서는 EN./EKST., 네덜란드어에서는 BIN./BUI. 등입니다. 힌디어는 세 가지로 옵니다. 영어 Fountain의 INT./EXT.를 쓰며 라틴 문자로 쓴 힌디어를 위한 Hindi (Latin)(`hi-Latn`), 힌디어 대본이 쓰는 대로 쓴 씬 헤딩을 위한 Hindi (Devanagari)(`घर का आँगन/रात/बाहर`, INT./EXT.도 읽힙니다)(`hi-Deva`), 그리고 어느 쪽이든 또는 둘 다를 위한 Hindi (both)(`hi`)입니다. 편집 > 대본 언어…가 그것들을 고르고, `scene.eo.fountain`이나 `scene.hi-Deva.fountain` 같은 이름의 파일은 자기 언어를 알립니다(번들은 그 안에 보관합니다. [파일 형식](formats.md#a-script-in-another-language)을 보세요).

### 강제 씬 헤딩

맨 앞의 마침표는 어떤 줄이든 씬 헤딩으로 만듭니다. 마침표 두 개는 그렇지 않습니다. `...`는 지문으로 남습니다.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### 씬 번호

씬 헤딩 끝에서 `#` 기호 사이에 있는 번호는 그 씬의 번호입니다. Fountain은 숫자만이 아니라 어떤 레이블도 허용합니다.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

제작 > 씬 번호 잠금이 모든 씬에 이것들을 씁니다. 아래 [씬 번호와 잠금](#scene-numbers-and-locks)을 보세요.

## 지문

다른 무엇도 아닌 문단은 모두 지문입니다. 줄 바꿈과 빈 줄은 입력한 그대로 유지됩니다.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

맨 앞의 느낌표는 지문을 강제합니다. 그렇지 않으면 인물명이나 씬 헤딩으로 읽힐 줄을 위해서입니다:

```
!BANG. The door slams.
```

## 인물과 대사

앞에 빈 줄이 있고 바로 아래에 텍스트가 있는 대문자 줄은 인물명입니다. 그 아래 줄들이 대사이며, 다음 빈 줄까지 이어집니다. 공백 두 칸인 줄은 대사 단락을 이어지게 합니다. 그 안의 빈 줄입니다.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### 대문자가 없는 대본

히브리어, 아랍어, 중국어, 일본어에는 대문자가 없으므로, 그 인물명은 대본 언어의 규칙으로 읽힙니다(Lexington의 설정, `[Languages]`). 대본의 인물 목록(인물 탭)에 있는 이름, 바로 아래에 괄호 지문이 있는 이름, 그 언어의 확장 중 하나가 붙은 이름(`张三（画外音）`), 또는 이름으로 두 번 이상 다시 나오는 이름입니다. 아랍어에서는 Hekaya의 방식으로, 첫 `@` 뒤의 이름입니다. 규칙이 인물명으로 읽지 않을 줄에서 서식 > 인물명을 쓰면 그 이름을 인물 목록에 넣습니다(실행 취소 한 번으로 둘 다 되돌립니다). Hekaya 파일(`.hekaya`)에서는 `@`를 씁니다. 씬 헤딩도 그 언어 고유의 어순을 따를 수 있고(`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), 장면 전환도 그 단어를 따를 수 있습니다(`- قطع -`, `淡出`).

### 강제 인물명

맨 앞의 `@`는 소문자가 들어 있어도 그 줄을 인물명으로 만듭니다. McBride 같은 이름과, 대문자가 없는 대본(히브리어, 아랍어, 중국어)에 쓰세요.

```
@McBRIDE
You're late.
```

### 확장

이름 뒤에 괄호로 이어지는 것이 그 확장입니다. V.O., O.S., CONT'D 등입니다.

```
ANNA (V.O.)
I left the next morning.
```

### 괄호 지문

대사 단락 안의 괄호 줄은 괄호 지문입니다.

```
TOM
(quietly)
Don't.
```

### 동시 대사

두 번째 인물명 뒤의 `^`는 두 대사 단락을 나란히 인쇄합니다.

```
ANNA
Now!

TOM ^
Now!
```

대사 단락과 그 번역을 나란히 두는 것은 양쪽에 같은 이름이 있는 동시 대사입니다:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

이 쌍은 대사 단락 하나로 세어지고(인물 탭, 세부 정보, 대본 리딩. 대본 리딩은 이름을 한 번만 보여 줍니다), `(TRANSLATION)`이나 `(SUBTITLE)`로 표시된 인물명은 그 자체로는 세어지지 않습니다. **페이지 설정**(PDF)에서 **대사 단락과 그 번역: 이름 한 번**은 두 열 위에 이름을 한 번만 인쇄하고, **동시 대사의 공통 괄호 지문**은 양쪽에 있는 괄호 지문을 가운데에 한 번, 두 열에 걸쳐 인쇄합니다. 이름을 한 번만 두는 것은 대본 자체의 선택입니다. 번역을 하나의 이름 아래 인쇄하는 PDF(번역된 대본 중에는 그렇게 하는 것이 있습니다)는 그것을 켠 채로 가져와지고, 페이지 설정이 그 대본에 대해 끕니다. .accolade는 그 선택을 info.json에 보관하고, 다른 파일은 이 컴퓨터에 보관합니다. 페이지 설정에서 바꾸면, 자체 선택이 없는 대본의 기본값도 됩니다. 그것이 Lexington의 설정 `DualNames`입니다. 공통 괄호 지문은 Lexington의 `ParenMerge`이므로 `lexington` 명령도 같은 방식으로 인쇄하고, PDF 가져오기도 같은 설정으로 공통 괄호 지문을 다시 읽습니다.

### 가사

`~`로 시작하는 줄은 가사입니다.

```
~Row, row, row your boat
~Gently down the stream
```

## 장면 전환

`TO:`로 끝나는 대문자 줄로 앞뒤에 빈 줄이 있는 것은 장면 전환입니다. 다른 장면 전환에는 맨 앞에 `>`가 필요합니다. FADE OUT. 같은 것 뒤에서 Enter를 누르면 Accolade가 더합니다.

```
CUT TO:

> FADE OUT.
```

## 가운데 정렬 텍스트

`>`와 `<` 사이에 있는 줄은 가운데 정렬됩니다.

```
> THE END <
```

## 강조

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I, Ctrl+U가 선택 영역 둘레에 표시를 넣습니다.

## 페이지 나눔

`=` 기호가 세 개 이상 있는 줄은 새 페이지를 시작합니다.

```
===
```

## 메모

이중 대괄호 사이의 텍스트는 메모입니다. 절대 인쇄되지 않습니다. 줄 안에 있을 수도 있고, 자체 줄을 차지할 수도 있습니다.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade는 일부 메모에 고유한 의미를 줍니다. 색과 원작 연결입니다. [Accolade 자체의 마크업](#accolades-own-markup)을 보세요.

## 보류 블록

`/*`와 `*/` 사이의 텍스트는 대본에서 완전히 빠집니다. 인쇄되지 않고 세어지지 않습니다. 잘랐지만 보관하고 싶은 씬에 쓰세요.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## 섹션

`#`로 시작하는 줄은 섹션입니다. 막, 시퀀스, 장입니다. `#` 기호가 많을수록 더 깊은 단계가 됩니다. 개요와 카드에 나타나고, 인쇄에는 절대 나타나지 않습니다. [구조](structure.md)는 그것들로 계획하는 방법을 보여 줍니다.

```
# ACT ONE

## The flood
```

## 시놉시스

`=`로 시작하는 줄은 시놉시스입니다. 섹션이나 씬 헤딩 아래 첫 번째 것은 그 헤딩 자체의 것입니다. 더 아래에 따로 서 있는 것은 비트나 계획된 순간으로, 개요에서는 자체 줄, 자체 카드가 됩니다([구조](structure.md)를 보세요). 인쇄되지 않습니다.

```
= Anna decides to leave.
```

## Accolade 자체의 마크업

아래는 모두 보통의 Fountain입니다. 메모와 보류 블록입니다. 다른 Fountain 앱(Highland, Beat, Slugline, Fade In, 또는 Fountain 확장이 있는 Zed 편집기)은 파일을 열고 그것을 그냥 인쇄하지 않습니다. Accolade는 거기서 더 읽어 냅니다.

### 씬과 섹션의 색

씬 헤딩이나 섹션 줄의 색 메모는 개요, 카드, 그리고 요청하면 내보내기에서 그것에 그 색을 줍니다. Beat가 쓰는 대로 쓰입니다. 서식 > 씬 또는 섹션 색…(Ctrl+Shift+L)이 그것을 넣습니다.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

이름이 있는 색은 red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange, brown입니다. `#ff8800` 같은 16진수 색도 됩니다.

씬 헤딩에 있는 `[[London]]` 같은 다른 메모는 태그입니다. 내보내기 대화상자는 태그나 색이 있는 씬만 인쇄할 수 있습니다.

### 원작 연결

이야기를 각색할 때 `from:`으로 시작하는 메모는 씬을 그것이 온 원작 대목에 연결합니다. Accolade는 브라우저의 Text Fragment 형식을 씁니다. 대목의 첫 단어들, 그다음 쉼표 뒤에 마지막 단어들, 그 대목만 찾을 수 있을 만큼 적게 각각에서 가져옵니다.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

연결은 앞에 파일 이름을 댈 수 있고(`[[from: story.md#:~:text=…]]`), 닮은 두 대목을 구별하기 위해 대목 바로 앞이나 뒤의 단어를 댈 수도 있습니다. 옛 형식, 대목의 첫 단어들을 따옴표로 감싼 것도 여전히 읽힙니다:

```
[[from: "She opened the door to the garden and…"]]
```

각색 > 원작 연결 업데이트가 옛 연결을 새 형식으로 다시 씁니다. 더 자세한 것은 [이야기 각색하기](adapting.md#links)를 보세요.

### 스토리보드 프레임

스토리보드 프레임은 그 줄에 따로 있는 메모로, 그것이 보여 주는 줄 아래에 Storyboard Fountain 표기법으로 쓰입니다(다른 프로그램이 보관할 수 있도록):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

그림 파일은 대본 곁이나 그 번들 안에 있습니다(대본에 `[[dataPath: boards]]` 메모가 있으면, 그 메모가 가리키는 폴더 안에). `duration`은 초 단위입니다. `continued`는 그 프레임이 앞 프레임에서 이어짐을 말합니다. 편집기에서 프레임은 칩입니다. 그 미리보기 그림과 이름입니다. 커서가 그 안으로 들어가면 메모가 나타나고, 누르면 그림이 크게 나타나며, 그림이 없는 프레임의 칩은 경고 색입니다. **서식 > 스토리보드 프레임…**(집필 탭, 그림 버튼)은 그림을 골라 번들의 `assets/`(또는 대본 곁의 `Name.assets/` 폴더)에 복사하고 커서 줄 아래에 메모를 씁니다. **페이지 설정 > 스토리보드 프레임([[board: …]])을 해당 줄 아래에 인쇄**(PDF, 처음에는 꺼짐)는 그것들을 그 줄 아래에 높이 2인치로 인쇄하며, 페이지에 걸쳐 나누는 일은 절대 없습니다.

Storyboarder의 보드도 읽히지만 절대 쓰이지는 않습니다. 그것은 각 씬 헤딩에 `#3-x2k9q#`로 번호를 매기고 씬의 보드를 대본 곁의 `storyboards/Scene-3-…-x2k9q/`에 보관합니다. 보드가 있는 씬 헤딩은 그 번호에 칩을 갖습니다. 첫 보드와 그 개수입니다. 누르면 샷, 시간, 텍스트와 함께 모두 나타납니다.

### 씬 번호와 잠금

씬 번호를 잠그면(제작 > 씬 번호 잠금) 모든 씬 헤딩이 그 번호를 갖고, 대본이 발행되면 10과 11 사이에 나중에 쓴 씬은 10A가 됩니다(또는 환경설정 > 제작이 말하는 대로 A11). 첫 발행 전에는 PDF가 그 글자를 보여 주고, 발행이 그것을 씁니다. 번호는 레이블입니다. Accolade는 10, 10A, A11 같은 번호에서만 이어 세고, 다른 레이블(`#I-1-A#`, `#PROLOGUE#`)은 그대로 둡니다.

### OMITTED 씬

제작 > 씬 삭제는 잠긴 대본에서 잘린 씬의 번호를 지킵니다. 씬 헤딩은 OMITTED가 되고, 씬은 그 바로 아래 보류 블록으로 들어가므로 제작 > 씬 복원이 그것을 되돌릴 수 있습니다.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

삭제된 각 씬은 텍스트 안에 자체 씬 헤딩을 지킵니다. 그것들을 이어진 한 줄로 인쇄하는 것(“12-14 OMITTED”)은 설정으로, 제작 > 씬 번호 다시 매기기…에서 고르고 제작 블록에 보관됩니다.

### 끝 블록

대본 끝에서 Accolade는 최대 다섯 개의 보류 블록을 보관합니다. 각 블록은 `/*`와 첫 줄에 있는 그 이름으로 시작합니다.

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

- **Production**은 씬 번호 잠금, 현재 수정본, 페이지 잠금, OMITTED 인쇄 설정을 보관합니다.
- **Adaptation**은 일부러 자른 대목과 각색하는 동안 Accolade가 배운 것을 보관합니다. 이름, 장소, 건너뛴 연결입니다.
- **Characters**는 인물 목록입니다(보기 > 인물). 줄 맨 앞의 이름, 콜론 뒤의 메모, 그리고 그 아래 들여쓴 `age:`, `look:`, `arc:`, `actor:`, `photo:` 필드(출연진 사진: 인물의 페이지에 있는 **사진 선택…**이 그림을 대본과 함께 보관하고, 인물 목록이 이름 곁에 그것을 보여 줍니다)와 메모의 추가 줄입니다. 이름만 있는 것은 아직 아무것도 쓰이지 않은 인물입니다. 이름은 쓰인 대소문자를 지키므로, 소문자 이름 목록도 됩니다. 인물명은 어떤 대소문자로든 그 항목과 맞습니다.
- **Fix-Up**은 편집 > 이런 줄 정리…가 가져온 대본에 적용한 규칙을 한 줄에 하나씩 보관해(`heading: Scene <number> - <text> → <text> #<number>#`), 다시 가져온 뒤 또 적용할 수 있게 합니다([가져온 대본 정리하기](fixing-imports.md)).
- **Source**는 각색 > 원작을 대본 안에 보관을 고를 때 이야기 자체를 보관합니다. 그렇지 않으면 원작은 대본 곁이나 번들 안에 있습니다.
- **Notes**는 미분류 메모를 보관합니다. 특정 위치에 묶이지 않은, 대본 전체에 대한 메모입니다. 메모 패널(보기 > 메모)은 그것들을 마지막에 문단씩 나열합니다. 그 **미분류** 버튼이 하나를 더합니다.

Notes는 늘 마지막에 옵니다. Accolade는 새 Production, Adaptation, Characters, Fix-Up 블록을 대본 바로 뒤에 두고, Source 블록을 Notes 바로 앞에 두며, 나머지는 어떤 순서로든 읽습니다. 블록은 손으로 읽고 편집할 수 있습니다. Accolade가 모르는 줄은 보관됩니다.

다른 앱은 블록을 무시하지만, 그것들은 파일과 함께 이동합니다. 대본을 그것들 없이 건네려면 파일 > 깨끗한 Fountain 내보내기…를 쓰세요([파일 형식](formats.md#clean-fountain)을 보세요).

### 브레이크다운 태그

브레이크다운 태그는 대본에 쓰이지 않습니다. Accolade는 그것들을 그 곁의 파일(번들 안, 또는 자체 데이터 폴더 안)에 보관하고, 그 단어로 다시 찾습니다. [제작](production.md#breakdown)을 보세요.

## 다른 곳에서 Fountain 편집하기

Fountain 대본은 일반 텍스트이므로 어떤 편집기로든 열 수 있고, Accolade는 남겨진 그대로 다시 읽습니다. Fountain을 아는 것 중 일부:

- **Zed** — 씬 헤딩, 인물명, 대사, 장면 전환, 메모의 강조를 위해 Zed의 Extensions 패널에서 **Fountain** 확장을 설치하세요(Zed의 공식 레지스트리에 있습니다. 소스는 [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)).
- **Highland**, **Beat**, **Slugline**, **Fade In** — .fountain 파일을 여는 시나리오 앱.
- **[Porcupine](https://porcupine.oli.digital/)** — 브라우저에서 쓰는 무료 시나리오 작성 앱. 대본은 Fountain이며 브라우저의 로컬 저장소에 보관됩니다.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — Fountain을 쓰기 위한 Visual Studio Code 확장. 미리 보기와 내보내기 포함.

끝에 있는 Accolade 자체의 블록은 파일과 함께 이동하고 다른 앱은 그것들을 건드리지 않습니다. 대본을 그것들 없이 건네려면 파일 > 깨끗한 Fountain 내보내기…를 쓰세요([파일 형식](formats.md#clean-fountain)을 보세요). 다른 곳에서 편집한 복사본이 돌아오면 파일 > 변경 사항 병합…이 바뀐 것을 가져옵니다([변경 사항 병합](merging.md)을 보세요).
