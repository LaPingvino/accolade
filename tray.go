// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"log"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"golang.org/x/image/draw"
)

// The tray icon: Accolade's own, with a new window, and scripts from and to
// a phone (phone_transfer.go) at hand while something else is in front. Not
// in kiosk mode, where nothing shows a tray, nor in the browser.

//go:embed Icon.png
var iconPNG []byte

// trayIconSize is the size the desktops ask for at most; the whole
// icon would go over D-Bus as a megabyte.
const trayIconSize = 64

// trayIcon is Icon.png small, its corners rounded: a full square stands out
// between the other icons.
func trayIcon() fyne.Resource {
	src, err := png.Decode(bytes.NewReader(iconPNG))
	if err != nil {
		log.Printf("tray icon: %v", err)
		return nil
	}
	img := image.NewNRGBA(image.Rect(0, 0, trayIconSize, trayIconSize))
	draw.CatmullRom.Scale(img, img.Rect, src, src.Bounds(), draw.Src, nil)
	const radius = trayIconSize / 5
	for y := range trayIconSize {
		for x := range trayIconSize {
			if a := cornerAlpha(x, y, trayIconSize, radius); a < 255 {
				c := img.NRGBAAt(x, y)
				img.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: a})
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		log.Printf("tray icon: %v", err)
		return nil
	}
	return fyne.NewStaticResource("accolade-tray.png", b.Bytes())
}

// cornerAlpha is how much of the pixel at x, y lies in a square of the
// given size with rounded corners, measured at 16 points.
func cornerAlpha(x, y, size, radius int) uint8 {
	in := 0
	for i := range 16 {
		px, py := float64(x)+float64(i%4)/4+0.125, float64(y)+float64(i/4)/4+0.125
		r, s := float64(radius), float64(size)
		dx, dy := max(r-px, px-(s-r), 0), max(r-py, py-(s-r), 0)
		if dx*dx+dy*dy <= r*r {
			in++
		}
	}
	return uint8(in * 255 / 16)
}

// trayWanted: a desktop that may have a tray.
func trayWanted() bool { return !kioskMode && !inBrowser }

// setTray puts the icon in the tray, with its menu.
func (app *Application) setTray() {
	desk, ok := app.fyneApp.(desktop.App)
	if !ok || !trayWanted() {
		return
	}
	desk.SetSystemTrayMenu(app.createSystemTrayMenu())
	if icon := trayIcon(); icon != nil {
		desk.SetSystemTrayIcon(icon)
	}
}

// refreshTray makes the tray's menu again if the scripts it names are not
// the ones open now, or always (another language).
func (app *Application) refreshTray(always bool) {
	desk, ok := app.fyneApp.(desktop.App)
	if !ok || !trayWanted() || (!always && slices.Equal(app.trayNames, app.scriptNames())) {
		return
	}
	desk.SetSystemTrayMenu(app.createSystemTrayMenu())
}

// scriptNames are the open windows' scripts, in the windows' order.
func (app *Application) scriptNames() []string {
	var names []string
	for _, w := range app.windows {
		names = append(names, w.trayName())
	}
	return names
}

// trayName is what the tray calls the window's script.
func (w *MainWindow) trayName() string {
	switch {
	case w.currentFile != "":
		return filepath.Base(w.currentFile)
	case strings.TrimSpace(w.suggestedName) != "":
		return w.suggestedName
	}
	return T("Untitled")
}

func (app *Application) createSystemTrayMenu() *fyne.Menu {
	app.trayNames = app.scriptNames()

	newWindow := fyne.NewMenuItem(T("New Window"), func() { app.newWindow() })

	receive := fyne.NewMenuItemWithIcon(T("Receive from Phone…"), theme.DownloadIcon(), func() {
		if len(app.windows) == 0 { // Preferences or a settings file alone
			app.newWindow()
		}
		app.windows[0].fromTray((*MainWindow).ReceiveFromPhone)
	})
	send := fyne.NewMenuItemWithIcon(T("Send to Phone…"), theme.UploadIcon(), nil)
	switch len(app.windows) {
	case 0:
		send.Disabled = true
	case 1:
		w := app.windows[0]
		send.Action = func() { w.fromTray((*MainWindow).SendToPhone) }
	default: // which script
		send.ChildMenu = fyne.NewMenu("")
		for i, w := range app.windows {
			send.ChildMenu.Items = append(send.ChildMenu.Items,
				fyne.NewMenuItem(app.trayNames[i], func() { w.fromTray((*MainWindow).SendToPhone) }))
		}
	}

	preferences := fyne.NewMenuItem(T("Preferences"), func() { app.showPreferences() })
	about := fyne.NewMenuItem(T("About"), func() { app.showAbout() })
	quit := fyne.NewMenuItem(T("Quit"), func() { app.quit() })

	return fyne.NewMenu(T("Accolade"), newWindow, fyne.NewMenuItemSeparator(), receive, send,
		fyne.NewMenuItemSeparator(), preferences, about, fyne.NewMenuItemSeparator(), quit)
}

// fromTray brings the window forward and runs a command in it. With a
// dialog open there it is only brought forward: that comes first, and a
// transfer under way is not begun twice.
func (w *MainWindow) fromTray(run func(*MainWindow)) {
	if w.app != nil && !slices.Contains(w.app.windows, w) {
		return // closed meanwhile
	}
	w.Show()
	w.fyneWindow.RequestFocus()
	if w.fyneWindow.Canvas().Overlays().Top() != nil {
		return
	}
	run(w)
}
