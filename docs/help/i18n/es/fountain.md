# Referencia de Fountain

Fountain es texto plano con unas pocas reglas. El lugar de una línea y sus mayúsculas dicen qué es: una línea en blanco antes de una línea en mayúsculas la convierte en un nombre de personaje, una línea que empieza por INT. en un encabezado de escena. Accolade colorea cada elemento a medida que escribes y los imprime con la disposición de un guion. La versión corta es la chuleta [Sintaxis de Fountain](cheat-fountain.md).

Cada ejemplo de abajo es un trozo de un archivo .fountain, tal como se escribe.

Accolade lee estas reglas tal como están en la especificación de Fountain. Lexington, que imprime el guion, leía antes cuatro de ellas de forma más laxa (versión 1.19): un encabezado de escena o un nombre de personaje justo debajo de una línea de acción, cualquier línea terminada en TO: como transición, una línea de espacios como fin de una intervención. Un guion escrito contra aquella lectura lo dice cuando se abre, una vez: *Dejarlo como estaba* añade las líneas en blanco y las marcas de forzado que hacen que se lea como antes (un Deshacer las retira), *Leerlo de la forma nueva* lo deja como está y *Revisar cada lugar* anota cada lugar donde difieren las dos lecturas, para resolverlos uno a uno: cada uno se convierte en una nota de importación en su línea (un Deshacer las retira todas), que la pestaña **Revisión** recorre y el panel **Notas de importación** enumera («Lectura antigua, más laxa — Transición → Diálogo»), con **Aceptar** para leer la línea como antes y **Guardar** como hace la especificación ([Lecturas en duda](fixing-imports.md#readings-in-doubt-import-notes)).

## Portada

La portada es un conjunto de líneas `Key: value` al principio del todo del archivo, antes que nada. Una línea en blanco la termina. Un valor puede seguir en las líneas bajo su clave, sangradas.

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

Editar > Portada… (Ctrl+Shift+T) las rellena por ti.

## Encabezados de escena

Una línea que empieza por INT., EXT., INT./EXT., I/E o EST., con una línea en blanco antes y después, es un encabezado de escena. Accolade lo escribe en mayúsculas cuando pulsas Intro.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Los guiones en otros idiomas tienen sus propias palabras: EN./EKST. en esperanto, BIN./BUI. en neerlandés, y así sucesivamente. El hindi viene de tres formas: hindi (latino), para el hindi escrito con letras latinas con el INT./EXT. del Fountain inglés (`hi-Latn`); hindi (devanagari), para encabezados escritos como los escriben los guiones en hindi, `घर का आँगन/रात/बाहर`, leyéndose todavía INT./EXT. (`hi-Deva`); e hindi (ambos), para cualquiera de las dos o ambas (`hi`). Editar > Idioma del guion… las elige, y un archivo llamado como `scene.eo.fountain` o `scene.hi-Deva.fountain` dice su propio idioma (un paquete lo guarda dentro; véase [Formatos de archivo](formats.md#a-script-in-another-language)).

### Encabezados de escena forzados

Un punto al principio convierte cualquier línea en un encabezado. Dos puntos no: `...` sigue siendo acción.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Números de escena

Un número entre signos `#` al final del encabezado es el número de la escena. Fountain permite cualquier etiqueta, no solo dígitos.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Producción > Bloquear números de escena los escribe para cada escena. Véase [Números de escena y bloqueos](#scene-numbers-and-locks) más abajo.

## Acción

Todo párrafo que no es otra cosa es acción. Los saltos de línea y las líneas en blanco se conservan tal como se escriben.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Un signo de exclamación al principio fuerza la acción, para una línea que en otro caso se leería como un nombre o un encabezado:

```
!BANG. The door slams.
```

## Personajes y diálogo

Una línea en mayúsculas con una línea en blanco antes y texto justo debajo es un nombre de personaje. Las líneas bajo ella son el diálogo, hasta la siguiente línea en blanco. Una línea de dos espacios mantiene la intervención: una línea en blanco dentro de ella.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Guiones sin mayúsculas

El hebreo, el árabe, el chino y el japonés no tienen mayúsculas, así que sus nombres se leen según las reglas del idioma del guion (la configuración de Lexington, `[Languages]`): un nombre en la lista de personajes del guion (la pestaña Caracteres), un nombre con una acotación justo debajo, con una de las extensiones del idioma (`张三（画外音）`), o uno que vuelve como nombre más de una vez; en árabe, a la manera de Hekaya, un nombre tras su primera `@`. Formato > Personaje en una línea que las reglas no leerían como nombre pone el nombre en la lista de personajes (un Deshacer retira ambas cosas); en un archivo Hekaya (`.hekaya`) escribe `@`. Los encabezados también pueden seguir los órdenes de palabras propios del idioma (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), y las transiciones sus palabras (`- قطع -`, `淡出`).

### Nombres de personaje forzados

Una `@` al principio convierte la línea en un nombre, incluso con minúsculas. Úsala para nombres como McBride y para guiones sin mayúsculas (hebreo, árabe, chino).

```
@McBRIDE
You're late.
```

### Extensiones

Lo que sigue al nombre entre paréntesis es su extensión: V.O., O.S., CONT'D, etcétera.

```
ANNA (V.O.)
I left the next morning.
```

### Acotaciones

Una línea entre paréntesis dentro de una intervención es una acotación.

```
TOM
(quietly)
Don't.
```

### Diálogo doble

Un `^` tras el segundo nombre imprime las dos intervenciones una junto a la otra.

```
ANNA
Now!

TOM ^
Now!
```

Una intervención y su traducción una junto a la otra son diálogo doble con el mismo nombre a ambos lados:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

La pareja cuenta como una intervención (la pestaña Caracteres, Detalles, la Lectura de mesa, que muestra su nombre una vez), y un nombre marcado `(TRANSLATION)` o `(SUBTITLE)` como ninguna propia. En **Configurar página** (PDF), **Un parlamento y su traducción (NOMBRE y NOMBRE ^): el nombre una vez** imprime el nombre una vez sobre ambas columnas, y **Acotación compartida del diálogo doble:** imprime una acotación que tienen ambos lados en el centro una vez, a través de ambas columnas. El nombre una vez es elección propia del guion: un PDF que imprime sus traducciones bajo un solo nombre (como hacen algunos guiones traducidos) se importa con eso activado, y Configurar página lo desactiva para ese guion. Un .accolade guarda la elección en su info.json; cualquier otro archivo, en este ordenador. Cambiado en Configurar página, es también el valor predeterminado para los guiones sin elección propia, que es el ajuste `DualNames` de Lexington; la acotación compartida es `ParenMerge` de Lexington, así que el comando `lexington` imprime de la misma manera, y una importación de PDF vuelve a leer una acotación compartida según el mismo ajuste.

### Letra de canción

Una línea que empieza por `~` es letra de canción.

```
~Row, row, row your boat
~Gently down the stream
```

## Transiciones

Una línea en mayúsculas que termina en `TO:`, con líneas en blanco alrededor, es una transición. Cualquier otra transición necesita un `>` al principio; Accolade lo añade cuando pulsas Intro después de FADE OUT. y similares.

```
CUT TO:

> FADE OUT.
```

## Texto centrado

Una línea entre `>` y `<` está centrada.

```
> THE END <
```

## Énfasis

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I y Ctrl+U ponen las marcas alrededor de la selección.

## Saltos de página

Una línea de tres o más signos `=` empieza una página nueva.

```
===
```

## Notas

El texto entre corchetes dobles es una nota. Nunca se imprime. Puede estar dentro de una línea u ocupar líneas propias.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

Accolade da a algunas notas un significado propio: colores y vínculos con la fuente. Véase [Marcas propias de Accolade](#accolades-own-markup).

## Boneyard

El texto entre `/*` y `*/` queda fuera del guion por completo: no se imprime ni se cuenta. Úsalo para escenas que cortaste pero quieres guardar.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Secciones

Las líneas que empiezan por `#` son secciones: actos, secuencias, capítulos. Más signos `#` hacen un nivel más profundo. Se ven en el esquema y en las tarjetas, nunca en la impresión. [Estructura](structure.md) muestra cómo planificar con ellas.

```
# ACT ONE

## The flood
```

## Sinopsis

Una línea que empieza por `=` es una sinopsis. La primera bajo una sección o un encabezado de escena es la propia de ese encabezado; una que está sola más abajo es un beat o un momento planificado, una línea propia en el esquema y una tarjeta propia (véase [Estructura](structure.md)). No se imprime.

```
= Anna decides to leave.
```

## Marcas propias de Accolade

Todo lo de abajo es Fountain corriente: notas y boneyard. Otras aplicaciones de Fountain (Highland, Beat, Slugline, Fade In, o el editor Zed con su extensión Fountain) abren el archivo y simplemente no lo imprimen. Accolade lee más en ello.

### Colores de escena y de sección

Una nota de color en una línea de encabezado o de sección le da ese color en el esquema, en las tarjetas y, si lo pides, en la exportación. Se escribe como lo escribe Beat. Formato > Color de escena o sección… (Ctrl+Shift+L) la pone.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

Los colores con nombre son red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange y brown. Un color hexadecimal como `#ff8800` también funciona.

Otras notas en un encabezado, como `[[London]]`, son etiquetas: el diálogo Exportar puede imprimir solo las escenas con una etiqueta o un color.

### Vínculos con la fuente

Cuando adaptas una historia, una nota que empieza por `from:` vincula una escena al pasaje de la fuente del que procede. Accolade escribe la forma Text Fragment de los navegadores: las primeras palabras del pasaje y luego sus últimas palabras tras una coma, tan pocas de cada una como encuentren ese pasaje y ningún otro.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Un vínculo puede nombrar un archivo delante, `[[from: story.md#:~:text=…]]`, y palabras justo antes o después del pasaje, para distinguir dos pasajes parecidos. La forma antigua, las primeras palabras del pasaje entre comillas, todavía se lee:

```
[[from: "She opened the door to the garden and…"]]
```

Adaptación > Actualizar vínculos con la fuente reescribe los vínculos antiguos en la forma nueva. Más en [Adaptar una historia](adapting.md#links).

### Viñetas del storyboard

Una viñeta del storyboard es una nota sola en su línea, bajo la línea que muestra, en la notación de Storyboard Fountain (para que otros programas la conserven):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

El archivo de la imagen está junto al guion o en su paquete (en la carpeta que nombra una nota `[[dataPath: boards]]`, si el guion tiene una); `duration` está en segundos; `continued` dice que la viñeta continúa desde la anterior. En el editor una viñeta es una ficha: su miniatura y su nombre; el cursor entra en ella para mostrar la nota, un toque muestra la imagen grande, la ficha de una imagen que falta está en el color de aviso. **Formato > Viñeta del storyboard…** (pestaña Escribir, el botón de la imagen) elige una imagen, la copia en `assets/` del paquete (o en una carpeta `Name.assets/` junto al guion) y escribe la nota bajo la línea del cursor. **Configurar página > Imprimir las viñetas del storyboard** (PDF, desactivado al principio) las imprime bajo sus líneas, de dos pulgadas de alto, nunca partidas entre páginas.

Los paneles de Storyboarder también se leen, nunca se escriben: numera cada encabezado `#3-x2k9q#` y guarda los paneles de una escena en `storyboards/Scene-3-…-x2k9q/` junto al guion. Un encabezado con paneles tiene una ficha en su número: el primer panel y cuántos hay; un toque los muestra todos con sus planos, tiempos y texto.

### Números de escena y bloqueos

Una vez que bloqueas los números de escena (Producción > Bloquear números de escena), cada encabezado lleva su número, y una vez emitido el guion, una escena escrita después entre la 10 y la 11 recibe 10A (o A11, según diga Preferencias > Producción); antes de la primera emisión el PDF muestra la letra y la emisión la escribe. Los números son etiquetas: Accolade solo sigue contando desde números como 10, 10A o A11, y deja cualquier otra etiqueta (`#I-1-A#`, `#PROLOGUE#`) exactamente como está.

### Escenas OMITTED

Producción > Omitir escena conserva el número de una escena cortada en un guion bloqueado. El encabezado se convierte en OMITTED y la escena pasa a un boneyard justo debajo, para que Producción > Restaurar escena pueda traerla de vuelta.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Cada escena omitida conserva su propio encabezado en el texto. Imprimir una serie de ellas como una sola línea («12-14 OMITTED») es un ajuste, elegido en Producción > Renumerar escenas… y guardado en el bloque Production.

### Bloques finales

Al final del guion Accolade guarda hasta cinco bloques de boneyard. Cada uno empieza con `/*` y su nombre en la primera línea.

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

- **Production** guarda el bloqueo de los números de escena, la revisión actual, el bloqueo de páginas y el ajuste de impresión de OMITTED.
- **Adaptation** guarda los pasajes que cortaste a propósito y lo que Accolade aprendió mientras adaptabas: nombres, lugares, vínculos saltados.
- **Characters** es la lista de personajes (Ver > Caracteres): un nombre al principio de una línea, su nota tras dos puntos y, bajo ella, sangrados, los campos `age:`, `look:`, `arc:`, `actor:` y `photo:` (la foto del reparto: **Elegir foto…** en la página del personaje guarda la imagen con el guion, y la lista de personajes la muestra junto al nombre) y más líneas de la nota. Un nombre solo es un personaje sin nada escrito todavía. Los nombres conservan las mayúsculas y minúsculas con que se escriben, así que una lista de nombres en minúsculas también funciona; un nombre de personaje coincide con su entrada en cualquier caso.
- **Fix-Up** guarda las reglas que Editar > Corregir líneas como esta… aplicó a un guion importado, una por línea (`heading: Scene <number> - <text> → <text> #<number>#`), para aplicarlas de nuevo tras una reimportación ([Corregir un guion importado](fixing-imports.md)).
- **Source** guarda la historia misma, cuando eliges Adaptación > Guardar la fuente en el guion. En otro caso la fuente vive junto al guion o en el paquete.
- **Notes** guarda las notas sin ordenar: notas sobre todo el guion, no ligadas a un lugar. El panel Notas (Ver > Notas) las enumera al final, un párrafo cada una; su botón **Sin ordenar** añade una.

Notes va siempre al final. Accolade pone un bloque nuevo de Production, Adaptation, Characters o Fix-Up justo después del guion y el bloque Source justo antes de Notes, y lee los demás en cualquier orden. Puedes leer y editar los bloques a mano; las líneas que Accolade no conoce se conservan.

Otras aplicaciones ignoran los bloques, pero viajan con el archivo. Para entregar el guion sin ellos, usa Archivo > Exportar Fountain limpio… (véase [Formatos de archivo](formats.md#clean-fountain)).

### Etiquetas de desglose

Las etiquetas de desglose no se escriben en el guion. Accolade las guarda en un archivo junto a él (en un paquete, o en su propia carpeta de datos), y las vuelve a encontrar por sus palabras. Véase [Producción](production.md#breakdown).

## Editar Fountain en otro sitio

Un guion Fountain es texto plano, así que cualquier editor puede abrirlo, y Accolade lo vuelve a leer tal como quedó. Algunos que conocen Fountain:

- **Zed** — instala la extensión **Fountain** desde el panel de extensiones de Zed (está en el registro oficial de Zed; fuente en [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) para resaltar encabezados, nombres, diálogo, transiciones y notas.
- **Highland**, **Beat**, **Slugline**, **Fade In** — aplicaciones de guion que abren archivos .fountain.
- **[Porcupine](https://porcupine.oli.digital/)** — una aplicación gratuita de guion en el navegador; los guiones son Fountain, guardados en el almacenamiento local del navegador.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — una extensión de Visual Studio Code para escribir Fountain, con vista previa y exportación.

Los bloques propios de Accolade al final viajan con el archivo y las demás aplicaciones los dejan en paz. Para entregar un guion sin ellos, usa Archivo > Exportar Fountain limpio… (véase [Formatos de archivo](formats.md#clean-fountain)). Cuando vuelve una copia editada en otro sitio, Archivo > Fusionar cambios… incorpora lo que cambió (véase [Comparar y fusionar](merging.md)).
