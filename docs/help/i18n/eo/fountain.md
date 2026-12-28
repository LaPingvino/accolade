# Referenco de Fountain

Fountain estas simpla teksto kun kelkaj reguloj. La loko de linio kaj ĝiaj majuskloj diras, kio ĝi estas: malplena linio antaŭ majuskla linio faras rolulnomon, linio komenciĝanta per INT. faras scenokapon. Accolade kolorigas ĉiun elementon dum vi tajpas kaj presas ilin laŭ scenara aranĝo. La mallonga versio estas la resumfolio [Sintakso de Fountain](cheat-fountain.md).

Ĉiu ekzemplo sube estas peco de dosiero .fountain, precize kiel tajpita.

Accolade legas ĉi tiujn regulojn, kiel la specifo de Fountain ilin havas. Lexington, kiu presas la scenaron, legis kvar el ili pli loze antaŭe (versio 1.19): scenokapon aŭ rolulnomon rekte sub agolinio, iun ajn linion finiĝantan per TO: kiel transiron, linion de spacoj kiel finon de repliko. Scenaro skribita laŭ tiu legado tion diras, kiam ĝi malfermiĝas, unufoje: *Lasi kiel ĝi estis* aldonas la malplenajn liniojn kaj devigajn markojn, kiuj igas ĝin legiĝi kiel antaŭe (unu Malfari ilin reprenas), *Legi laŭ la nova maniero* ĝin lasas kiel ĝi estas, kaj *Kontroli ĉiun lokon* notas ĉiun lokon, kie la du legadoj diferencas, por decidi unu post alia: ĉiu fariĝas importnoto sur sia linio (unu Malfari ilin ĉiujn elprenas), tra kiuj la langeto **Revizio** paŝas kaj kiujn la panelo **Importnotoj** listigas („Malnova, pli loza legado — Transiro → Dialogo“), **Akcepti** legante la linion kiel antaŭe kaj **Konservi** kiel la specifo faras ([Legadoj en dubo](fixing-imports.md#readings-in-doubt-import-notes)).

## Titolpaĝo

La titolpaĝo estas aro de linioj `Key: value` ĉe la plej supro de la dosiero, antaŭ ĉio alia. Malplena linio ĝin finas. Valoro povas iri sur la linioj sub sia ŝlosilo, deŝovita.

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

Redakti > Titolpaĝo… (Ctrl+Shift+T) ĉi tiujn plenigas por vi.

## Scenokapoj

Linio, kiu komenciĝas per INT., EXT., INT./EXT., I/E aŭ EST., kun malplena linio antaŭ kaj post ĝi, estas scenokapo. Accolade ĝin skribas majuskle, kiam vi premas Enter.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Scenaroj en aliaj lingvoj havas proprajn vortojn: EN./EKST. en Esperanto, BIN./BUI. en la nederlanda, kaj tiel plu. La hinda venas tri manieroj: hinda (latina) por hinda skribita per latinaj literoj kun INT./EXT. de la angla Fountain (`hi-Latn`), hinda (devanagara) por scenokapoj skribitaj, kiel hindaj skriboj ilin skribas, `घर का आँगन/रात/बाहर`, kun INT./EXT. ankoraŭ legata (`hi-Deva`), kaj hinda (ambaŭ) por aŭ unu aŭ ambaŭ (`hi`). Redakti > Lingvo de la scenaro… ilin elektas, kaj dosiero nomita kiel `scene.eo.fountain` aŭ `scene.hi-Deva.fountain` diras sian propran lingvon (pakaĵo ĝin tenas ene; vidu [Dosierformatoj](formats.md#a-script-in-another-language)).

### Devigitaj scenokapoj

Punkto ĉe la komenco faras iun ajn linion scenokapo. Du punktoj ne: `...` restas ago.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Scennumeroj

Numero inter signoj `#` ĉe la fino de la scenokapo estas la numero de la sceno. Fountain permesas iun ajn etikedon, ne nur ciferojn.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Produktado > Ŝlosi scennumerojn ĉi tiujn skribas por ĉiu sceno. Vidu [Scennumeroj kaj ŝlosoj](#scene-numbers-and-locks) sube.

## Ago

Ĉiu paragrafo, kiu ne estas io alia, estas ago. Liniorompoj kaj malplenaj linioj estas konservataj kiel tajpitaj.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Krisigno ĉe la komenco devigas agon, por linio, kiu alie legiĝus kiel rolulnomo aŭ scenokapo:

```
!BANG. The door slams.
```

## Roluloj kaj dialogo

Majuskla linio kun malplena linio antaŭ ĝi kaj teksto rekte sub ĝi estas rolulnomo. La linioj sub ĝi estas la dialogo, ĝis la sekva malplena linio. Linio de du spacoj daŭrigas la replikon: malplena linio ene de ĝi.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Scenaroj sen majuskloj

La hebrea, araba, ĉina kaj japana ne havas majusklojn, do iliaj rolulnomoj estas legataj laŭ la reguloj de la lingvo de la scenaro (la agordo de Lexington, `[Languages]`): nomo en la rolullisto de la scenaro (la langeto Roluloj), nomo kun interkrampaĵo rekte sub ĝi, kun unu el la sufiksoj de la lingvo (`张三（画外音）`), aŭ unu, kiu revenas kiel nomo pli ol unufoje; en la araba, laŭ la maniero de Hekaya, nomo post sia unua `@`. Formato > Rolulo sur linio, kiun la reguloj ne legus kiel rolulnomon, metas la nomon en la rolulliston (unu Malfari ambaŭ reprenas); en dosiero de Hekaya (`.hekaya`) ĝi skribas `@`. Scenokapoj povas sekvi ankaŭ la proprajn vortordojn de la lingvo (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), kaj transiroj ĝiajn vortojn (`- قطع -`, `淡出`).

### Devigitaj rolulnomoj

`@` ĉe la komenco faras la linion rolulnomo, eĉ kun minusklaj literoj en ĝi. Uzu ĝin por nomoj kiel McBride, kaj por scenaroj sen majuskloj (hebrea, araba, ĉina).

```
@McBRIDE
You're late.
```

### Sufiksoj

Tio, kio sekvas la nomon en krampoj, estas ĝia sufikso: V.O., O.S., CONT'D kaj tiel plu.

```
ANNA (V.O.)
I left the next morning.
```

### Interkrampaĵoj

Linio en krampoj ene de repliko estas interkrampaĵo.

```
TOM
(quietly)
Don't.
```

### Duobla dialogo

`^` post la dua rolulnomo presas la du replikojn flank-al-flanke.

```
ANNA
Now!

TOM ^
Now!
```

Repliko kaj ĝia traduko flank-al-flanke estas duobla dialogo kun la sama nomo ambaŭflanke:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

La paro kalkuliĝas kiel unu repliko (la langeto Roluloj, Detaloj, la legado ĉe tablo, kiu ĝian nomon montras unufoje), kaj rolulnomo markita `(TRANSLATION)` aŭ `(SUBTITLE)` kiel neniu propra. En **Paĝagordo** (PDF), **Repliko kaj ĝia traduko: la nomo unufoje** presas la nomon unufoje super ambaŭ kolumnoj, kaj **La komuna interkrampaĵo de duobla dialogo** presas interkrampaĵon, kiun ambaŭ flankoj havas, meze unufoje, trans ambaŭ kolumnoj. La nomo unufoje estas la propra elekto de la scenaro: PDF, kiu presas siajn tradukojn sub unu nomo (kiel iuj tradukitaj scenaroj faras), estas importata kun ĝi ŝaltita, kaj Paĝagordo ĝin malŝaltas por tiu scenaro. Dosiero .accolade tenas la elekton en sia info.json, iu ajn alia dosiero sur ĉi tiu komputilo. Ŝanĝita en Paĝagordo, ĝi estas ankaŭ la defaŭlto por scenaroj sen propra elekto, kio estas la agordo `DualNames` de Lexington; la komuna interkrampaĵo estas `ParenMerge` de Lexington, do la komando `lexington` presas same, kaj importaĵo el PDF relegas komunan interkrampaĵon laŭ la sama agordo.

### Kantoteksto

Linio komenciĝanta per `~` estas kantolinio.

```
~Row, row, row your boat
~Gently down the stream
```

## Transiroj

Majuskla linio, kiu finiĝas per `TO:`, kun malplenaj linioj ĉirkaŭ ĝi, estas transiro. Ĉiu alia transiro bezonas `>` ĉe la komenco; Accolade ĝin aldonas, kiam vi premas Enter post FADE OUT. kaj similaj.

```
CUT TO:

> FADE OUT.
```

## Centrigita teksto

Linio inter `>` kaj `<` estas centrigita.

```
> THE END <
```

## Emfazo

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I kaj Ctrl+U metas la markojn ĉirkaŭ la elekto.

## Paĝrompoj

Linio de tri aŭ pli da signoj `=` komencas novan paĝon.

```
===
```

## Notoj

Teksto inter duoblaj rektaj krampoj estas noto. Ĝi neniam presiĝas. Ĝi povas sidi ene de linio aŭ preni proprajn liniojn.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade donas al iuj notoj propran signifon: kolorojn kaj fontajn ligilojn. Vidu [La propra markado de Accolade](#accolades-own-markup).

## Ostejo

Teksto inter `/*` kaj `*/` estas tute forlasita el la scenaro: ĝi ne presiĝas kaj ne kalkuliĝas. Uzu ĝin por scenoj, kiujn vi tranĉis, sed volas konservi.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Sekcioj

Linioj komenciĝantaj per `#` estas sekcioj: aktoj, sekvencoj, ĉapitroj. Pli da signoj `#` faras pli profundan nivelon. Ili montriĝas en la skemo kaj la kartoj, neniam en presado. [Strukturo](structure.md) montras, kiel plani per ili.

```
# ACT ONE

## The flood
```

## Sinopsoj

Linio komenciĝanta per `=` estas sinopso. La unua sub sekcio aŭ scenokapo estas la propra de tiu kapo; unu staranta sola pli sube estas takto aŭ planita momento, propra linio en la skemo kaj propra karto (vidu [Strukturo](structure.md)). Ne presata.

```
= Anna decides to leave.
```

## La propra markado de Accolade

Ĉio sube estas ordinara Fountain: notoj kaj ostejo. Aliaj aplikaĵoj de Fountain (Highland, Beat, Slugline, Fade In, aŭ la redaktilo Zed kun sia etendaĵo Fountain) malfermas la dosieron kaj simple ĝin ne presas. Accolade legas pli en ĝi.

### Koloroj de scenoj kaj sekcioj

Kolora noto sur linio de scenokapo aŭ sekcio donas al ĝi tiun koloron en la skemo, la kartoj kaj, se vi petas, la eksporto. Ĝi estas skribata, kiel Beat ĝin skribas. Formato > Koloro de sceno aŭ sekcio… (Ctrl+Shift+L) ĝin enmetas.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

La nomitaj koloroj estas red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange kaj brown. Deksesuma koloro kiel `#ff8800` ankaŭ funkcias.

Aliaj notoj sur scenokapo, kiel `[[London]]`, estas etikedoj: la dialogujo Eksporti povas presi nur la scenojn kun etikedo aŭ koloro.

### Fontaj ligiloj

Kiam vi adaptas rakonton, noto komenciĝanta per `from:` ligas scenon al la peco de la fonto, el kiu ĝi venas. Accolade skribas la formon Text Fragment de la retumiloj: la unuajn vortojn de la peco, poste ĝiajn lastajn vortojn post komo, tiom malmultajn el ĉiu, kiom trovas tiun pecon kaj neniun alian.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Ligilo povas nomi dosieron antaŭe, `[[from: story.md#:~:text=…]]`, kaj vortojn tuj antaŭ aŭ post la peco, por distingi du similajn pecojn. La pli malnova formo, la unuaj vortoj de la peco en citiloj, ankoraŭ legiĝas:

```
[[from: "She opened the door to the garden and…"]]
```

Adaptado > Ĝisdatigi fontajn ligilojn reskribas malnovajn ligilojn en la nova formo. Pli en [Adapti rakonton](adapting.md#links).

### Bildskemaj kadroj

Bildskema kadro estas noto sola sur sia linio, sub la linio, kiun ĝi montras, laŭ la notacio de Storyboard Fountain (por ke aliaj programoj ĝin konservu):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

La dosiero de la bildo estas apud la scenaro aŭ en ĝia pakaĵo (en la dosierujo, kiun noto `[[dataPath: boards]]` nomas, se la scenaro havas tian); `duration` estas en sekundoj; `continued` diras, ke la kadro daŭrigas la antaŭan. En la redaktilo kadro estas ĵetono — ĝia miniatura bildo kaj nomo; la kursoro eniras ĝin por montri la noton, tuŝeto montras la bildon grande, la ĵetono de mankanta bildo estas en la avertokoloro. **Formato > Bildskema kadro…** (langeto Verki, la bildobutono) elektas bildon, kopias ĝin en `assets/` de la pakaĵo (aŭ dosierujon `Name.assets/` apud la scenaro) kaj skribas la noton sub la linio de la kursoro. **Paĝagordo > Presi bildskemajn kadrojn** (PDF, malŝaltita komence) ilin presas sub iliaj linioj, du colojn altaj, neniam dividitaj trans paĝoj.

La bildoj de Storyboarder ankaŭ legiĝas, neniam skribiĝas: ĝi numeras ĉiun scenokapon `#3-x2k9q#` kaj tenas la bildojn de sceno en `storyboards/Scene-3-…-x2k9q/` apud la scenaro. Scenokapo kun bildoj havas ĵetonon sur sia numero — la unuan bildon kaj kiom; tuŝeto ilin ĉiujn montras kun iliaj kadroj, tempoj kaj teksto.

### Scennumeroj kaj ŝlosoj

Post kiam vi ŝlosas la scennumerojn (Produktado > Ŝlosi scennumerojn), ĉiu scenokapo portas sian numeron, kaj post kiam la scenaro estas eldonita, sceno skribita poste inter 10 kaj 11 ricevas 10A (aŭ A11, kiel Agordoj > Produktado diras); antaŭ la unua eldono la PDF montras la literon kaj la eldono ĝin skribas. Numeroj estas etikedoj: Accolade nur plukalkulas de numeroj kiel 10, 10A aŭ A11, kaj lasas iun ajn alian etikedon (`#I-1-A#`, `#PROLOGUE#`) precize kiel ĝi estas.

### Scenoj OMITTED

Produktado > Forlasi scenon konservas la numeron de tranĉita sceno en ŝlosita scenaro. La scenokapo fariĝas OMITTED, kaj la sceno iras en ostejon rekte sub ĝi, por ke Produktado > Restarigi scenon povu ĝin revenigi.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Ĉiu forlasita sceno konservas sian propran scenokapon en la teksto. Presi vicon el ili kiel unu linion („12-14 OMITTED“) estas agordo, elektita en Produktado > Renumeri scenojn… kaj konservata en la bloko Produktado.

### Finaj blokoj

Ĉe la fino de la scenaro Accolade tenas ĝis kvin ostejajn blokojn. Ĉiu komenciĝas per `/*` kaj sia nomo sur la unua linio.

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

- **Production** tenas la ŝloson de la scennumeroj, la nunan revizion, la paĝoŝloson kaj la presagordon por OMITTED.
- **Adaptation** tenas la pecojn, kiujn vi tranĉis intence, kaj tion, kion Accolade lernis dum vi adaptis: nomojn, lokojn, preterlasitajn ligilojn.
- **Characters** estas la rolullisto (Vidi > Roluloj): nomo ĉe la komenco de linio, ĝia noto post dupunkto, kaj sub ĝi, deŝovite, la kampoj `age:`, `look:`, `arc:`, `actor:` kaj `photo:` (la foto de la aktoro: **Elekti foton…** en la paĝo de la rolulo tenas la bildon kun la scenaro, kaj la listo Roluloj ĝin montras apud la nomo) kaj pliaj linioj de la noto. Nomo sola estas rolulo kun nenio ankoraŭ skribita. Nomoj konservas la majusklecon, en kiu ili estas skribitaj, do listo de nomoj per minusklaj literoj ankaŭ funkcias; rolulnomo kongruas kun sia ero en iu ajn majuskleco.
- **Fix-Up** tenas la regulojn, kiujn Redakti > Ripari liniojn similajn al ĉi tiu… aplikis al importita scenaro, po unu linio (`heading: Scene <number> - <text> → <text> #<number>#`), por apliki denove post reimportado ([Ripari importitan scenaron](fixing-imports.md)).
- **Source** tenas la rakonton mem, kiam vi elektas Adaptado > Teni fonton en la scenaro. Alie la fonto vivas apud la scenaro aŭ en la pakaĵo.
- **Notes** tenas la neordigitajn notojn: notojn pri la tuta scenaro, ne ligitajn al loko. La panelo Notoj (Vidi > Notoj) ilin listigas laste, po paragrafo; ĝia butono **Neordigitaj** aldonas unu.

Notes ĉiam venas laste. Accolade metas novan blokon Production, Adaptation, Characters aŭ Fix-Up rekte post la scenaro kaj la blokon Source tuj antaŭ Notes, kaj ĝi legas la aliajn en iu ajn ordo. Vi povas legi kaj redakti la blokojn permane; linioj, kiujn Accolade ne konas, estas konservataj.

Aliaj aplikaĵoj ignoras la blokojn, sed ili vojaĝas kun la dosiero. Por transdoni la scenaron sen ili, uzu Dosiero > Eksporti puran Fountain… (vidu [Dosierformatoj](formats.md#clean-fountain)).

### Disigaj etikedoj

Disigaj etikedoj ne estas skribataj en la scenaro. Accolade ilin tenas en dosiero apud ĝi (en pakaĵo, aŭ en sia propra datumdosierujo), retroveblaj laŭ iliaj vortoj. Vidu [Produktado](production.md#breakdown).

## Redakti Fountain aliloke

Scenaro en Fountain estas simpla teksto, do iu ajn redaktilo povas ĝin malfermi, kaj Accolade ĝin relegas, kiel ĝi estis lasita. Kelkaj, kiuj konas Fountain:

- **Zed** — instalu la etendaĵon **Fountain** el la panelo Etendaĵoj de Zed (ĝi estas en la oficiala registro de Zed; fonto ĉe [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) por reliefigo de scenokapoj, rolulnomoj, dialogo, transiroj kaj notoj.
- **Highland**, **Beat**, **Slugline**, **Fade In** — scenaraj aplikaĵoj, kiuj malfermas dosierojn .fountain.
- **[Porcupine](https://porcupine.oli.digital/)** — senpaga scenarverkada aplikaĵo en la retumilo; scenaroj estas Fountain, konservataj en la loka memoro de la retumilo.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — etendaĵo de Visual Studio Code por verki Fountain, kun antaŭvido kaj eksporto.

La propraj blokoj de Accolade ĉe la fino vojaĝas kun la dosiero kaj aliaj aplikaĵoj ilin lasas trankvilaj. Por transdoni scenaron sen ili, uzu Dosiero > Eksporti puran Fountain… (vidu [Dosierformatoj](formats.md#clean-fountain)). Kiam kopio redaktita aliloke revenas, Dosiero > Kunfandi ŝanĝojn… enportas tion, kio ŝanĝiĝis (vidu [Kunfandi ŝanĝojn](merging.md)).
