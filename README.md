# Accolade

**Try it in your browser:** [lapingvino.github.io/accolade/web](https://lapingvino.github.io/accolade/web/), the same editor, with nothing to install; your scripts stay on your computer.

![The script with the ribbon, its pages beside it](screenshots/main.png)
*Writing: the ribbon over the script, its pages beside it in the preview, following each edit.*

![The source story beside the script](screenshots/adapting.png)
*Adapting: the story beside the script, the passages the scene was made from lit.*

![The cards and the outline](screenshots/structure.png)
*Structure: the scenes on cards with their synopses, grouped in sequences, the outline beside.*

![The Table Read](screenshots/tableread.png)
*The Table Read: the scene read line by line, each character in a colour of their own.*

<img src="screenshots/phone.png" width="300" alt="Accolade on a phone">

*On a phone: the Quick ribbon and the script, one column.*

![The main window in the dark](screenshots/main-dark.png)
*And in the dark.*

| | |
|---|---|
| [![A first start](screenshots/start.png)](screenshots/start.png) | [![A Markdown document](screenshots/markdown.png)](screenshots/markdown.png) |
| *A first start: New's script, ready to be written over.* | *Prose: the story as Markdown, its outline and pages beside it.* |
| [![A script in Russian](screenshots/script-ru.png)](screenshots/script-ru.png) | [![A script in Arabic](screenshots/script-ar.png)](screenshots/script-ar.png) |
| *A script in Russian, its scene headings in Russian words.* | *A script in Arabic, right to left, in the editor and on the page.* |

The screenshots above are of the sample script, Chekhov's "A Chameleon" (File > Open Sample),
the story itself as Markdown, and the Russian and Arabic samples (File > Open Sample in another
language); the interface itself is in English. They are made by
`UPDATE_SCREENSHOTS=1 go test -run 'TestReadmeScreenshots$' .`

## About

Accolade is a distraction-free Fountain editor for screenwriters, built with [Fyne](https://fyne.io) in Go. Originally forked from a GTK-based application, Accolade has been completely rewritten to provide faster compilation, better cross-platform support, and easier deployment. It uses lexington as back-end for parsing Fountain and offers a clean, modern user interface optimized for distraction-free writing.

Accolade was migrated from GTK4 to Fyne; see
[FYNE_TRANSITION.md](FYNE_TRANSITION.md) for the background and
[BUILD_STATUS.md](BUILD_STATUS.md) for what works today, how to test it,
and what is still missing.

## Building

### Prerequisites

- Go 1.21 or later
- GCC compiler
- X11 development libraries (Linux only)

On Ubuntu/Debian:
```bash
sudo apt-get install libx11-dev libxrandr-dev libxcursor-dev \
                     libxinerama-dev libxi-dev libgl1-mesa-dev \
                     build-essential pkg-config
```

### Quick Start

The easiest way to build Accolade:

```bash
./build-fyne.sh
```

### Manual Build

```bash
export CGO_ENABLED=1
go mod tidy
go build -v -o accolade .
```

### Using Nix

For development with the included Nix flake:

```bash
nix develop
go build -v -o accolade .
```

## Contributing and releasing

[CONTRIBUTING.md](CONTRIBUTING.md) has the checks every change passes and the release
checklist; every release adds its own upgrade file to `testdata/upgrade/`, which the
tests open with the current build to make sure nothing an earlier release saved is lost.

## License

Accolade is yours under the MIT License ([LICENSE-MIT](LICENSE-MIT)) or the
GNU GPL version 3 or later ([LICENSE-GPL](LICENSE-GPL)), as you choose
(`MIT OR GPL-3.0-or-later`). A few bundled items keep their own licenses:
the Material Design icons (Apache-2.0), the citation styles (CC-BY-SA-3.0)
and the Noto fonts (OFL-1.1). [LICENSING.md](LICENSING.md) lists them, and
the audit behind the MIT offer: Accolade began as a fork of Apostrophe, and
nothing of Apostrophe's is left in the current code.
