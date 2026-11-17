# Design notes

## Status

| Item                        | Status                                                                        |
| --------------------------- | ----------------------------------------------------------------------------- |
| Brief (`BRIEF.md`)          | Written                                                                       |
| First Claude Design round   | **Pending**: run the brief through Claude Design and drop the export in `export/` |
| Tokens / components in code | Built to the brief's direction (dark card-table); to be reconciled with the export |

## Handoff checklist

1. Feed `BRIEF.md`, `docs/protocol.md` and the fixtures to Claude Design.
2. Export HTML/CSS/assets to `design/export/`.
3. Map the exported variables onto `web/src/styles/tokens.css` (keep the token names stable).
4. Compare against `/dev/gallery` and iterate.
