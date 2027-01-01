# Accolade 0.45.0

## Storyboard Views & Animatic Table Read

- **Storyboard dock (`View > Storyboard`):** Browse all storyboard frames in **Grid**, **Timeline** (with running-time clock and duration totals), or **Detail** mode, with live search/filtering, lazy thumbnail loading, debounced script updates, and click-to-jump navigation.
- **Frame viewer navigation:** The storyboard frame viewer now shows the current frame's place (`N/M`) and offers **Previous** / **Next** navigation across the script's frames.
- **Table Read `Frames only`:** Table Read gains a big-picture **Frames only** mode for animatic review alongside the script, with toggling Storyboard off automatically restoring the reading lines.

## Flexible, Importance-Driven Ribbon

- **Responsive ribbon fit:** Desktop ribbon tabs now adapt to the window width using command importance (category, authored position, context boost, and subtle personal usage from the usage stats file) in a stable, monotonic order. Narrower windows demote lower-priority small buttons cleanly into their group's **More** tab (preserving labels and guarding essential actions like Chat, Undo, and Redo), while wider windows (`≥ 1120px`) promote **More** commands out onto the tab.
- **Scroll edge cues:** Tabs that still scroll show left/right edge chevrons that update dynamically when scrolling or switching tabs.

## Pure-Go Desktop OCR (`tompouce v0.16.0`)

- **No Tesseract executable required:** Desktop OCR now uses `tompouce v0.16.0` with local tessdata discovery and the structured read path directly in pure Go, removing the external `tesseract` shell-out and cleanly handling English regional tags (`en-US`, `en-GB`, `en_GB`) via the built-in fallback when no system tessdata is installed.

## Dialog Sizing

- **Readable forms on desktop & phone:** Wide form dialogs (such as Join and Rename) now size comfortably (`560px` / `520px`, capped to the window and phone-safe) with wrapping labels instead of cramped entry fields.
