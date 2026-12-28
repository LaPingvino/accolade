# Guida di riferimento Fountain

Fountain è testo semplice con alcune regole. La posizione di una riga e le sue maiuscole dicono che cos'è: una riga vuota prima di una riga in maiuscolo crea un nome di personaggio, una riga che inizia con INT. crea un'intestazione di scena. Accolade colora ogni elemento mentre scrivi e li stampa nel layout da sceneggiatura. La versione breve è la scheda [Sintassi Fountain](cheat-fountain.md).

Ogni esempio qui sotto è un pezzo di un file .fountain, esattamente come viene digitato.

Accolade legge queste regole come le ha la specifica Fountain. Lexington, che stampa la sceneggiatura, prima ne leggeva quattro in modo più libero (versione 1.19): un'intestazione di scena o un nome di personaggio subito sotto una riga di azione, qualsiasi riga che finisce in TO: come transizione, una riga di spazi come fine di una battuta. Una sceneggiatura scritta secondo quella lettura lo dice quando si apre, una volta: *Mantienila com'era* aggiunge le righe vuote e i segni di forzatura che la fanno leggere come prima (un Annulla li ritira), *Leggila nel nuovo modo* la lascia com'è, e *Controlla ogni punto* annota ogni punto in cui le due letture differiscono, da risolvere uno a uno: ognuno diventa una nota di importazione sulla sua riga (un Annulla le toglie tutte), che la scheda **Revisione** scorre e il riquadro **Note di importazione** elenca ("Lettura vecchia, più libera — Transizione → Dialogo"), **Accetta** leggendo la riga come prima e **Mantieni** come fa la specifica ([Letture in dubbio](fixing-imports.md#readings-in-doubt-import-notes)).

## Frontespizio

Il frontespizio è un insieme di righe `Key: value` proprio in cima al file, prima di qualsiasi altra cosa. Una riga vuota lo chiude. Un valore può continuare nelle righe sotto la sua chiave, rientrate.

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

Modifica > Frontespizio… (Ctrl+Shift+T) li compila per te.

## Intestazioni di scena

Una riga che inizia con INT., EXT., INT./EXT., I/E o EST., con una riga vuota prima e dopo, è un'intestazione di scena. Accolade la scrive in maiuscolo quando premi Invio.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Le sceneggiature in altre lingue hanno le loro parole: EN./EKST. in esperanto, BIN./BUI. in olandese, e così via. L'hindi arriva in tre modi: Hindi (latino) per l'hindi scritto in lettere latine con INT./EXT. del Fountain inglese (`hi-Latn`), Hindi (devanagari) per intestazioni scritte come le scrivono le sceneggiature hindi, `घर का आँगन/रात/बाहर`, con INT./EXT. ancora letti (`hi-Deva`), e Hindi (entrambi) per l'uno o l'altro o entrambi (`hi`). Modifica > Lingua della sceneggiatura… li sceglie, e un file chiamato come `scene.eo.fountain` o `scene.hi-Deva.fountain` dice la propria lingua (un pacchetto la conserva dentro; vedi [Formati di file](formats.md#a-script-in-another-language)).

### Intestazioni di scena forzate

Un punto all'inizio rende qualsiasi riga un'intestazione. Due punti no: `...` resta azione.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Numeri di scena

Un numero tra segni `#` alla fine dell'intestazione è il numero della scena. Fountain permette qualsiasi etichetta, non solo cifre.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Produzione > Blocca i numeri di scena li scrive per ogni scena. Vedi [Numeri di scena e blocchi](#scene-numbers-and-locks) qui sotto.

## Azione

Qualsiasi paragrafo che non è qualcos'altro è azione. Le interruzioni di riga e le righe vuote sono conservate come digitate.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Un punto esclamativo all'inizio forza l'azione, per una riga che altrimenti si leggerebbe come un nome di personaggio o un'intestazione:

```
!BANG. The door slams.
```

## Personaggi e dialogo

Una riga in maiuscolo con una riga vuota prima e testo subito sotto è un nome di personaggio. Le righe sotto sono il dialogo, fino alla riga vuota successiva. Una riga di due spazi mantiene la battuta in corso: una riga vuota dentro di essa.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Sceneggiature senza maiuscole

L'ebraico, l'arabo, il cinese e il giapponese non hanno maiuscole, quindi i loro nomi di personaggio si leggono con le regole della lingua della sceneggiatura (la configurazione di Lexington, `[Languages]`): un nome nell'elenco dei personaggi della sceneggiatura (la scheda Personaggi), un nome con un'indicazione tra parentesi subito sotto, con una delle estensioni della lingua (`张三（画外音）`), o uno che ritorna come nome più di una volta; in arabo, nel modo di Hekaya, un nome dopo il suo primo `@`. Formato > Personaggio su una riga che le regole non leggerebbero come nome mette il nome nell'elenco dei personaggi (un Annulla ritira entrambi); in un file Hekaya (`.hekaya`) scrive `@`. Le intestazioni possono seguire anche gli ordini di parole propri della lingua (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), e le transizioni le sue parole (`- قطع -`, `淡出`).

### Nomi di personaggio forzati

Un `@` all'inizio rende la riga un nome di personaggio, anche con lettere minuscole. Usalo per nomi come McBride, e per sceneggiature senza maiuscole (ebraico, arabo, cinese).

```
@McBRIDE
You're late.
```

### Estensioni

Ciò che segue il nome tra parentesi è la sua estensione: V.O., O.S., CONT'D e così via.

```
ANNA (V.O.)
I left the next morning.
```

### Indicazioni tra parentesi

Una riga tra parentesi dentro una battuta è un'indicazione tra parentesi.

```
TOM
(quietly)
Don't.
```

### Dialogo simultaneo

Un `^` dopo il secondo nome stampa le due battute fianco a fianco.

```
ANNA
Now!

TOM ^
Now!
```

Una battuta e la sua traduzione fianco a fianco sono un dialogo simultaneo con lo stesso nome da entrambi i lati:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

La coppia conta come una battuta (la scheda Personaggi, Dettagli, la Lettura a tavolino, che mostra il suo nome una volta), e un nome segnato `(TRANSLATION)` o `(SUBTITLE)` come nessuna sua. In **Impostazione pagina** (PDF), **Una battuta e la sua traduzione: il nome una volta** stampa il nome una volta sopra entrambe le colonne, e **L'indicazione tra parentesi condivisa del dialogo simultaneo** stampa un'indicazione tra parentesi che entrambi i lati hanno al centro una volta, attraverso entrambe le colonne. Il nome una volta è la scelta propria della sceneggiatura: un PDF che stampa le sue traduzioni sotto un nome (come fanno alcune sceneggiature tradotte) viene importato con esso attivo, e l'Impostazione pagina lo disattiva per quella sceneggiatura. Un .accolade conserva la scelta nel suo info.json, qualsiasi altro file su questo computer. Modificato in Impostazione pagina, è anche il valore predefinito per le sceneggiature senza una scelta propria, che è l'impostazione `DualNames` di Lexington; l'indicazione tra parentesi condivisa è `ParenMerge` di Lexington, così il comando `lexington` stampa allo stesso modo, e un'importazione PDF rilegge un'indicazione tra parentesi condivisa con la stessa impostazione.

### Testi di canzoni

Una riga che inizia con `~` è un verso di canzone.

```
~Row, row, row your boat
~Gently down the stream
```

## Transizioni

Una riga in maiuscolo che finisce in `TO:`, con righe vuote intorno, è una transizione. Qualsiasi altra transizione richiede un `>` all'inizio; Accolade lo aggiunge quando premi Invio dopo FADE OUT. e simili.

```
CUT TO:

> FADE OUT.
```

## Testo centrato

Una riga tra `>` e `<` è centrata.

```
> THE END <
```

## Enfasi

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I e Ctrl+U mettono i segni intorno alla selezione.

## Interruzioni di pagina

Una riga di tre o più segni `=` inizia una nuova pagina.

```
===
```

## Note

Il testo tra doppie parentesi quadre è una nota. Non viene mai stampato. Può stare dentro una riga o occupare righe sue.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade dà ad alcune note un significato proprio: colori e link alla fonte. Vedi [Markup proprio di Accolade](#accolades-own-markup).

## Boneyard

Il testo tra `/*` e `*/` è escluso del tutto dalla sceneggiatura: non viene stampato né contato. Usalo per scene che hai tagliato ma vuoi conservare.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Sezioni

Le righe che iniziano con `#` sono sezioni: atti, sequenze, capitoli. Più segni `#` creano un livello più profondo. Si vedono nella scaletta e nei cartoncini, mai in stampa. [Struttura](structure.md) mostra come pianificare con esse.

```
# ACT ONE

## The flood
```

## Sinossi

Una riga che inizia con `=` è una sinossi. La prima sotto una sezione o un'intestazione di scena è quella propria di quell'intestazione; una che sta da sola più in basso è un beat o un momento pianificato, una riga sua nella scaletta e un cartoncino suo (vedi [Struttura](structure.md)). Non stampata.

```
= Anna decides to leave.
```

## Markup proprio di Accolade

Tutto qui sotto è Fountain ordinario: note e boneyard. Altre app Fountain (Highland, Beat, Slugline, Fade In, o l'editor Zed con la sua estensione Fountain) aprono il file e semplicemente non lo stampano. Accolade vi legge di più.

### Colori di scene e sezioni

Una nota di colore su una riga di intestazione o di sezione le dà quel colore nella scaletta, nei cartoncini e, se lo chiedi, nell'esportazione. È scritta nel modo in cui la scrive Beat. Formato > Colore di scena o sezione… (Ctrl+Shift+L) la inserisce.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

I colori con nome sono red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange e brown. Funziona anche un colore esadecimale come `#ff8800`.

Altre note su un'intestazione, come `[[London]]`, sono etichette: la finestra di dialogo Esportazione può stampare solo le scene con un'etichetta o un colore.

### Link alla fonte

Quando adatti una storia, una nota che inizia con `from:` collega una scena al passaggio della fonte da cui proviene. Accolade scrive la forma Text Fragment dei browser: le prime parole del passaggio, poi le sue ultime parole dopo una virgola, il meno possibile di ciascuna per trovare quel passaggio e nessun altro.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Un link può nominare un file davanti, `[[from: story.md#:~:text=…]]`, e parole subito prima o dopo il passaggio, per distinguere due passaggi simili. La forma più vecchia, le prime parole del passaggio tra virgolette, viene ancora letta:

```
[[from: "She opened the door to the garden and…"]]
```

Adattamento > Aggiorna i link alla fonte riscrive i vecchi link nella nuova forma. Di più in [Adattare una storia](adapting.md#links).

### Vignette storyboard

Una vignetta storyboard è una nota da sola sulla sua riga, sotto la riga che mostra, nella notazione di Storyboard Fountain (così altri programmi la conservano):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

Il file dell'immagine è accanto alla sceneggiatura o nel suo pacchetto (nella cartella che nomina una nota `[[dataPath: boards]]`, se la sceneggiatura ne ha una); `duration` è in secondi; `continued` dice che la vignetta continua da quella precedente. Nell'editor una vignetta è una pastiglia — la sua miniatura e il suo nome; il cursore vi entra per mostrare la nota, un tocco mostra l'immagine grande, la pastiglia di un'immagine mancante è nel colore di avviso. **Formato > Vignetta storyboard…** (scheda Scrittura, il pulsante immagine) sceglie un'immagine, la copia in `assets/` del pacchetto (o in una cartella `Name.assets/` accanto alla sceneggiatura) e scrive la nota sotto la riga del cursore. **Impostazione pagina > Stampa le vignette storyboard** (PDF, disattivato all'inizio) le stampa sotto le loro righe, alte due pollici, mai divise tra le pagine.

Anche le tavole di Storyboarder vengono lette, mai scritte: numera ogni intestazione `#3-x2k9q#` e conserva le tavole di una scena in `storyboards/Scene-3-…-x2k9q/` accanto alla sceneggiatura. Un'intestazione con tavole ha una pastiglia sul suo numero — la prima tavola e quante sono; un tocco le mostra tutte con le loro inquadrature, tempi e testo.

### Numeri di scena e blocchi

Una volta che blocchi i numeri di scena (Produzione > Blocca i numeri di scena), ogni intestazione porta il suo numero, e una volta che la sceneggiatura è emessa, una scena scritta più tardi tra 10 e 11 riceve 10A (o A11, come dice Preferenze > Produzione); prima della prima emissione il PDF mostra la lettera e l'emissione la scrive. I numeri sono etichette: Accolade conta avanti solo da numeri come 10, 10A o A11, e lascia qualsiasi altra etichetta (`#I-1-A#`, `#PROLOGUE#`) esattamente com'è.

### Scene OMITTED

Produzione > Ometti scena conserva il numero di una scena tagliata in una sceneggiatura bloccata. L'intestazione diventa OMITTED, e la scena va in un boneyard subito sotto, così Produzione > Ripristina scena può riportarla indietro.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Ogni scena omessa conserva la sua intestazione nel testo. Stampare una serie di esse come una riga ("12-14 OMITTED") è un'impostazione, scelta in Produzione > Rinumera le scene… e conservata nel blocco Produzione.

### Blocchi finali

Alla fine della sceneggiatura Accolade conserva fino a cinque blocchi boneyard. Ognuno inizia con `/*` e il suo nome sulla prima riga.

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

- **Production** contiene il blocco dei numeri di scena, la revisione corrente, il blocco delle pagine e l'impostazione di stampa OMITTED.
- **Adaptation** contiene i passaggi che hai tagliato di proposito e ciò che Accolade ha imparato mentre adattavi: nomi, luoghi, link saltati.
- **Characters** è l'elenco dei personaggi (Visualizza > Personaggi): un nome all'inizio di una riga, la sua nota dopo due punti, e sotto, rientrati, i campi `age:`, `look:`, `arc:`, `actor:` e `photo:` (la foto del cast: **Scegli foto…** nella pagina del personaggio conserva l'immagine con la sceneggiatura, e l'elenco Personaggi la mostra accanto al nome) e altre righe della nota. Un nome da solo è un personaggio con nulla ancora scritto. I nomi conservano le maiuscole con cui sono scritti, così funziona anche un elenco di nomi in minuscolo; un nome di personaggio corrisponde alla sua voce in qualsiasi maiuscola.
- **Fix-Up** contiene le regole che Modifica > Correggi le righe come questa… ha applicato a una sceneggiatura importata, una per riga (`heading: Scene <number> - <text> → <text> #<number>#`), da applicare di nuovo dopo una reimportazione ([Correggere una sceneggiatura importata](fixing-imports.md)).
- **Source** contiene la storia stessa, quando scegli Adattamento > Conserva la fonte nella sceneggiatura. Altrimenti la fonte vive accanto alla sceneggiatura o nel pacchetto.
- **Notes** contiene le note non ordinate: note sull'intera sceneggiatura, non legate a un punto. Il riquadro Note (Visualizza > Note) le elenca per ultime, un paragrafo ciascuna; il suo pulsante **Non ordinate** ne aggiunge una.

Notes viene sempre per ultimo. Accolade mette un nuovo blocco Production, Adaptation, Characters o Fix-Up subito dopo la sceneggiatura e il blocco Source subito prima di Notes, e legge gli altri in qualsiasi ordine. Puoi leggere e modificare i blocchi a mano; le righe che Accolade non conosce sono conservate.

Altre app ignorano i blocchi, ma viaggiano con il file. Per consegnare la sceneggiatura senza di essi, usa File > Esporta Fountain pulito… (vedi [Formati di file](formats.md#clean-fountain)).

### Etichette di spoglio

Le etichette di spoglio non sono scritte nella sceneggiatura. Accolade le conserva in un file accanto a essa (in un pacchetto, o nella sua cartella dati), ritrovate dalle loro parole. Vedi [Produzione](production.md#breakdown).

## Modificare Fountain altrove

Una sceneggiatura Fountain è testo semplice, così qualsiasi editor può aprirla, e Accolade la rilegge come è stata lasciata. Alcuni che conoscono Fountain:

- **Zed** — installa l'estensione **Fountain** dal pannello Estensioni di Zed (è nel registro ufficiale di Zed; sorgente su [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) per l'evidenziazione di intestazioni, nomi di personaggio, dialogo, transizioni e note.
- **Highland**, **Beat**, **Slugline**, **Fade In** — app di sceneggiatura che aprono file .fountain.
- **[Porcupine](https://porcupine.oli.digital/)** — un'app gratuita di sceneggiatura nel browser; le sceneggiature sono Fountain, conservate nella memoria locale del browser.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — un'estensione di Visual Studio Code per scrivere Fountain, con anteprima ed esportazione.

I blocchi propri di Accolade alla fine viaggiano con il file e altre app li lasciano stare. Per consegnare una sceneggiatura senza di essi, usa File > Esporta Fountain pulito… (vedi [Formati di file](formats.md#clean-fountain)). Quando una copia modificata altrove ritorna, File > Unisci le modifiche… porta ciò che è cambiato (vedi [Unire le modifiche](merging.md)).
