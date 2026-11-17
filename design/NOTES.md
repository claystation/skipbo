# Design notes

## Status

| Item                        | Status                                                          |
| --------------------------- | --------------------------------------------------------------- |
| Brief (`BRIEF.md`)          | Written                                                         |
| First Claude Design round   | **Done**: `export/Skip-Bo-design-v1.html`                       |
| Tokens / components in code | Ported from the export in the components PR (`web/src/styles/`) |

## The export

`export/Skip-Bo-design-v1.html` is a single bundled page (about 9 MB, fonts embedded). It contains 17 boards, each an iframe whose HTML is stored gzip+base64 in a `__bundler/manifest` script block:

- Screens: landing, lobby (host), game over, table (2p your turn, 2p waiting, 3p, 4p, pile cleared, disconnected/away), reconnecting and error states.
- Mobile (360px): landing, lobby (guest), table (4 players).
- Components: cards, piles and hand, opponents/turn/toasts.
- Tokens.

Open it in a browser to review. Each board embeds three stylesheets: `tokens.css`, `components.css` and `screens.css`. The app's stylesheets are lifted from those.

## Design decisions worth knowing

- **Direction:** dark brass-and-felt card table, glass panels. Light theme exists as tokens only and is not designed screen by screen.
- **Fonts:** Bodoni Moda (display) and Manrope (body), both SIL OFL. The app self-hosts the Latin subset.
- **Card values never rely on colour alone:** three value groups (1-4, 5-8, 9-12) each pair an ink colour with a glyph shape (diamond, circle, triangle) and a band pattern (dotted, striped, hatched). Skip-Bo is a purple card with a star.
- **Seats:** four seat colours, always paired with a name and initial.
- **Layout adapts with a container query** on the `.sb-app` root (name `sb`, breakpoint 600px), not a viewport media query. The root needs an explicit width and height.
- **Reduced motion:** all `--motion-duration-*` tokens collapse to ~0 and keyframes are dropped; events always also produce a toast.

## Open questions

- Light theme screens are not designed.
- Sound, rematch flow and the in-game menu are not covered by this round.
