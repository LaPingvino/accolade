# Referénsia Fountain

Fountain mak testu moos ho regra balun. Liña ida nia fatin no ninia letra boot dehan saida mak nia: liña mamuk ida molok liña ho letra boot halo nia sai naran personajen, liña ida ne'ebé hahú ho INT. halo nia sai títulu sena. Accolade fó kór ba kada elementu bainhira Ita hakerek no imprime sira ho layout roteiru. Versaun badak mak kartaun [Sintaxe Fountain](cheat-fountain.md).

Ezemplu ida-idak iha okos mak pedasuk ida husi ficheiru .fountain, loos hanesan hakerek.

Accolade lee regra sira-ne'e hanesan espesifikasaun Fountain iha sira. Lexington, ne'ebé imprime roteiru, uluk (versaun 1.19) lee haat husi sira soltu liu: títulu sena ka naran personajen iha liña asaun nia okos kedas, liña ruma ne'ebé remata ho TO: hanesan tranzisaun, liña espasu ida hanesan koalia ida nia rohan. Roteiru ida hakerek tuir leitura ne'e dehan nune'e bainhira nia loke, dala ida: *Mantein Hanesan Uluk* aumenta liña mamuk no marka forsa sira ne'ebé halo nia lee hanesan uluk (Dezfaz ida lori sira fila), *Lee ho Maneira Foun* husik nia hanesan nia iha, no *Verifika Kada Fatin* nota kada fatin ne'ebé leitura rua diferente, atu rezolve ida por ida: ida-idak sai nota importasaun ida iha ninia liña (Dezfaz ida hasai sira hotu), tabu **Revizaun** la'o liu sira no painel **Nota Importasaun** lista sira ("Leitura tuan, soltu liu — Tranzisaun → Diálogu"), **Simu** lee liña hanesan uluk no **Mantein** hanesan espesifikasaun halo ([Leitura duvidozu](fixing-imports.md#readings-in-doubt-import-notes)).

## Pájina títulu

Pájina títulu mak grupu liña `Key: value` iha ficheiru nia leten loos, molok buat seluk hotu. Liña mamuk ida taka nia. Valór ida bele bá liña sira iha ninia xave nia okos, ho indentasaun.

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

Edita > Pájina Títulu… (Ctrl+Shift+T) prenxe sira-ne'e ba Ita.

## Títulu sena

Liña ida ne'ebé hahú ho INT., EXT., INT./EXT., I/E ka EST., ho liña mamuk ida molok no depois nia, mak títulu sena. Accolade hakerek nia ho letra boot bainhira Ita hanehan Enter.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Roteiru iha lian seluk iha sira-nia liafuan rasik: EN./EKST. iha esperanto, BIN./BUI. iha olandés, no nune'e tuir mai. Hindi mai ho maneira tolu: Hindi (Latin) ba Hindi hakerek ho letra Latin ho INT./EXT. Fountain inglés nian (`hi-Latn`), Hindi (Devanagari) ba títulu sira hakerek hanesan roteiru Hindi hakerek sira, `घर का आँगन/रात/बाहर`, ho INT./EXT. lee nafatin (`hi-Deva`), no Hindi (rua hotu) ba ida ka rua hotu (`hi`). Edita > Lian Roteiru… hili sira, no ficheiru ida naran hanesan `scene.eo.fountain` ka `scene.hi-Deva.fountain` dehan ninia lian rasik (pakote ida mantein nia iha laran; haree [Formatu Ficheiru](formats.md#a-script-in-another-language)).

### Títulu sena forsadu

Pontu ida iha hahú halo liña ruma sai títulu. Pontu rua lae: `...` hela asaun.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Númeru sena

Númeru ida entre sinál `#` iha títulu nia rohan mak sena nia númeru. Fountain permite etiketa ruma, la'ós númeru de'it.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Produsaun > Xavi Númeru Sena hakerek sira-ne'e ba kada sena. Haree [Númeru sena no xavi](#scene-numbers-and-locks) iha okos.

## Asaun

Parágrafu ruma ne'ebé la'ós buat seluk mak asaun. Kebra liña no liña mamuk mantein hanesan hakerek.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Sinál esklamasaun ida iha hahú forsa asaun, ba liña ida ne'ebé sei lee hanesan naran ka títulu:

```
!BANG. The door slams.
```

## Personajen no diálogu

Liña ida ho letra boot ho liña mamuk ida molok nia no testu iha ninia okos kedas mak naran personajen. Liña sira iha ninia okos mak diálogu, to'o liña mamuk tuir mai. Liña espasu rua mantein koalia la'o: liña mamuk ida iha ninia laran.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Eskrita la ho letra boot

Ebraiku, árabe, xinés no japonés la iha letra boot, tanba ne'e sira-nia naran lee tuir lian roteiru nia regra (konfigurasaun Lexington nian, `[Languages]`): naran ida iha roteiru nia lista personajen (tabu Personajen), naran ida ho parentétiku iha ninia okos kedas, ho lian nia estensaun ida (`张三（画外音）`), ka ida ne'ebé fila fali hanesan naran dala barak liu ida; iha árabe, Hekaya nia maneira, naran ida depois ninia `@` dahuluk. Formatu > Personajen iha liña ida ne'ebé regra la lee hanesan naran tau naran iha lista personajen (Dezfaz ida lori rua hotu fila); iha ficheiru Hekaya ida (`.hekaya`) nia hakerek `@`. Títulu sira bele tuir lian nia orden liafuan rasik mós (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), no tranzisaun sira ninia liafuan (`- قطع -`, `淡出`).

### Naran personajen forsadu

`@` ida iha hahú halo liña sai naran, maski ho letra ki'ik iha nia. Uza nia ba naran hanesan McBride, no ba eskrita la ho letra boot (ebraiku, árabe, xinés).

```
@McBRIDE
You're late.
```

### Estensaun

Saida mak tuir naran iha parénteze mak ninia estensaun: V.O., O.S., CONT'D no nune'e tuir mai.

```
ANNA (V.O.)
I left the next morning.
```

### Parentétiku

Liña ida iha parénteze iha koalia ida nia laran mak parentétiku.

```
TOM
(quietly)
Don't.
```

### Diálogu duplu

`^` ida depois naran daruak imprime koalia rua sorin ba sorin.

```
ANNA
Now!

TOM ^
Now!
```

Koalia ida no ninia tradusaun sorin ba sorin mak diálogu duplu ho naran hanesan iha sorin rua hotu:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

Par ne'e suru hanesan koalia ida (tabu Personajen, Detallu, Lee iha Meza, ne'ebé hatudu ninia naran dala ida), no naran ida marka `(TRANSLATION)` ka `(SUBTITLE)` hanesan la iha ninia rasik. Iha **Konfigurasaun Pájina** (PDF), **Koalia ida no ninia tradusaun: naran dala ida** imprime naran dala ida iha koluna rua nia leten, no **Diálogu duplu nia parentétiku fahe** imprime parentétiku ida sorin rua hotu iha iha klaran dala ida, liu koluna rua hotu. Naran dala ida mak roteiru nia hili rasik: PDF ida ne'ebé imprime ninia tradusaun sira iha naran ida nia okos (hanesan roteiru tradusidu balun halo) importa ho nia loke, no Konfigurasaun Pájina taka nia ba roteiru ne'e. .accolade ida mantein hili iha ninia info.json, ficheiru seluk ruma iha komputadór ne'e. Muda iha Konfigurasaun Pájina, nia mós padraun ba roteiru sira la ho hili rasik, ne'ebé mak konfigurasaun Lexington `DualNames`; parentétiku fahe mak Lexington nia `ParenMerge`, tanba ne'e komandu `lexington` imprime ho maneira hanesan, no importasaun PDF ida lee fali parentétiku fahe ida tuir konfigurasaun hanesan.

### Letra muzika

Liña ida ne'ebé hahú ho `~` mak letra muzika ida.

```
~Row, row, row your boat
~Gently down the stream
```

## Tranzisaun

Liña ida ho letra boot ne'ebé remata ho `TO:`, ho liña mamuk hale'u nia, mak tranzisaun. Tranzisaun seluk ruma presiza `>` ida iha hahú; Accolade aumenta nia bainhira Ita hanehan Enter depois FADE OUT. no hanesan ne'e.

```
CUT TO:

> FADE OUT.
```

## Testu iha klaran

Liña ida entre `>` no `<` iha klaran.

```
> THE END <
```

## Énfaze

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I no Ctrl+U tau marka sira hale'u seleksaun.

## Kebra pájina

Liña ida ho sinál `=` tolu ka barak liu hahú pájina foun ida.

```
===
```

## Nota

Testu entre parénteze kuadradu duplu mak nota ida. Nia nunka imprime. Nia bele tuur iha liña ida nia laran ka foti liña rasik.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade fó nota balun signifikadu rasik: kór no ligasaun fonte. Haree [Markasaun Accolade nian rasik](#accolades-own-markup).

## Boneyard

Testu entre `/*` no `*/` husik hela husi roteiru tomak: la imprime no la suru. Uza nia ba sena sira ne'ebé Ita ko'a maibé hakarak mantein.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Seksaun

Liña sira ne'ebé hahú ho `#` mak seksaun: aktu, sekuénsia, kapítulu. Sinál `#` barak liu halo nivel kle'an liu. Sira hatudu iha eskema no kartaun sira, nunka iha imprimi. [Estrutura](structure.md) hatudu oinsá planeia ho sira.

```
# ACT ONE

## The flood
```

## Sinopse

Liña ida ne'ebé hahú ho `=` mak sinopse ida. Dahuluk iha seksaun ka títulu sena ida nia okos mak títulu ne'e nian rasik; ida ne'ebé hamriik mesak dook liu iha okos mak beat ida ka momentu planeadu ida, liña rasik iha eskema no kartaun rasik (haree [Estrutura](structure.md)). La imprime.

```
= Anna decides to leave.
```

## Markasaun Accolade nian rasik

Buat hotu iha okos mak Fountain baibain: nota no boneyard. Aplikasaun Fountain seluk (Highland, Beat, Slugline, Fade In, ka editór Zed ho ninia estensaun Fountain) loke ficheiru no simplesmente la imprime nia. Accolade lee barak liu husi nia.

### Kór sena no seksaun

Nota kór ida iha títulu ka liña seksaun fó nia kór ne'e iha eskema, kartaun sira no, se Ita husu, esportasaun. Nia hakerek ho maneira Beat hakerek nia. Formatu > Kór Sena ka Seksaun… (Ctrl+Shift+L) tau nia tama.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

Kór ho naran mak red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange no brown. Kór hex hanesan `#ff8800` funsiona mós.

Nota seluk iha títulu ida, hanesan `[[London]]`, mak etiketa: diálogu Esporta bele imprime de'it sena sira ho etiketa ka kór ida.

### Ligasaun fonte

Bainhira Ita adapta istória ida, nota ida ne'ebé hahú ho `from:` liga sena ida ba fonte nia pasajen ne'ebé nia mai husi. Accolade hakerek forma Text Fragment browser sira nian: pasajen nia liafuan dahuluk, depois ninia liafuan ikus depois vírgula ida, uitoan husi ida-idak hanesan hetan pasajen ne'e no la seluk.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Ligasaun ida bele temi ficheiru ida iha oin, `[[from: story.md#:~:text=…]]`, no liafuan sira molok ka depois pasajen kedas, atu haketak pasajen rua hanesan malu. Forma tuan liu, pasajen nia liafuan dahuluk iha aspas, lee nafatin:

```
[[from: "She opened the door to the garden and…"]]
```

Adaptasaun > Atualiza Ligasaun Fonte hakerek fali ligasaun tuan sira ho forma foun. Barak liu iha [Adapta Istória Ida](adapting.md#links).

### Kuadru storyboard

Kuadru storyboard ida mak nota ida mesak iha ninia liña, iha liña ne'ebé nia hatudu nia okos, ho notasaun Storyboard Fountain (tanba ne'e programa seluk mantein nia):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

Imajen nia ficheiru iha roteiru nia sorin ka iha ninia pakote (iha pasta ne'ebé nota `[[dataPath: boards]]` ida temi, se roteiru iha ida); `duration` iha segundu; `continued` dehan kuadru kontinua husi ida molok. Iha editór kuadru ida mak chip ida — ninia miniatura no naran; kursór bá nia atu hatudu nota, toka ida hatudu imajen boot, chip imajen lakon ida iha kór avizu. **Formatu > Kuadru Storyboard…** (tabu Hakerek, butaun imajen) hili imajen ida, kopia nia ba pakote nia `assets/` (ka pasta `Name.assets/` ida iha roteiru nia sorin) no hakerek nota iha kursór nia liña nia okos. **Konfigurasaun Pájina > Imprime kuadru storyboard** (PDF, taka iha hahú) imprime sira iha sira-nia liña nia okos, pulgada rua aas, nunka fahe liu pájina.

Storyboard sira Storyboarder nian lee mós, nunka hakerek: nia numera kada títulu `#3-x2k9q#` no mantein sena ida nia storyboard sira iha `storyboards/Scene-3-…-x2k9q/` iha roteiru nia sorin. Títulu ida ho storyboard iha chip ida iha ninia númeru — storyboard dahuluk no hira; toka ida hatudu sira hotu ho sira-nia shot, tempu no testu.

### Númeru sena no xavi

Bainhira Ita xavi númeru sena (Produsaun > Xavi Númeru Sena), kada títulu lori ninia númeru, no bainhira roteiru emite ona, sena ida hakerek depois entre 10 no 11 hetan 10A (ka A11, hanesan Preferénsia > Produsaun dehan); molok emisaun dahuluk PDF hatudu letra no emisaun hakerek nia. Númeru mak etiketa: Accolade suru kontinua de'it husi númeru hanesan 10, 10A ka A11, no husik etiketa seluk ruma (`#I-1-A#`, `#PROLOGUE#`) loos hanesan nia iha.

### Sena omitidu

Produsaun > Omite Sena mantein sena ko'a ida nia númeru iha roteiru xavi ida. Títulu sai OMITTED, no sena bá boneyard ida iha ninia okos kedas, tanba ne'e Produsaun > Restaura Sena bele lori nia fila.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Kada sena omitidu mantein ninia títulu rasik iha testu. Imprime sira-nia fila ida hanesan liña ida ("12-14 OMITTED") mak konfigurasaun ida, hili iha Produsaun > Numera Fali Sena… no mantein iha bloku Produsaun.

### Bloku rohan

Iha roteiru nia rohan Accolade mantein to'o bloku boneyard lima. Ida-idak hahú ho `/*` no ninia naran iha liña dahuluk.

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

- **Production** mantein xavi númeru sena, revizaun atuál, xavi pájina no konfigurasaun imprimi OMITTED.
- **Adaptation** mantein pasajen sira ne'ebé Ita ko'a ho intensaun no saida mak Accolade aprende bainhira Ita adapta: naran, fatin, ligasaun hakat liu.
- **Characters** mak lista personajen (Haree > Personajen): naran ida iha liña ida nia hahú, ninia nota depois pontu-rua ida, no iha ninia okos, ho indentasaun, kampu sira `age:`, `look:`, `arc:`, `actor:` no `photo:` (foto elenku: **Hili Foto…** iha personajen nia pájina mantein imajen hamutuk ho roteiru, no lista Personajen hatudu nia iha naran nia sorin) no liña nota barak liu. Naran ida mesak mak personajen ida la ho buat ida hakerek seidauk. Naran sira mantein letra ne'ebé sira hakerek ho, tanba ne'e lista naran ho letra ki'ik funsiona mós; naran ida korresponde ninia entrada ho letra ruma.
- **Fix-Up** mantein regra sira Edita > Hadi'a Liña Hanesan Ne'e… aplika ba roteiru importadu ida, ida liña ida (`heading: Scene <number> - <text> → <text> #<number>#`), atu aplika fali depois re-importasaun ida ([Hadi'a Roteiru Importadu](fixing-imports.md)).
- **Source** mantein istória rasik, bainhira Ita hili Adaptasaun > Mantein Fonte iha Roteiru. Se lae fonte hela iha roteiru nia sorin ka iha pakote.
- **Notes** mantein nota la ordenadu sira: nota kona-ba roteiru tomak, la kesi ba fatin ida. Painel Nota (Haree > Nota) lista sira ikus, parágrafu ida kada ida; ninia butaun **La Ordenadu** aumenta ida.

Notes mai ikus beibeik. Accolade tau bloku Production, Adaptation, Characters ka Fix-Up foun ida iha roteiru nia kotuk kedas no bloku Source iha Notes nia oin kedas, no nia lee sira seluk ho orden ruma. Ita bele lee no edita bloku sira ho liman; liña sira ne'ebé Accolade la hatene mantein.

Aplikasaun seluk ignora bloku sira, maibé sira viaja hamutuk ho ficheiru. Atu entrega roteiru la ho sira, uza Ficheiru > Esporta Fountain Moos… (haree [Formatu Ficheiru](formats.md#clean-fountain)).

### Etiketa breakdown

Etiketa breakdown la hakerek iha roteiru. Accolade mantein sira iha ficheiru ida iha ninia sorin (iha pakote ida, ka iha ninia pasta dadus rasik), hetan fali husi sira-nia liafuan. Haree [Produsaun](production.md#breakdown).

## Edita Fountain iha fatin seluk

Roteiru Fountain ida mak testu moos, tanba ne'e editór ruma bele loke nia, no Accolade lee fali nia hanesan husik hela. Balun ne'ebé hatene Fountain:

- **Zed** — instala estensaun **Fountain** husi painel Estensaun Zed nian (nia iha rejistu ofisiál Zed nian; fonte iha [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) ba destake títulu, naran, diálogu, tranzisaun no nota sira.
- **Highland**, **Beat**, **Slugline**, **Fade In** — aplikasaun roteiru ne'ebé loke ficheiru .fountain.
- **[Porcupine](https://porcupine.oli.digital/)** — aplikasaun hakerek roteiru gratuitu iha browser; roteiru sira mak Fountain, rai iha browser nia armazenamentu lokál.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — estensaun Visual Studio Code ida ba hakerek Fountain, ho haree uluk no esportasaun.

Bloku Accolade nian rasik iha rohan viaja hamutuk ho ficheiru no aplikasaun seluk husik sira mesak. Atu entrega roteiru ida la ho sira, uza Ficheiru > Esporta Fountain Moos… (haree [Formatu Ficheiru](formats.md#clean-fountain)). Bainhira kópia ida edita iha fatin seluk fila fali, Ficheiru > Kombina Mudansa… lori tama saida mak muda (haree [Kombina Mudansa](merging.md)).
