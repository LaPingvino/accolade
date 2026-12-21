# Accolade 0.35.0

## Kiosk mode, with a phone as the way in and out

`accolade --kiosk [file]` is for a machine where Accolade is the only program, started by a kiosk session (such as sway or cage) instead of a desktop. Without a file manager or a browser, the phone becomes the way to get scripts in and out, through Quick Share, the sharing built into Android phones:

- **File > Receive from Phone…** makes the machine visible to phones until a transfer is done. Each offer is shown with the PIN the phone shows too, so you know it's yours before you accept. Files are saved in your documents folder under "From phone", and a received script opens straight away.
- **File > Send to Phone…** looks for phones nearby and sends the script as it is on screen.

Both are also in a Phone group on the File tab, and in the terminal version. They only appear in kiosk mode. Quick Share comes from a new library, [quickshare](https://github.com/LaPingvino/quickshare), tried both ways with an Android phone.
