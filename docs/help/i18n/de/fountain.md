# Fountain-Referenz

Fountain ist Klartext mit ein paar Regeln. Der Platz einer Zeile und ihre Großbuchstaben sagen, was sie ist: Eine Leerzeile vor einer Zeile in Großbuchstaben macht sie zum Figurennamen, eine Zeile, die mit INT. beginnt, zur Szenenüberschrift. Accolade färbt jedes Element beim Tippen ein und druckt es im Drehbuchlayout. Die Kurzfassung ist der Spickzettel [Fountain-Syntax](cheat-fountain.md).

Jedes Beispiel unten ist ein Stück einer .fountain-Datei, genau so getippt.

Accolade liest diese Regeln so, wie die Fountain-Spezifikation sie hat. Lexington, das das Drehbuch druckt, las vier davon früher lockerer (Version 1.19): eine Szenenüberschrift oder einen Figurennamen direkt unter einer Zeile Szenenbeschreibung, jede Zeile, die auf TO: endet, als Übergang, eine Zeile aus Leerzeichen als Ende einer Rede. Ein Drehbuch, das gegen diese Lesart geschrieben wurde, sagt das beim Öffnen, einmal: *So lassen, wie es war* fügt die Leerzeilen und Erzwingungszeichen hinzu, die es wie früher lesen lassen (ein Rückgängig nimmt sie zurück), *Neu lesen* lässt es, wie es ist, und *Jede Stelle prüfen* vermerkt jede Stelle, an der sich die beiden Lesarten unterscheiden, um sie eine nach der anderen zu klären: Jede wird zu einer Importnotiz an ihrer Zeile (ein Rückgängig nimmt sie alle heraus), die der Tab **Überarbeitung** durchgeht und der Bereich **Importnotizen** auflistet („Alte, lockerere Lesart — Übergang → Dialog“), wobei **Übernehmen** die Zeile wie früher liest und **Behalten** so, wie die Spezifikation es tut ([Zweifelhafte Lesarten](fixing-imports.md#readings-in-doubt-import-notes)).

## Titelseite

Die Titelseite ist eine Reihe von `Key: value`-Zeilen ganz oben in der Datei, vor allem anderen. Eine Leerzeile beendet sie. Ein Wert kann auf den Zeilen unter seinem Schlüssel stehen, eingerückt.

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

Bearbeiten > Titelseite… (Ctrl+Shift+T) füllt diese für dich aus.

## Szenenüberschriften

Eine Zeile, die mit INT., EXT., INT./EXT., I/E oder EST. beginnt, mit einer Leerzeile davor und danach, ist eine Szenenüberschrift. Accolade schreibt sie in Großbuchstaben, wenn du Enter drückst.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Drehbücher in anderen Sprachen haben ihre eigenen Wörter: EN./EKST. auf Esperanto, BIN./BUI. auf Niederländisch und so weiter. Hindi kommt auf drei Arten: Hindi (Latein) für Hindi in lateinischen Buchstaben mit INT./EXT. des englischen Fountain (`hi-Latn`), Hindi (Devanagari) für Überschriften, wie Hindi-Schriften sie schreiben, `घर का आँगन/रात/बाहर`, wobei INT./EXT. weiter gelesen werden (`hi-Deva`), und Hindi (beide) für das eine oder das andere oder beides (`hi`). Bearbeiten > Drehbuchsprache… wählt sie, und eine Datei mit einem Namen wie `scene.eo.fountain` oder `scene.hi-Deva.fountain` sagt ihre eigene Sprache (ein Bundle behält sie im Inneren; siehe [Dateiformate](formats.md#a-script-in-another-language)).

### Erzwungene Szenenüberschriften

Ein Punkt am Anfang macht jede Zeile zur Überschrift. Zwei Punkte tun es nicht: `...` bleibt Szenenbeschreibung.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Szenennummern

Eine Nummer zwischen `#`-Zeichen am Ende der Überschrift ist die Nummer der Szene. Fountain erlaubt jede Bezeichnung, nicht nur Ziffern.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Produktion > Szenennummern sperren schreibt diese für jede Szene. Siehe [Szenennummern und Sperren](#scene-numbers-and-locks) unten.

## Szenenbeschreibung

Jeder Absatz, der nichts anderes ist, ist Szenenbeschreibung. Zeilenumbrüche und Leerzeilen bleiben, wie getippt.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Ein Ausrufezeichen am Anfang erzwingt Szenenbeschreibung, für eine Zeile, die sich sonst als Figurenname oder Überschrift lesen würde:

```
!BANG. The door slams.
```

## Figuren und Dialog

Eine Zeile in Großbuchstaben mit einer Leerzeile davor und Text direkt darunter ist ein Figurenname. Die Zeilen darunter sind der Dialog, bis zur nächsten Leerzeile. Eine Zeile aus zwei Leerzeichen hält die Rede am Laufen: eine Leerzeile in ihr.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Drehbücher ohne Großbuchstaben

Hebräisch, Arabisch, Chinesisch und Japanisch haben keine Großbuchstaben, also werden ihre Figurennamen nach den Regeln der Sprache des Drehbuchs gelesen (Lexingtons Konfiguration, `[Languages]`): ein Name in der Figurenliste des Drehbuchs (der Tab Figuren), ein Name mit einer Regieanweisung direkt darunter, mit einer der Erweiterungen der Sprache (`张三（画外音）`) oder einer, der mehr als einmal als Name wiederkommt; auf Arabisch, auf Hekayas Art, ein Name nach seinem ersten `@`. Format > Figur auf einer Zeile, die die Regeln nicht als Figurennamen lesen würden, setzt den Namen in die Figurenliste (ein Rückgängig nimmt beides zurück); in einer Hekaya-Datei (`.hekaya`) schreibt es `@`. Überschriften können auch den eigenen Wortstellungen der Sprache folgen (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`) und Übergänge ihren Wörtern (`- قطع -`, `淡出`).

### Erzwungene Figurennamen

Ein `@` am Anfang macht die Zeile zum Figurennamen, auch mit Kleinbuchstaben darin. Benutz es für Namen wie McBride und für Drehbücher ohne Großbuchstaben (Hebräisch, Arabisch, Chinesisch).

```
@McBRIDE
You're late.
```

### Erweiterungen

Was in Klammern auf den Namen folgt, ist seine Erweiterung: V.O., O.S., CONT'D und so weiter.

```
ANNA (V.O.)
I left the next morning.
```

### Regieanweisungen

Eine Zeile in Klammern innerhalb einer Rede ist eine Regieanweisung.

```
TOM
(quietly)
Don't.
```

### Doppeldialog

Ein `^` nach dem zweiten Figurennamen druckt die beiden Reden nebeneinander.

```
ANNA
Now!

TOM ^
Now!
```

Eine Rede und ihre Übersetzung nebeneinander sind Doppeldialog mit demselben Namen auf beiden Seiten:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

Das Paar zählt als eine Rede (der Tab Figuren, Details, die Leseprobe, die ihren Namen einmal zeigt) und ein Figurenname mit `(TRANSLATION)` oder `(SUBTITLE)` als keine eigene. In **Seiteneinrichtung** (PDF) druckt **Eine Replik und ihre Übersetzung (NAME und NAME ^): der Name einmal** den Namen einmal über beide Spalten, und **Gemeinsame Regieanweisung im Doppeldialog:** druckt eine Regieanweisung, die beide Seiten haben, einmal in der Mitte, über beide Spalten hinweg. Der Name einmal ist die eigene Wahl des Drehbuchs: Ein PDF, das seine Übersetzungen unter einem Namen druckt (wie manche übersetzten Drehbücher es tun), wird damit eingeschaltet importiert, und Seiteneinrichtung schaltet es für dieses Drehbuch aus. Eine .accolade behält die Wahl in ihrer info.json, jede andere Datei auf diesem Computer. In Seiteneinrichtung geändert, ist sie auch der Standard für Drehbücher ohne eigene Wahl, was Lexingtons Einstellung `DualNames` ist; die gemeinsame Regieanweisung ist Lexingtons `ParenMerge`, also druckt der Befehl `lexington` auf dieselbe Art, und ein PDF-Import liest eine gemeinsame Regieanweisung nach derselben Einstellung zurück.

### Liedtext

Eine Zeile, die mit `~` beginnt, ist Liedtext.

```
~Row, row, row your boat
~Gently down the stream
```

## Übergänge

Eine Zeile in Großbuchstaben, die auf `TO:` endet, mit Leerzeilen um sie herum, ist ein Übergang. Jeder andere Übergang braucht ein `>` am Anfang; Accolade fügt es hinzu, wenn du nach FADE OUT. und dergleichen Enter drückst.

```
CUT TO:

> FADE OUT.
```

## Zentrierter Text

Eine Zeile zwischen `>` und `<` ist zentriert.

```
> THE END <
```

## Hervorhebung

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I und Ctrl+U setzen die Zeichen um die Auswahl.

## Seitenumbrüche

Eine Zeile aus drei oder mehr `=`-Zeichen beginnt eine neue Seite.

```
===
```

## Notizen

Text zwischen doppelten eckigen Klammern ist eine Notiz. Sie wird nie gedruckt. Sie kann in einer Zeile sitzen oder eigene Zeilen einnehmen.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade gibt manchen Notizen eine eigene Bedeutung: Farben und Vorlagen-Verknüpfungen. Siehe [Accolades eigene Auszeichnung](#accolades-own-markup).

## Boneyard

Text zwischen `/*` und `*/` wird ganz aus dem Drehbuch weggelassen: Er wird nicht gedruckt und nicht gezählt. Benutz ihn für Szenen, die du gestrichen hast, aber behalten willst.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Abschnitte

Zeilen, die mit `#` beginnen, sind Abschnitte: Akte, Sequenzen, Kapitel. Mehr `#`-Zeichen machen eine tiefere Ebene. Sie zeigen sich in der Gliederung und den Karten, nie im Druck. [Struktur](structure.md) zeigt, wie man mit ihnen plant.

```
# ACT ONE

## The flood
```

## Synopsen

Eine Zeile, die mit `=` beginnt, ist eine Synopsis. Die erste unter einem Abschnitt oder einer Szenenüberschrift ist die eigene dieser Überschrift; eine, die weiter unten allein steht, ist ein Beat oder ein geplanter Moment, eine eigene Zeile in der Gliederung und eine eigene Karte (siehe [Struktur](structure.md)). Nicht gedruckt.

```
= Anna decides to leave.
```

## Accolades eigene Auszeichnung

Alles unten ist gewöhnliches Fountain: Notizen und Boneyard. Andere Fountain-Programme (Highland, Beat, Slugline, Fade In oder der Editor Zed mit seiner Fountain-Erweiterung) öffnen die Datei und drucken es einfach nicht. Accolade liest mehr hinein.

### Szenen- und Abschnittsfarben

Eine Farbnotiz an einer Überschriften- oder Abschnittszeile gibt ihr diese Farbe in der Gliederung, den Karten und, wenn du darum bittest, im Export. Sie wird so geschrieben, wie Beat sie schreibt. Format > Farbe der Szene oder des Abschnitts… (Ctrl+Shift+L) setzt sie ein.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

Die benannten Farben sind red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange und brown. Eine Hexfarbe wie `#ff8800` geht auch.

Andere Notizen an einer Überschrift, wie `[[London]]`, sind Tags: Der Exportdialog kann nur die Szenen mit einem Tag oder einer Farbe drucken.

### Vorlagen-Verknüpfungen

Wenn du eine Geschichte adaptierst, verknüpft eine Notiz, die mit `from:` beginnt, eine Szene mit der Passage der Vorlage, aus der sie kommt. Accolade schreibt die Text-Fragment-Form der Browser: die ersten Wörter der Passage, dann ihre letzten Wörter nach einem Komma, so wenige von jedem, wie diese Passage und keine andere finden.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Eine Verknüpfung kann vorne eine Datei nennen, `[[from: story.md#:~:text=…]]`, und Wörter direkt vor oder nach der Passage, um zwei ähnliche Passagen auseinanderzuhalten. Die ältere Form, die ersten Wörter der Passage in Anführungszeichen, wird weiter gelesen:

```
[[from: "She opened the door to the garden and…"]]
```

Adaption > Vorlagen-Verknüpfungen aktualisieren schreibt alte Verknüpfungen in der neuen Form neu. Mehr in [Eine Geschichte adaptieren](adapting.md#links).

### Storyboard-Bilder

Ein Storyboard-Bild ist eine Notiz allein auf ihrer Zeile, unter der Zeile, die sie zeigt, in Storyboard Fountains Schreibweise (damit andere Programme sie behalten):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

Die Datei des Bilds liegt neben dem Drehbuch oder in seinem Bundle (in dem Ordner, den eine `[[dataPath: boards]]`-Notiz nennt, wenn das Drehbuch eine hat); `duration` ist in Sekunden; `continued` sagt, dass das Bild von dem davor weitergeht. Im Editor ist ein Bild ein Chip — sein Vorschaubild und Name; der Cursor geht hinein, um die Notiz zu zeigen, ein Tippen zeigt das Bild groß, der Chip eines fehlenden Bilds ist in der Warnfarbe. **Format > Storyboard-Bild…** (Tab Schreiben, der Bild-Button) wählt ein Bild, kopiert es in das `assets/` des Bundles (oder einen `Name.assets/`-Ordner neben dem Drehbuch) und schreibt die Notiz unter die Zeile des Cursors. **Seiteneinrichtung > Storyboard-Bilder drucken** (PDF, zuerst aus) druckt sie unter ihren Zeilen, zwei Zoll hoch, nie über Seiten geteilt.

Storyboarders Boards werden auch gelesen, nie geschrieben: Es nummeriert jede Überschrift `#3-x2k9q#` und behält die Boards einer Szene in `storyboards/Scene-3-…-x2k9q/` neben dem Drehbuch. Eine Überschrift mit Boards hat einen Chip an ihrer Nummer — das erste Board und wie viele; ein Tippen zeigt sie alle mit ihren Einstellungen, Zeiten und Text.

### Szenennummern und Sperren

Sobald du die Szenennummern sperrst (Produktion > Szenennummern sperren), trägt jede Überschrift ihre Nummer, und sobald das Drehbuch herausgegeben ist, bekommt eine später zwischen 10 und 11 geschriebene Szene 10A (oder A11, wie Einstellungen > Produktion sagt); vor der ersten Herausgabe zeigt das PDF den Buchstaben, und die Herausgabe schreibt ihn. Nummern sind Bezeichnungen: Accolade zählt nur von Nummern wie 10, 10A oder A11 weiter und lässt jede andere Bezeichnung (`#I-1-A#`, `#PROLOGUE#`) genau, wie sie ist.

### OMITTED-Szenen

Produktion > Szene entfallen lassen behält die Nummer einer gestrichenen Szene in einem gesperrten Drehbuch. Die Überschrift wird OMITTED, und die Szene geht in einen Boneyard direkt darunter, damit Produktion > Szene wiederherstellen sie zurückbringen kann.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Jede entfallene Szene behält ihre eigene Überschrift im Text. Eine Reihe von ihnen als eine Zeile zu drucken („12-14 OMITTED“) ist eine Einstellung, gewählt in Produktion > Szenen neu nummerieren… und im Produktionsblock aufbewahrt.

### Endblöcke

Am Ende des Drehbuchs behält Accolade bis zu fünf Boneyard-Blöcke. Jeder beginnt mit `/*` und seinem Namen auf der ersten Zeile.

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

- **Production** hält die Sperre der Szenennummern, die aktuelle Revision, die Seitensperre und die Druckeinstellung für OMITTED.
- **Adaptation** hält die Passagen, die du absichtlich gestrichen hast, und was Accolade beim Adaptieren gelernt hat: Namen, Orte, übersprungene Verknüpfungen.
- **Characters** ist die Figurenliste (Ansicht > Figuren): ein Name am Anfang einer Zeile, seine Notiz nach einem Doppelpunkt und darunter, eingerückt, die Felder `age:`, `look:`, `arc:`, `actor:` und `photo:` (das Besetzungsfoto: **Foto wählen…** auf der Seite der Figur behält das Bild beim Drehbuch, und die Figurenliste zeigt es neben dem Namen) und mehr Zeilen der Notiz. Ein Name allein ist eine Figur, zu der noch nichts geschrieben ist. Namen behalten die Schreibweise, in der sie geschrieben sind, also geht auch eine Liste von Namen in Kleinbuchstaben; ein Figurenname passt in jeder Schreibweise zu seinem Eintrag.
- **Fix-Up** hält die Regeln, die Bearbeiten > Zeilen wie diese korrigieren… auf ein importiertes Drehbuch angewendet hat, eine pro Zeile (`heading: Scene <number> - <text> → <text> #<number>#`), um sie nach einem erneuten Import wieder anzuwenden ([Ein importiertes Drehbuch bereinigen](fixing-imports.md)).
- **Source** hält die Geschichte selbst, wenn du Adaption > Vorlage im Drehbuch behalten wählst. Sonst lebt die Vorlage neben dem Drehbuch oder im Bundle.
- **Notes** hält die unsortierten Notizen: Notizen über das ganze Drehbuch, nicht an einen Ort gebunden. Der Bereich Notizen (Ansicht > Notizen) listet sie zuletzt auf, einen Absatz je Notiz; sein Button **Unsortiert** fügt eine hinzu.

Notes kommt immer zuletzt. Accolade setzt einen neuen Production-, Adaptation-, Characters- oder Fix-Up-Block direkt hinter das Drehbuch und den Source-Block direkt vor Notes, und es liest die anderen in jeder Reihenfolge. Du kannst die Blöcke von Hand lesen und bearbeiten; Zeilen, die Accolade nicht kennt, bleiben erhalten.

Andere Programme ignorieren die Blöcke, aber sie reisen mit der Datei. Um das Drehbuch ohne sie weiterzugeben, benutz Datei > Sauberes Fountain exportieren… (siehe [Dateiformate](formats.md#clean-fountain)).

### Auszugstags

Auszugstags werden nicht ins Drehbuch geschrieben. Accolade behält sie in einer Datei daneben (in einem Bundle oder in seinem eigenen Datenordner), wiedergefunden an ihren Wörtern. Siehe [Produktion](production.md#breakdown).

## Fountain anderswo bearbeiten

Ein Fountain-Drehbuch ist Klartext, also kann jeder Editor es öffnen, und Accolade liest es zurück, wie es hinterlassen wurde. Einige, die Fountain kennen:

- **Zed** — installier die **Fountain**-Erweiterung aus Zeds Erweiterungsbereich (sie ist in Zeds offiziellem Verzeichnis; Quelle unter [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) für die Hervorhebung von Überschriften, Figurennamen, Dialog, Übergängen und Notizen.
- **Highland**, **Beat**, **Slugline**, **Fade In** — Drehbuchprogramme, die .fountain-Dateien öffnen.
- **[Porcupine](https://porcupine.oli.digital/)** — ein kostenloses Drehbuchprogramm im Browser; Drehbücher sind Fountain, aufbewahrt im lokalen Speicher des Browsers.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — eine Visual-Studio-Code-Erweiterung zum Fountain-Schreiben, mit Vorschau und Export.

Accolades eigene Blöcke am Ende reisen mit der Datei, und andere Programme lassen sie in Ruhe. Um ein Drehbuch ohne sie weiterzugeben, benutz Datei > Sauberes Fountain exportieren… (siehe [Dateiformate](formats.md#clean-fountain)). Wenn eine anderswo bearbeitete Kopie zurückkommt, bringt Datei > Änderungen zusammenführen… herein, was sich geändert hat (siehe [Änderungen zusammenführen](merging.md)).
