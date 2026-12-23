# Accolade 0.36.0

## New

- **Receive from Phone and Send to Phone in the terminal.** In kiosk mode in a terminal (`accolade --tui --kiosk`), File > Receive from Phone… (`:receive-from-phone`) and Send to Phone… (`:send-to-phone`) move scripts through a phone with Quick Share, as the window does. Receiving makes the machine visible to phones until something arrives or you choose Stop; each offer asks Accept or Decline with the PIN the phone shows too, and a received script opens. Sending lists the phones in sight as they are found; Enter on one sends the script as it is on screen, and the line under the title shows the PIN to accept on the phone and how far the sending is. Escape stops either.
