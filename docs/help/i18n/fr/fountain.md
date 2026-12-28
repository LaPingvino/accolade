# Référence Fountain

Fountain, c'est du texte brut avec quelques règles. La place d'une ligne et ses majuscules disent ce qu'elle est : une ligne vide avant une ligne en majuscules en fait un nom de personnage, une ligne commençant par INT. fait un en-tête de séquence. Accolade colore chaque élément pendant que vous tapez et les imprime en mise en page de scénario. La version courte est l'aide-mémoire [Syntaxe Fountain](cheat-fountain.md).

Chaque exemple ci-dessous est un morceau d'un fichier .fountain, exactement comme tapé.

Accolade lit ces règles comme la spécification Fountain les a. Lexington, qui imprime le scénario, en lisait quatre plus librement avant (version 1.19) : un en-tête de séquence ou un nom de personnage juste sous une ligne d'action, toute ligne se terminant par TO: comme transition, une ligne d'espaces comme fin d'une réplique. Un scénario écrit contre cette lecture le dit quand il s'ouvre, une fois : *Garder comme avant* ajoute les lignes vides et les marques forcées qui le font lire comme avant (un Annuler les retire), *Le lire de la nouvelle façon* le laisse tel quel, et *Vérifier chaque endroit* note chaque endroit où les deux lectures diffèrent, à régler un par un : chacun devient une note d'import sur sa ligne (un Annuler les retire toutes), que l'onglet **Révision** parcourt et que le volet **Notes d'import** liste (« Old, looser reading — Transition → Dialogue »), **Accepter** lisant la ligne comme avant et **Garder** comme la spécification le fait ([Lectures en doute](fixing-imports.md#readings-in-doubt-import-notes)).

## Page de titre

La page de titre est un ensemble de lignes `Key: value` tout en haut du fichier, avant tout le reste. Une ligne vide la termine. Une valeur peut aller sur les lignes sous sa clé, en retrait.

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

Modifier > Page de titre… (Ctrl+Shift+T) les remplit pour vous.

## En-têtes de séquence

Une ligne qui commence par INT., EXT., INT./EXT., I/E ou EST., avec une ligne vide avant et après elle, est un en-tête de séquence. Accolade l'écrit en majuscules quand vous appuyez sur Entrée.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Les scénarios dans d'autres langues ont leurs propres mots : EN./EKST. en espéranto, BIN./BUI. en néerlandais, et ainsi de suite. L'hindi vient de trois façons : Hindi (Latin) pour l'hindi écrit en lettres latines avec INT./EXT. du Fountain anglais (`hi-Latn`), Hindi (Devanagari) pour les en-têtes écrits comme les scénarios hindi les écrivent, `घर का आँगन/रात/बाहर`, avec INT./EXT. toujours lu (`hi-Deva`), et Hindi (both) pour l'un ou l'autre ou les deux (`hi`). Modifier > Langue du scénario… les choisit, et un fichier nommé comme `scene.eo.fountain` ou `scene.hi-Deva.fountain` dit sa propre langue (un bundle la garde dedans ; voir [Formats de fichier](formats.md#a-script-in-another-language)).

### En-têtes de séquence forcés

Un point au début fait de n'importe quelle ligne un en-tête. Deux points ne le font pas : `...` reste de l'action.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Numéros de séquence

Un numéro entre des signes `#` à la fin de l'en-tête est le numéro de la séquence. Fountain permet n'importe quelle étiquette, pas seulement des chiffres.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Production > Verrouiller les numéros de séquence les écrit pour chaque séquence. Voir [Numéros de séquence et verrouillages](#scene-numbers-and-locks) ci-dessous.

## Action

Tout paragraphe qui n'est pas autre chose est de l'action. Les sauts de ligne et les lignes vides sont gardés comme tapés.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Un point d'exclamation au début force l'action, pour une ligne qui se lirait sinon comme un nom de personnage ou un en-tête :

```
!BANG. The door slams.
```

## Personnages et dialogue

Une ligne en majuscules avec une ligne vide avant elle et du texte juste sous elle est un nom de personnage. Les lignes sous elle sont le dialogue, jusqu'à la ligne vide suivante. Une ligne de deux espaces garde la réplique en cours : une ligne vide dedans.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Scénarios sans majuscules

L'hébreu, l'arabe, le chinois et le japonais n'ont pas de majuscules, donc leurs noms de personnages sont lus selon les règles de la langue du scénario (la configuration de Lexington, `[Languages]`) : un nom dans la liste des personnages du scénario (l'onglet Personnages), un nom avec une didascalie juste sous lui, avec une des extensions de la langue (`张三（画外音）`), ou un qui revient comme nom plus d'une fois ; en arabe, à la façon de Hekaya, un nom après son premier `@`. Format > Personnage sur une ligne que les règles ne liraient pas comme nom de personnage met le nom dans la liste des personnages (un Annuler retire les deux) ; dans un fichier Hekaya (`.hekaya`) il écrit `@`. Les en-têtes peuvent suivre aussi les ordres de mots propres à la langue (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), et les transitions ses mots (`- قطع -`, `淡出`).

### Noms de personnages forcés

Un `@` au début fait de la ligne un nom de personnage, même avec des minuscules dedans. Utilisez-le pour les noms comme McBride, et pour les scénarios sans majuscules (hébreu, arabe, chinois).

```
@McBRIDE
You're late.
```

### Extensions

Ce qui suit le nom entre parenthèses est son extension : V.O., O.S., CONT'D et ainsi de suite.

```
ANNA (V.O.)
I left the next morning.
```

### Didascalies

Une ligne entre parenthèses dans une réplique est une didascalie.

```
TOM
(quietly)
Don't.
```

### Dialogue simultané

Un `^` après le second nom imprime les deux répliques côte à côte.

```
ANNA
Now!

TOM ^
Now!
```

Une réplique et sa traduction côte à côte sont un dialogue simultané avec le même nom des deux côtés :

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

La paire compte comme une réplique (l'onglet Personnages, Détails, la lecture à la table, qui montre son nom une fois), et un nom marqué `(TRANSLATION)` ou `(SUBTITLE)` comme aucune des siennes. Dans **Mise en page** (PDF), **Une réplique et sa traduction : le nom une fois** imprime le nom une fois au-dessus des deux colonnes, et **Didascalie commune du dialogue simultané** imprime une didascalie que les deux côtés ont au milieu une fois, en travers des deux colonnes. Le nom une fois est le choix propre du scénario : un PDF qui imprime ses traductions sous un nom (comme certains scénarios traduits le font) est importé avec lui activé, et Mise en page le désactive pour ce scénario. Un .accolade garde le choix dans son info.json, tout autre fichier sur cet ordinateur. Changé dans Mise en page, c'est aussi le défaut pour les scénarios sans choix propre, ce qui est le réglage `DualNames` de Lexington ; la didascalie commune est le `ParenMerge` de Lexington, donc la commande `lexington` imprime de la même façon, et un import PDF relit une didascalie commune selon le même réglage.

### Paroles

Une ligne commençant par `~` est une parole chantée.

```
~Row, row, row your boat
~Gently down the stream
```

## Transitions

Une ligne en majuscules qui se termine par `TO:`, avec des lignes vides autour d'elle, est une transition. Toute autre transition demande un `>` au début ; Accolade l'ajoute quand vous appuyez sur Entrée après FADE OUT. et semblables.

```
CUT TO:

> FADE OUT.
```

## Texte centré

Une ligne entre `>` et `<` est centrée.

```
> THE END <
```

## Mise en valeur

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I et Ctrl+U mettent les marques autour de la sélection.

## Sauts de page

Une ligne de trois signes `=` ou plus commence une nouvelle page.

```
===
```

## Notes

Le texte entre doubles crochets est une note. Elle n'est jamais imprimée. Elle peut se tenir dans une ligne ou prendre des lignes à elle.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade donne à certaines notes un sens à lui : couleurs et liens de source. Voir [Le balisage propre à Accolade](#accolades-own-markup).

## Boneyard

Le texte entre `/*` et `*/` est laissé hors du scénario entièrement : il n'est pas imprimé et pas compté. Utilisez-le pour les séquences que vous coupez mais voulez garder.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Sections

Les lignes commençant par `#` sont des sections : actes, séquences, chapitres. Plus de signes `#` font un niveau plus profond. Elles montrent dans le plan et les fiches, jamais en impression. [Structure](structure.md) montre comment planifier avec elles.

```
# ACT ONE

## The flood
```

## Synopsis

Une ligne commençant par `=` est un synopsis. Le premier sous une section ou un en-tête de séquence est celui de cet en-tête ; un qui se tient seul plus bas est un beat ou un moment planifié, une ligne à lui dans le plan et une fiche à lui (voir [Structure](structure.md)). Non imprimé.

```
= Anna decides to leave.
```

## Le balisage propre à Accolade

Tout ci-dessous est du Fountain ordinaire : notes et boneyard. D'autres applications Fountain (Highland, Beat, Slugline, Fade In, ou l'éditeur Zed avec son extension Fountain) ouvrent le fichier et ne l'impriment simplement pas. Accolade y lit plus.

### Couleurs de séquence et de section

Une note de couleur sur une ligne d'en-tête ou de section lui donne cette couleur dans le plan, les fiches et, si vous le demandez, l'export. Elle est écrite comme Beat l'écrit. Format > Couleur de la séquence ou de la section… (Ctrl+Shift+L) la met.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

Les couleurs nommées sont red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange et brown. Une couleur hexadécimale comme `#ff8800` fonctionne aussi.

D'autres notes sur un en-tête, comme `[[London]]`, sont des étiquettes : le dialogue d'export peut n'imprimer que les séquences avec une étiquette ou une couleur.

### Liens de source

Quand vous adaptez une histoire, une note commençant par `from:` relie une séquence au passage de la source dont elle vient. Accolade écrit la forme Text Fragment des navigateurs : les premiers mots du passage, puis ses derniers mots après une virgule, aussi peu de chacun qu'il en faut pour trouver ce passage et aucun autre.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Un lien peut nommer un fichier devant, `[[from: story.md#:~:text=…]]`, et des mots juste avant ou après le passage, pour distinguer deux passages semblables. L'ancienne forme, les premiers mots du passage entre guillemets, est toujours lue :

```
[[from: "She opened the door to the garden and…"]]
```

Adaptation > Mettre à jour les liens de la source réécrit les anciens liens dans la nouvelle forme. Plus dans [Adapter une histoire](adapting.md#links).

### Vignettes de storyboard

Une vignette de storyboard est une note seule sur sa ligne, sous la ligne qu'elle montre, dans la notation de Storyboard Fountain (pour que d'autres programmes la gardent) :

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

Le fichier de l'image est à côté du scénario ou dans son bundle (dans le dossier qu'une note `[[dataPath: boards]]` nomme, si le scénario en a une) ; `duration` est en secondes ; `continued` dit que la vignette continue celle d'avant. Dans l'éditeur, une vignette est une puce — sa miniature et son nom ; le curseur y entre pour montrer la note, un toucher montre l'image en grand, la puce d'une image manquante est dans la couleur d'avertissement. **Format > Vignette de storyboard…** (onglet Écriture, le bouton image) choisit une image, la copie dans le `assets/` du bundle (ou un dossier `Name.assets/` à côté du scénario) et écrit la note sous la ligne du curseur. **Mise en page > Imprimer les vignettes de storyboard** (PDF, désactivé au début) les imprime sous leurs lignes, deux pouces de haut, jamais coupées entre pages.

Les boards de Storyboarder sont lus aussi, jamais écrits : il numérote chaque en-tête `#3-x2k9q#` et garde les boards d'une séquence dans `storyboards/Scene-3-…-x2k9q/` à côté du scénario. Un en-tête avec des boards a une puce sur son numéro — le premier board et combien ; un toucher les montre tous avec leurs plans, temps et texte.

### Numéros de séquence et verrouillages

Une fois que vous verrouillez les numéros de séquence (Production > Verrouiller les numéros de séquence), chaque en-tête porte son numéro, et une fois le scénario diffusé, une séquence écrite plus tard entre 10 et 11 reçoit 10A (ou A11, comme Préférences > Production le dit) ; avant la première diffusion, le PDF montre la lettre et la diffusion l'écrit. Les numéros sont des étiquettes : Accolade ne continue de compter qu'à partir de numéros comme 10, 10A ou A11, et laisse toute autre étiquette (`#I-1-A#`, `#PROLOGUE#`) exactement comme elle est.

### Séquences OMITTED

Production > Omettre la séquence garde le numéro d'une séquence coupée dans un scénario verrouillé. L'en-tête devient OMITTED, et la séquence va dans un boneyard juste sous lui, pour que Production > Restaurer la séquence puisse la ramener.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Chaque séquence omise garde son propre en-tête dans le texte. Imprimer une suite d'elles comme une ligne (« 12-14 OMITTED ») est un réglage, choisi dans Production > Renuméroter les séquences… et gardé dans le bloc Production.

### Blocs de fin

À la fin du scénario, Accolade garde jusqu'à cinq blocs boneyard. Chacun commence par `/*` et son nom sur la première ligne.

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

- **Production** tient le verrouillage des numéros de séquence, la révision actuelle, le verrouillage des pages et le réglage d'impression OMITTED.
- **Adaptation** tient les passages que vous coupez exprès et ce qu'Accolade a appris pendant que vous adaptiez : noms, lieux, liens sautés.
- **Characters** est la liste des personnages (Affichage > Personnages) : un nom au début d'une ligne, sa note après un deux-points, et sous lui, en retrait, les champs `age:`, `look:`, `arc:`, `actor:` et `photo:` (la photo de distribution : **Choisir une photo…** dans la page du personnage garde l'image avec le scénario, et la liste Personnages la montre à côté du nom) et plus de lignes de la note. Un nom seul est un personnage avec rien d'écrit encore. Les noms gardent la casse où ils sont écrits, donc une liste de noms en minuscules fonctionne aussi ; un nom de personnage correspond à son entrée dans n'importe quelle casse.
- **Fix-Up** tient les règles que Modifier > Corriger les lignes comme celle-ci… a appliquées à un scénario importé, une par ligne (`heading: Scene <number> - <text> → <text> #<number>#`), à appliquer à nouveau après un réimport ([Corriger un scénario importé](fixing-imports.md)).
- **Source** tient l'histoire elle-même, quand vous choisissez Adaptation > Garder la source dans le scénario. Sinon la source vit à côté du scénario ou dans le bundle.
- **Notes** tient les notes non classées : des notes sur tout le scénario, pas liées à un endroit. Le volet Notes (Affichage > Notes) les liste en dernier, un paragraphe chacune ; son bouton **Non classées** en ajoute une.

Notes vient toujours en dernier. Accolade met un nouveau bloc Production, Adaptation, Characters ou Fix-Up juste après le scénario et le bloc Source juste avant Notes, et il lit les autres dans n'importe quel ordre. Vous pouvez lire et modifier les blocs à la main ; les lignes qu'Accolade ne connaît pas sont gardées.

D'autres applications ignorent les blocs, mais ils voyagent avec le fichier. Pour remettre le scénario sans eux, utilisez Fichier > Exporter un Fountain propre… (voir [Formats de fichier](formats.md#clean-fountain)).

### Étiquettes de dépouillement

Les étiquettes de dépouillement ne sont pas écrites dans le scénario. Accolade les garde dans un fichier à côté de lui (dans un bundle, ou dans son propre dossier de données), retrouvées par leurs mots. Voir [Production](production.md#breakdown).

## Modifier du Fountain ailleurs

Un scénario Fountain est du texte brut, donc n'importe quel éditeur peut l'ouvrir, et Accolade le relit comme il a été laissé. Quelques-uns qui connaissent Fountain :

- **Zed** — installez l'extension **Fountain** depuis le panneau Extensions de Zed (elle est dans le registre officiel de Zed ; source sur [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) pour la coloration des en-têtes, noms de personnages, dialogue, transitions et notes.
- **Highland**, **Beat**, **Slugline**, **Fade In** — des applications de scénario qui ouvrent les fichiers .fountain.
- **[Porcupine](https://porcupine.oli.digital/)** — une application d'écriture de scénario gratuite dans le navigateur ; les scénarios sont du Fountain, gardés dans le stockage local du navigateur.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — une extension Visual Studio Code pour écrire du Fountain, avec aperçu et export.

Les blocs propres à Accolade à la fin voyagent avec le fichier et d'autres applications les laissent tranquilles. Pour remettre un scénario sans eux, utilisez Fichier > Exporter un Fountain propre… (voir [Formats de fichier](formats.md#clean-fountain)). Quand une copie modifiée ailleurs revient, Fichier > Fusionner des modifications… apporte ce qui a changé (voir [Comparer et fusionner](merging.md)).
