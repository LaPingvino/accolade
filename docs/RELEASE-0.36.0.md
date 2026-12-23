# Accolade 0.36.0

## New

- **Receive from Phone and Send to Phone in the terminal.** In kiosk mode in a terminal (`accolade --tui --kiosk`), File > Receive from Phone… (`:receive-from-phone`) and Send to Phone… (`:send-to-phone`) move scripts through a phone with Quick Share, as the window does. Receiving makes the machine visible to phones until something arrives or you choose Stop; each offer asks Accept or Decline with the PIN the phone shows too, and a received script opens. Sending lists the phones in sight as they are found; Enter on one sends the script as it is on screen, and the line under the title shows the PIN to accept on the phone and how far the sending is. Escape stops either.

## Fixes

- **Key chords where the ribbon replaces the menu bar.** Ctrl+W, Ctrl+Shift+F and the other command chords now run whatever has the keyboard. They used to go to the focused widget first, and a widget that takes shortcuts kept them (seen on a kiosk machine: no chord did anything, while the Alt key tips worked). A dialog keeps its keys, and a text field its own copy, paste, undo and select all.

## For troubleshooting

- **Key log.** Start Accolade with `ACCOLADE_DEBUG_KEYS=1` to log every key, character and shortcut as it reaches Accolade on the standard error, or with `ACCOLADE_DEBUG_KEYS=/path/to/file` to append it to a file. A line such as `pressed CustomDesktop:Control+W` shows that Ctrl arrived with W; `pressed W` alone shows that it was lost before it reached Accolade.
