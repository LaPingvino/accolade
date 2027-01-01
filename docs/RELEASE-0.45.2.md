# Accolade 0.45.2

## JPEG 2000 (`JPXDecode`) & Layered MRC Scans

- **Pure-Go JPEG 2000 decoding:** Scanned PDFs using `JPXDecode` (via vendored `smartcard-go/jpeg2000` in InQuire `a4c06d0`) now decode directly on desktop and web instead of stopping as unreadable.
- **Internet Archive MRC 1-bit `SMask` fix:** Layered scans with a `JPXDecode` foreground and a 1-bit `JBIG2Decode` soft mask now render as black ink on white paper rather than inverted white-on-black, allowing built-in OCR to read them cleanly.

## OCR & Engine Updates

- **`tompouce v0.23.0` & Lexington `d497851`:** Updates Lexington (with `ocrwasm`/`gogosseract`/`wazero` removed in favour of pure-Go `tompouce` OCR and `-changed` ADR timing support), InQuire (`a4c06d0`, including host-owned fonts via `hostfonts/courierbadi` + `hostfonts`, compressed PDF object streams, and valid `TJ` merging for adjacent small-caps letters), and `tompouce v0.23.0`.
- **Licensing & help docs:** Updates [LICENSING.md](../LICENSING.md) for host-provided fonts and the removal of `gogosseract`, and refreshes the Lexington help pages for the updated OCR and `-changed` flags.
