# Accolade 0.40.3

## Fixes

- **Plan 9:** opening a file no longer crashes Accolade, messages no longer show through the window, and resizing no longer flashes white. Messages go to /tmp/accolade.log instead.
- The software painter, which Plan 9 and the ReactOS (gdi) build use, no longer crashes on images and shapes that a narrow layout leaves without a size, as in Open File.
- A terminal full of text no longer stops Accolade on Plan 9 while it starts, opens or saves.
