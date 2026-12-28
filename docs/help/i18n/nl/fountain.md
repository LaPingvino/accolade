# Fountain-referentie

Fountain is platte tekst met een paar regels. De plaats van een regel en haar hoofdletters zeggen wat ze is: een lege regel vóór een regel in hoofdletters maakt een personagenaam, een regel die begint met INT. maakt een scènekop. Accolade kleurt elk element terwijl je typt en drukt ze af in scenario-opmaak. De korte versie is het spiekbriefje [Fountain-syntaxis](cheat-fountain.md).

Elk voorbeeld hieronder is een stukje van een .fountain-bestand, precies zoals getypt.

Accolade leest deze regels zoals de Fountain-specificatie ze heeft. Lexington, dat het scenario afdrukt, las vier ervan vroeger ruimer (versie 1.19): een scènekop of een personagenaam direct onder een actieregel, elke regel die eindigt op TO: als overgang, een regel met spaties als het einde van een dialoogblok. Een scenario dat tegen die lezing is geschreven, zegt dat wanneer het opent, één keer: *Laten zoals het was* voegt de lege regels en geforceerde tekens toe die het laten lezen als vroeger (één keer Ongedaan maken neemt ze terug), *Op de nieuwe manier lezen* laat het zoals het is, en *Elke plek nalopen* noteert elke plek waar de twee lezingen verschillen, om één voor één te beslissen: elke wordt een importnotitie op haar regel (één keer Ongedaan maken neemt ze allemaal weg), waar het tabblad **Revisie** doorheen stapt en die het paneel **Importnotities** opsomt ("Oude, lossere lezing — Overgang → Dialoog"), waarbij **Overnemen** de regel leest als vroeger en **Bewaren** zoals de specificatie doet ([Lezingen in twijfel](fixing-imports.md#readings-in-doubt-import-notes)).

## Titelpagina

De titelpagina is een reeks `Key: value`-regels helemaal bovenaan het bestand, vóór al het andere. Een lege regel sluit hem af. Een waarde kan op de regels onder haar sleutel staan, ingesprongen.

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

Bewerken > Titelpagina… (Ctrl+Shift+T) vult deze voor je in.

## Scènekoppen

Een regel die begint met INT., EXT., INT./EXT., I/E of EST., met een lege regel ervoor en erna, is een scènekop. Accolade schrijft hem in hoofdletters wanneer je op Enter drukt.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Scenario's in andere talen hebben hun eigen woorden: EN./EKST. in het Esperanto, BIN./BUI. in het Nederlands, enzovoort. Hindi komt op drie manieren: Hindi (Latijns) voor Hindi geschreven in Latijnse letters met het INT./EXT. van het Engelse Fountain (`hi-Latn`), Hindi (Devanagari) voor koppen geschreven zoals Hindi-scenario's ze schrijven, `घर का आँगन/रात/बाहर`, waarbij INT./EXT. nog steeds wordt gelezen (`hi-Deva`), en Hindi (beide) voor een van beide of allebei (`hi`). Bewerken > Scenariotaal… kiest ze, en een bestand met een naam als `scene.eo.fountain` of `scene.hi-Deva.fountain` zegt zijn eigen taal (een bundel bewaart die erin; zie [Bestandsformaten](formats.md#a-script-in-another-language)).

### Geforceerde scènekoppen

Een punt aan het begin maakt van elke regel een kop. Twee punten doen dat niet: `...` blijft actie.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Scènenummers

Een nummer tussen `#`-tekens aan het eind van de kop is het nummer van de scène. Fountain staat elk label toe, niet alleen cijfers.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Productie > Scènenummers vergrendelen schrijft deze voor elke scène. Zie [Scènenummers en vergrendelingen](#scene-numbers-and-locks) hieronder.

## Actie

Elke alinea die niets anders is, is actie. Regeleinden en lege regels blijven zoals getypt.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Een uitroepteken aan het begin forceert actie, voor een regel die anders als personagenaam of kop zou lezen:

```
!BANG. The door slams.
```

## Personages en dialoog

Een regel in hoofdletters met een lege regel ervoor en tekst er direct onder is een personagenaam. De regels eronder zijn de dialoog, tot de volgende lege regel. Een regel met twee spaties houdt het dialoogblok gaande: een lege regel erin.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Scenario's zonder hoofdletters

Hebreeuws, Arabisch, Chinees en Japans hebben geen hoofdletters, dus hun personagenamen worden gelezen volgens de regels van de taal van het scenario (de configuratie van Lexington, `[Languages]`): een naam in de personagelijst van het scenario (het tabblad Personages), een naam met een regieaanwijzing er direct onder, met een van de toevoegingen van de taal (`张三（画外音）`), of een die meer dan eens als naam terugkomt; in het Arabisch, op de manier van Hekaya, een naam na zijn eerste `@`. Opmaak > Personage op een regel die de regels niet als personagenaam zouden lezen, zet de naam in de personagelijst (één keer Ongedaan maken neemt beide terug); in een Hekaya-bestand (`.hekaya`) schrijft het `@`. Koppen kunnen ook de eigen woordvolgordes van de taal volgen (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), en overgangen haar woorden (`- قطع -`, `淡出`).

### Geforceerde personagenamen

Een `@` aan het begin maakt van de regel een personagenaam, ook met kleine letters erin. Gebruik het voor namen als McBride, en voor scenario's zonder hoofdletters (Hebreeuws, Arabisch, Chinees).

```
@McBRIDE
You're late.
```

### Toevoegingen

Wat in haakjes op de naam volgt, is haar toevoeging: V.O., O.S., CONT'D enzovoort.

```
ANNA (V.O.)
I left the next morning.
```

### Regieaanwijzingen

Een regel in haakjes in een dialoogblok is een regieaanwijzing.

```
TOM
(quietly)
Don't.
```

### Dubbele dialoog

Een `^` na de tweede personagenaam drukt de twee dialoogblokken naast elkaar af.

```
ANNA
Now!

TOM ^
Now!
```

Een tekst en zijn vertaling naast elkaar zijn dubbele dialoog met dezelfde naam aan beide kanten:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

Het paar telt als één dialoogblok (het tabblad Personages, Details, de tafellezing, die zijn naam één keer toont), en een personagenaam gemarkeerd als `(TRANSLATION)` of `(SUBTITLE)` als geen van zichzelf. In **Pagina-instelling** (PDF) drukt **Een tekst en zijn vertaling (NAAM en NAAM ^): de naam één keer** de naam één keer af boven beide kolommen, en **Gedeelde regieaanwijzing van een dubbele dialoog** drukt een regieaanwijzing die beide kanten hebben één keer af in het midden, over beide kolommen. De naam één keer is de eigen keuze van het scenario: een pdf die zijn vertalingen onder één naam afdrukt (zoals sommige vertaalde scenario's doen) wordt daarmee aan geïmporteerd, en Pagina-instelling zet het uit voor dat scenario. Een .accolade bewaart de keuze in zijn info.json, elk ander bestand op deze computer. Veranderd in Pagina-instelling is het ook de standaard voor scenario's zonder eigen keuze, wat de instelling `DualNames` van Lexington is; de gedeelde regieaanwijzing is `ParenMerge` van Lexington, dus de opdracht `lexington` drukt op dezelfde manier af, en een pdf-import leest een gedeelde regieaanwijzing terug volgens dezelfde instelling.

### Songtekst

Een regel die begint met `~` is een songtekstregel.

```
~Row, row, row your boat
~Gently down the stream
```

## Overgangen

Een regel in hoofdletters die eindigt op `TO:`, met lege regels eromheen, is een overgang. Elke andere overgang heeft een `>` aan het begin nodig; Accolade voegt dat toe wanneer je op Enter drukt na FADE OUT. en dergelijke.

```
CUT TO:

> FADE OUT.
```

## Gecentreerde tekst

Een regel tussen `>` en `<` is gecentreerd.

```
> THE END <
```

## Nadruk

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I en Ctrl+U zetten de tekens om de selectie.

## Pagina-einden

Een regel met drie of meer `=`-tekens begint een nieuwe pagina.

```
===
```

## Notities

Tekst tussen dubbele vierkante haakjes is een notitie. Hij wordt nooit afgedrukt. Hij kan in een regel zitten of regels van zichzelf nemen.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade geeft sommige notities een eigen betekenis: kleuren en bronkoppelingen. Zie [Accolades eigen opmaak](#accolades-own-markup).

## Boneyard

Tekst tussen `/*` en `*/` wordt helemaal uit het scenario gelaten: hij wordt niet afgedrukt en niet meegeteld. Gebruik het voor scènes die je schrapt maar wilt bewaren.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Secties

Regels die beginnen met `#` zijn secties: bedrijven, sequenties, hoofdstukken. Meer `#`-tekens maken een dieper niveau. Ze verschijnen in het overzicht en de kaarten, nooit in druk. [Structuur](structure.md) laat zien hoe je ermee plant.

```
# ACT ONE

## The flood
```

## Synopsissen

Een regel die begint met `=` is een synopsis. De eerste onder een sectie- of scènekop is die van die kop zelf; een die verderop op zichzelf staat, is een beat of een gepland moment, een eigen regel in het overzicht en een eigen kaart (zie [Structuur](structure.md)). Niet afgedrukt.

```
= Anna decides to leave.
```

## Accolades eigen opmaak

Alles hieronder is gewoon Fountain: notities en boneyard. Andere Fountain-apps (Highland, Beat, Slugline, Fade In, of de editor Zed met zijn Fountain-extensie) openen het bestand en drukken het eenvoudigweg niet af. Accolade leest er meer in.

### Kleuren van scènes en secties

Een kleurnotitie op een kop- of sectieregel geeft hem die kleur in het overzicht, de kaarten en, als je erom vraagt, de export. Hij wordt geschreven zoals Beat hem schrijft. Opmaak > Kleur van scène of sectie… (Ctrl+Shift+L) zet hem erin.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

De benoemde kleuren zijn red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange en brown. Een hexkleur zoals `#ff8800` werkt ook.

Andere notities op een kop, zoals `[[London]]`, zijn tags: het exportvenster kan alleen de scènes met een tag of een kleur afdrukken.

### Bronkoppelingen

Wanneer je een verhaal adapteert, koppelt een notitie die begint met `from:` een scène aan de passage van de bron waar ze vandaan komt. Accolade schrijft de Text Fragment-vorm van de browsers: de eerste woorden van de passage, dan haar laatste woorden na een komma, zo weinig van elk als die passage en geen andere vinden.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Een koppeling kan vooraan een bestand noemen, `[[from: story.md#:~:text=…]]`, en woorden net vóór of na de passage, om twee gelijke passages uit elkaar te houden. De oudere vorm, de eerste woorden van de passage tussen aanhalingstekens, wordt nog steeds gelezen:

```
[[from: "She opened the door to the garden and…"]]
```

Adaptatie > Bronkoppelingen bijwerken herschrijft oude koppelingen in de nieuwe vorm. Meer in [Een verhaal adapteren](adapting.md#links).

### Storyboardframes

Een storyboardframe is een notitie alleen op haar regel, onder de regel die ze toont, in de notatie van Storyboard Fountain (zodat andere programma's hem bewaren):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

Het bestand van de afbeelding staat naast het scenario of in zijn bundel (in de map die een `[[dataPath: boards]]`-notitie noemt, als het scenario er een heeft); `duration` is in seconden; `continued` zegt dat het frame doorgaat vanaf het vorige. In de editor is een frame een chip — zijn miniatuur en naam; de cursor gaat erin om de notitie te tonen, tikken toont de afbeelding groot, de chip van een ontbrekende afbeelding heeft de waarschuwingskleur. **Opmaak > Storyboardframe…** (tabblad Schrijven, de afbeeldingsknop) kiest een afbeelding, kopieert hem naar de `assets/` van de bundel (of een map `Name.assets/` naast het scenario) en schrijft de notitie onder de regel van de cursor. **Pagina-instelling > Storyboardframes afdrukken** (PDF, eerst uit) drukt ze af onder hun regels, twee inch hoog, nooit gesplitst over pagina's.

De boards van Storyboarder worden ook gelezen, nooit geschreven: het nummert elke kop `#3-x2k9q#` en bewaart de boards van een scène in `storyboards/Scene-3-…-x2k9q/` naast het scenario. Een kop met boards heeft een chip op zijn nummer — het eerste board en hoeveel; tikken toont ze allemaal met hun shots, tijden en tekst.

### Scènenummers en vergrendelingen

Zodra je de scènenummers vergrendelt (Productie > Scènenummers vergrendelen), draagt elke kop zijn nummer, en zodra het scenario is uitgegeven, krijgt een scène die later tussen 10 en 11 wordt geschreven 10A (of A11, zoals Voorkeuren > Productie zegt); vóór de eerste uitgave toont de pdf de letter en schrijft de uitgave hem. Nummers zijn labels: Accolade telt alleen verder vanaf nummers als 10, 10A of A11, en laat elk ander label (`#I-1-A#`, `#PROLOGUE#`) precies zoals het is.

### Vervallen scènes

Productie > Scène laten vervallen bewaart het nummer van een geschrapte scène in een vergrendeld scenario. De kop wordt OMITTED, en de scène gaat in een boneyard er direct onder, zodat Productie > Scène terugzetten hem kan terughalen.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Elke vervallen scène bewaart haar eigen kop in de tekst. Een reeks ervan als één regel afdrukken ("12-14 OMITTED") is een instelling, gekozen in Productie > Scènes opnieuw nummeren… en bewaard in het Productie-blok.

### Eindblokken

Aan het eind van het scenario bewaart Accolade tot vijf boneyardblokken. Elk begint met `/*` en zijn naam op de eerste regel.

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

- **Production** bevat de vergrendeling van de scènenummers, de huidige revisie, de paginavergrendeling en de instelling voor het afdrukken van OMITTED.
- **Adaptation** bevat de passages die je bewust hebt geschrapt en wat Accolade heeft geleerd terwijl je adapteerde: namen, plaatsen, overgeslagen koppelingen.
- **Characters** is de personagelijst (Beeld > Personages): een naam aan het begin van een regel, zijn notitie na een dubbele punt, en eronder, ingesprongen, de velden `age:`, `look:`, `arc:`, `actor:` en `photo:` (de castfoto: **Foto kiezen…** in de pagina van het personage bewaart de afbeelding bij het scenario, en de lijst Personages toont hem naast de naam) en meer regels van de notitie. Een naam alleen is een personage waar nog niets over geschreven is. Namen houden de hoofdletters waarmee ze geschreven zijn, dus een lijst met namen in kleine letters werkt ook; een personagenaam past bij haar vermelding in elke schrijfwijze.
- **Fix-Up** bevat de regels die Bewerken > Regels zoals deze herstellen… heeft toegepast op een geïmporteerd scenario, één per regel (`heading: Scene <number> - <text> → <text> #<number>#`), om opnieuw toe te passen na een herimport ([Een geïmporteerd scenario herstellen](fixing-imports.md)).
- **Source** bevat het verhaal zelf, wanneer je Adaptatie > Bron in het scenario bewaren kiest. Anders leeft de bron naast het scenario of in de bundel.
- **Notes** bevat de ongesorteerde notities: notities over het hele scenario, niet aan een plek gebonden. Het paneel Notities (Beeld > Notities) somt ze als laatste op, elk een alinea; zijn knop **Ongesorteerd** voegt er een toe.

Notes komt altijd als laatste. Accolade zet een nieuw Production-, Adaptation-, Characters- of Fix-Up-blok direct na het scenario en het Source-blok net vóór Notes, en leest de andere in elke volgorde. Je kunt de blokken met de hand lezen en bewerken; regels die Accolade niet kent, worden bewaard.

Andere apps negeren de blokken, maar ze reizen met het bestand mee. Om het scenario zonder ze over te dragen, gebruik je Bestand > Schone Fountain exporteren… (zie [Bestandsformaten](formats.md#clean-fountain)).

### Breakdowntags

Breakdowntags worden niet in het scenario geschreven. Accolade bewaart ze in een bestand ernaast (in een bundel, of in zijn eigen gegevensmap), teruggevonden aan hun woorden. Zie [Productie](production.md#breakdown).

## Fountain elders bewerken

Een Fountain-scenario is platte tekst, dus elke editor kan het openen, en Accolade leest het terug zoals het is achtergelaten. Enkele die Fountain kennen:

- **Zed** — installeer de extensie **Fountain** uit het extensiepaneel van Zed (hij staat in het officiële register van Zed; bron op [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) voor markering van koppen, personagenamen, dialoog, overgangen en notities.
- **Highland**, **Beat**, **Slugline**, **Fade In** — scenario-apps die .fountain-bestanden openen.
- **[Porcupine](https://porcupine.oli.digital/)** — een gratis scenario-app in de browser; scenario's zijn Fountain, bewaard in de lokale opslag van de browser.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — een extensie voor Visual Studio Code om Fountain te schrijven, met voorbeeld en export.

Accolades eigen blokken aan het eind reizen met het bestand mee en andere apps laten ze met rust. Om een scenario zonder ze over te dragen, gebruik je Bestand > Schone Fountain exporteren… (zie [Bestandsformaten](formats.md#clean-fountain)). Wanneer een elders bewerkte kopie terugkomt, haalt Bestand > Wijzigingen samenvoegen… binnen wat er is veranderd (zie [Wijzigingen samenvoegen](merging.md)).
