# Referência do Fountain

Fountain é texto puro com algumas regras. O lugar de uma linha e suas maiúsculas dizem o que ela é: uma linha em branco antes de uma linha em maiúsculas faz um nome de personagem, uma linha que começa com INT. faz um cabeçalho de cena. O Accolade colore cada elemento conforme você digita e os imprime na diagramação de roteiro. A versão curta é a cola [Sintaxe do Fountain](cheat-fountain.md).

Cada exemplo abaixo é um pedaço de um arquivo .fountain, exatamente como digitado.

O Accolade lê essas regras como a especificação do Fountain as traz. O Lexington, que imprime o roteiro, lia quatro delas de forma mais solta antes (versão 1.19): um cabeçalho de cena ou um nome de personagem logo abaixo de uma linha de ação, qualquer linha terminando em TO: como transição, uma linha de espaços como fim de uma fala. Um roteiro escrito contra essa leitura avisa isso quando abre, uma vez: *Manter Como Era* adiciona as linhas em branco e marcas de forçar que fazem ele ser lido como antes (um Desfazer as retira), *Ler do Jeito Novo* deixa como está, e *Verificar Cada Lugar* anota cada lugar onde as duas leituras diferem, para resolver um por um: cada um vira uma nota de importação na sua linha (um Desfazer retira todas), que a aba **Revisão** percorre e o painel **Notas de Importação** lista ("Leitura antiga, mais solta — Transição → Diálogo"), **Aceitar** lendo a linha como antes e **Manter** como a especificação faz ([Leituras em dúvida](fixing-imports.md#readings-in-doubt-import-notes)).

## Folha de rosto

A folha de rosto é um conjunto de linhas `Key: value` bem no topo do arquivo, antes de qualquer outra coisa. Uma linha em branco a encerra. Um valor pode continuar nas linhas abaixo da sua chave, indentado.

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

Editar > Folha de Rosto… (Ctrl+Shift+T) preenche isso para você.

## Cabeçalhos de cena

Uma linha que começa com INT., EXT., INT./EXT., I/E ou EST., com uma linha em branco antes e depois dela, é um cabeçalho de cena. O Accolade a escreve em maiúsculas quando você aperta Enter.

```
INT. KITCHEN - NIGHT

Rain against the window.
```

Roteiros em outros idiomas têm suas próprias palavras: EN./EKST. em esperanto, BIN./BUI. em holandês, e assim por diante. O hindi vem de três jeitos: Hindi (Latin) para hindi escrito em letras latinas com INT./EXT. do Fountain em inglês (`hi-Latn`), Hindi (Devanagari) para cabeçalhos escritos como os roteiros em hindi os escrevem, `घर का आँगन/रात/बाहर`, com INT./EXT. ainda lidos (`hi-Deva`), e Hindi (both) para um ou outro, ou os dois (`hi`). Editar > Idioma do Roteiro… os escolhe, e um arquivo chamado como `scene.eo.fountain` ou `scene.hi-Deva.fountain` diz seu próprio idioma (um pacote o guarda dentro; veja [Formatos de Arquivo](formats.md#a-script-in-another-language)).

### Cabeçalhos de cena forçados

Um ponto final no início faz qualquer linha virar cabeçalho. Dois pontos finais não: `...` continua ação.

```
.FLASHBACK

.THE ROOF OF THE WORLD
```

### Números de cena

Um número entre sinais `#` no fim do cabeçalho é o número da cena. O Fountain permite qualquer rótulo, não só dígitos.

```
INT. KITCHEN - NIGHT #12#

EXT. GARDEN - DAY #12A#

INT. HALL - DAY #I-1-A#
```

Produção > Travar Números de Cena escreve isso para cada cena. Veja [Números de cena e travas](#scene-numbers-and-locks) abaixo.

## Ação

Qualquer parágrafo que não é outra coisa é ação. Quebras de linha e linhas em branco são mantidas como digitadas.

```
Anna stands at the window. She does not turn round.

Behind her, the kettle starts to whistle.
```

Um ponto de exclamação no início força ação, para uma linha que de outro jeito seria lida como nome ou cabeçalho:

```
!BANG. The door slams.
```

## Personagens e diálogo

Uma linha em maiúsculas com uma linha em branco antes dela e texto logo abaixo é um nome de personagem. As linhas abaixo dele são o diálogo, até a próxima linha em branco. Uma linha de dois espaços mantém a fala andando: uma linha em branco dentro dela.

```
ANNA
Is it still raining?

TOM
It never stops here.
```

### Roteiros sem maiúsculas

Hebraico, árabe, chinês e japonês não têm maiúsculas, então seus nomes são lidos pelas regras do idioma do roteiro (a configuração do Lexington, `[Languages]`): um nome na lista de personagens do roteiro (a aba Personagens), um nome com um parentético logo abaixo dele, com uma das extensões do idioma (`张三（画外音）`), ou um que volta como nome mais de uma vez; em árabe, do jeito do Hekaya, um nome depois do seu primeiro `@`. Formato > Personagem numa linha que as regras não leriam como nome põe o nome na lista de personagens (um Desfazer retira os dois); num arquivo Hekaya (`.hekaya`) ele escreve `@`. Os cabeçalhos também podem acompanhar as ordens de palavras próprias do idioma (`场景1 咖啡馆 日 内`, `18. GERICHTSSAAL INNEN/TAG`), e as transições, suas palavras (`- قطع -`, `淡出`).

### Nomes de personagem forçados

Um `@` no início faz a linha virar nome, mesmo com letras minúsculas nele. Use-o para nomes como McBride, e para roteiros sem maiúsculas (hebraico, árabe, chinês).

```
@McBRIDE
You're late.
```

### Extensões

O que segue o nome entre parênteses é sua extensão: V.O., O.S., CONT'D e assim por diante.

```
ANNA (V.O.)
I left the next morning.
```

### Parentéticos

Uma linha entre parênteses dentro de uma fala é um parentético.

```
TOM
(quietly)
Don't.
```

### Diálogo duplo

Um `^` depois do segundo nome imprime as duas falas lado a lado.

```
ANNA
Now!

TOM ^
Now!
```

Uma fala e sua tradução lado a lado são diálogo duplo com o mesmo nome dos dois lados:

```
MARA
(in Esperanto)
Bonvenon!

MARA ^
(in English)
Welcome!
```

O par conta como uma só fala (a aba Personagens, Detalhes, a Leitura de Mesa, que mostra seu nome uma vez), e um nome marcado `(TRANSLATION)` ou `(SUBTITLE)` como nenhuma fala própria. Em **Configurar Página** (PDF), **Uma fala e sua tradução: o nome uma vez** imprime o nome uma vez sobre as duas colunas, e **Parentético comum do diálogo duplo** imprime um parentético que os dois lados têm no meio, uma vez, atravessando as duas colunas. O nome uma vez é a escolha do próprio roteiro: um PDF que imprime suas traduções sob um só nome (como alguns roteiros traduzidos fazem) é importado com isso ligado, e Configurar Página o desliga para aquele roteiro. Um .accolade guarda a escolha no seu info.json, qualquer outro arquivo neste computador. Alterado em Configurar Página, ele também é o padrão para roteiros sem escolha própria, que é a configuração `DualNames` do Lexington; o parentético comum é o `ParenMerge` do Lexington, então o comando `lexington` imprime do mesmo jeito, e uma importação de PDF lê um parentético comum de volta pela mesma configuração.

### Letra de música

Uma linha que começa com `~` é uma letra de música.

```
~Row, row, row your boat
~Gently down the stream
```

## Transições

Uma linha em maiúsculas que termina em `TO:`, com linhas em branco em volta dela, é uma transição. Qualquer outra transição precisa de um `>` no início; o Accolade o adiciona quando você aperta Enter depois de FADE OUT. e afins.

```
CUT TO:

> FADE OUT.
```

## Texto centralizado

Uma linha entre `>` e `<` é centralizada.

```
> THE END <
```

## Ênfase

- `*italic*`
- `**bold**`
- `***bold italic***`
- `_underlined_`

Ctrl+B, Ctrl+I e Ctrl+U põem as marcas em volta da seleção.

## Quebras de página

Uma linha de três ou mais sinais `=` começa uma página nova.

```
===
```

## Notas

Texto entre colchetes duplos é uma nota. Nunca é impresso. Pode ficar dentro de uma linha ou ocupar linhas próprias.

```
Anna opens the letter. [[Check the date on it.]]

[[Maybe this scene goes before the funeral.]]
```

O Accolade dá a algumas notas um significado próprio: cores e vínculos com a fonte. Veja [Marcação própria do Accolade](#accolades-own-markup).

## Boneyard

Texto entre `/*` e `*/` fica de fora do roteiro por completo: não é impresso nem contado. Use-o para cenas que você cortou mas quer guardar.

```
/*
INT. CELLAR - NIGHT

A scene that did not make it.
*/
```

## Seções

Linhas que começam com `#` são seções: atos, sequências, capítulos. Mais sinais `#` fazem um nível mais fundo. Elas aparecem no esquema e nos cartões, nunca na impressão. [Estrutura](structure.md) mostra como planejar com elas.

```
# ACT ONE

## The flood
```

## Sinopses

Uma linha que começa com `=` é uma sinopse. A primeira sob uma seção ou cabeçalho de cena é a dele próprio; uma sozinha mais abaixo é um beat ou um momento planejado, uma linha própria no esquema e um cartão próprio (veja [Estrutura](structure.md)). Não impressa.

```
= Anna decides to leave.
```

## Marcação própria do Accolade

Tudo abaixo é Fountain comum: notas e boneyard. Outros apps de Fountain (Highland, Beat, Slugline, Fade In, ou o editor Zed com sua extensão Fountain) abrem o arquivo e simplesmente não imprimem isso. O Accolade lê mais nisso.

### Cores de cena e seção

Uma nota de cor numa linha de cabeçalho ou seção dá a ela essa cor no esquema, nos cartões e, se você pedir, na exportação. É escrita do jeito que o Beat escreve. Formato > Cor da Cena ou Seção… (Ctrl+Shift+L) a coloca.

```
INT. KITCHEN - NIGHT [[red]]

# ACT TWO [[color blue]]

EXT. FIELD - DAY [[#ff8800]]
```

As cores nomeadas são red, blue, green, pink, magenta, gray, purple, cyan, teal, yellow, orange e brown. Uma cor hexadecimal como `#ff8800` também funciona.

Outras notas num cabeçalho, como `[[London]]`, são etiquetas: a caixa de diálogo Exportar pode imprimir só as cenas com uma etiqueta ou uma cor.

### Vínculos com a fonte

Quando você adapta uma história, uma nota que começa com `from:` vincula uma cena à passagem da fonte de onde ela vem. O Accolade escreve a forma Text Fragment dos navegadores: as primeiras palavras da passagem, depois suas últimas palavras após uma vírgula, o mínimo de cada uma que encontre aquela passagem e nenhuma outra.

```
INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

Um vínculo pode nomear um arquivo na frente, `[[from: story.md#:~:text=…]]`, e palavras logo antes ou depois da passagem, para distinguir duas passagens parecidas. A forma antiga, as primeiras palavras da passagem entre aspas, ainda é lida:

```
[[from: "She opened the door to the garden and…"]]
```

Adaptação > Atualizar Vínculos com a Fonte reescreve vínculos antigos na forma nova. Mais em [Adaptando uma História](adapting.md#links).

### Quadros do storyboard

Um quadro do storyboard é uma nota sozinha na sua linha, abaixo da linha que ele mostra, na notação do Storyboard Fountain (para outros programas o manterem):

```
The boats come in, one by one.
[[board: assets/boats.png, duration: 2.50, continued: true]]
```

O arquivo da imagem fica ao lado do roteiro ou no seu pacote (na pasta que uma nota `[[dataPath: boards]]` nomeia, se o roteiro tiver uma); `duration` é em segundos; `continued` diz que o quadro continua a partir do anterior. No editor, um quadro é um chip — sua miniatura e nome; o cursor entra nele para mostrar a nota, um toque mostra a imagem grande, o chip de uma imagem faltando fica na cor de aviso. **Formato > Quadro do Storyboard…** (aba Escrever, o botão de imagem) escolhe uma imagem, copia-a para o `assets/` do pacote (ou uma pasta `Name.assets/` ao lado do roteiro) e escreve a nota abaixo da linha do cursor. **Configurar Página > Imprimir quadros do storyboard** (PDF, desligado no início) os imprime abaixo de suas linhas, com duas polegadas de altura, nunca divididos entre páginas.

Os quadros do Storyboarder também são lidos, nunca escritos: ele numera cada cabeçalho `#3-x2k9q#` e guarda os quadros de uma cena em `storyboards/Scene-3-…-x2k9q/` ao lado do roteiro. Um cabeçalho com quadros tem um chip no seu número — o primeiro quadro e quantos são; um toque mostra todos, com seus planos, tempos e texto.

### Números de cena e travas

Uma vez que você trava os números de cena (Produção > Travar Números de Cena), cada cabeçalho carrega seu número, e uma vez que o roteiro é emitido, uma cena escrita depois entre 10 e 11 ganha 10A (ou A11, como Preferências > Produção diz); antes da primeira emissão, o PDF mostra a letra e a emissão a escreve. Números são rótulos: o Accolade só continua contando a partir de números como 10, 10A ou A11, e deixa qualquer outro rótulo (`#I-1-A#`, `#PROLOGUE#`) exatamente como está.

### Cenas OMITTED

Produção > Omitir Cena mantém o número de uma cena cortada num roteiro travado. O cabeçalho vira OMITTED, e a cena vai para um boneyard logo abaixo dele, para Produção > Restaurar Cena poder trazê-la de volta.

```
.OMITTED #12#

/* Omitted 12
INT. KITCHEN - NIGHT #12#

Anna makes tea.
*/
```

Cada cena omitida mantém seu próprio cabeçalho no texto. Imprimir uma sequência delas como uma só linha ("12-14 OMITTED") é uma configuração, escolhida em Produção > Renumerar Cenas… e guardada no bloco Production.

### Blocos finais

No fim do roteiro, o Accolade guarda até cinco blocos de boneyard. Cada um começa com `/*` e seu nome na primeira linha.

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

- **Production** guarda a trava dos números de cena, a revisão atual, a trava das páginas e a configuração de impressão de OMITTED.
- **Adaptation** guarda as passagens que você cortou de propósito e o que o Accolade aprendeu enquanto você adaptava: nomes, lugares, vínculos pulados.
- **Characters** é a lista de personagens (Exibir > Personagens): um nome no início de uma linha, sua nota depois de dois-pontos, e abaixo dele, indentados, os campos `age:`, `look:`, `arc:`, `actor:` e `photo:` (a foto do elenco: **Escolher Foto…** na página do personagem mantém a imagem com o roteiro, e a lista de Personagens a mostra ao lado do nome) e mais linhas da nota. Um nome sozinho é um personagem sem nada escrito ainda. Os nomes mantêm as maiúsculas e minúsculas com que são escritos, então uma lista de nomes em letras pequenas também funciona; um nome de personagem combina com sua entrada em qualquer caixa.
- **Fix-Up** guarda as regras que Editar > Corrigir Linhas Como Esta… aplicou a um roteiro importado, uma por linha (`heading: Scene <number> - <text> → <text> #<number>#`), para aplicar de novo depois de uma reimportação ([Corrigindo um Roteiro Importado](fixing-imports.md)).
- **Source** guarda a própria história, quando você escolhe Adaptação > Manter a Fonte no Roteiro. Senão, a fonte vive ao lado do roteiro ou no pacote.
- **Notes** guarda as notas soltas: notas sobre o roteiro inteiro, não ligadas a um lugar. O painel Notas (Exibir > Notas) as lista por último, um parágrafo cada; seu botão **Soltas** adiciona uma.

Notes sempre vem por último. O Accolade põe um bloco novo de Production, Adaptation, Characters ou Fix-Up logo depois do roteiro e o bloco Source logo antes de Notes, e lê os outros em qualquer ordem. Você pode ler e editar os blocos à mão; linhas que o Accolade não conhece são mantidas.

Outros apps ignoram os blocos, mas eles viajam com o arquivo. Para entregar o roteiro sem eles, use Arquivo > Exportar Fountain Limpo… (veja [Formatos de Arquivo](formats.md#clean-fountain)).

### Etiquetas da decupagem

As etiquetas da decupagem não são escritas no roteiro. O Accolade as guarda num arquivo ao lado dele (num pacote, ou na sua própria pasta de dados), encontradas de novo pelas suas palavras. Veja [Produção](production.md#breakdown).

## Editar Fountain em outro lugar

Um roteiro Fountain é texto puro, então qualquer editor pode abri-lo, e o Accolade o lê de volta como foi deixado. Alguns que conhecem Fountain:

- **Zed** — instale a extensão **Fountain** pelo painel de extensões do Zed (ela está no registro oficial do Zed; código em [github.com/LaPingvino/zed-fountain](https://github.com/LaPingvino/zed-fountain)) para destacar cabeçalhos, nomes, diálogo, transições e notas.
- **Highland**, **Beat**, **Slugline**, **Fade In** — apps de roteiro que abrem arquivos .fountain.
- **[Porcupine](https://porcupine.oli.digital/)** — um app gratuito de roteiro no navegador; os roteiros são Fountain, guardados no armazenamento local do navegador.
- **[Better Fountain](https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain)** — uma extensão do Visual Studio Code para escrever Fountain, com prévia e exportação.

Os blocos próprios do Accolade no fim viajam com o arquivo e outros apps os deixam em paz. Para entregar um roteiro sem eles, use Arquivo > Exportar Fountain Limpo… (veja [Formatos de Arquivo](formats.md#clean-fountain)). Quando uma cópia editada em outro lugar volta, Arquivo > Mesclar Alterações… traz o que mudou (veja [Comparar e Mesclar](merging.md)).
