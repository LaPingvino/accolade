# Accolade 0.39.0

## New

- **Send to Phone and Receive from Phone outside kiosk mode.** Until now only kiosk mode had them. They are in the File menu, behind the ribbon's Open and Output launchers, in the command search and in the terminal. Kiosk mode keeps its large buttons.
- **A better tray icon.** It is Accolade's own icon now, and its menu has New Window, Receive from Phone, Send to Phone (with several scripts open, you choose which one), Preferences, About and Quit. Kiosk mode has no tray icon.

## Fixes

- A page breaks setting that Accolade does not know (`export-pagination` in the settings file) stopped every export. The script format's own page breaks are used then.
- The tray menu could stay as it was at the start, with Send to Phone greyed out while a script was open.

## For developers

- Fyne is the fork's `develop` branch now, which can also draw its windows on Plan 9, and on Windows without OpenGL (build tag `gdi`). Accolade recognises Plan 9's screen; building it there still needs a change to pion/ice.
- The race detector runs at night and for releases instead of on every push, and a few long tests are off by default (`ACCOLADE_LONG=1` runs them, as CI does): docs/TESTSPEED.md.
- The tests no longer read the settings of the person running them, and a new one opens, exports and saves a script with random settings.
