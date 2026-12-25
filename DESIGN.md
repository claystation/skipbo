# Design

The agreed looks, in words. Read only the part for the screen you work on. Record a new agreed look here, or in a file in `design/` that this page links to.

## Every screen
- All colours, fonts, spacing and motion durations are tokens (`web/src/styles/tokens.css`). Don't hard-code values.
- Each game has its own theme under `.sb-app[data-game='<id>']`. Shared parts (buttons, lobby, settings, toasts) stay in `web/src/styles/components.css`.
- Never show a value or state by colour alone; add a shape, pattern, icon or text.
- Text contrast is at least WCAG AA. Nothing scrolls sideways at 360 px.
- Layout follows a container query (breakpoint 600px), not the viewport.
- Reduced motion switches animations off; nothing is told by animation only.

## Clays Spellen Planeet (home page)
- A dark blue to purple night sky with stars and one large, friendly, peach-coloured planet that turns slowly. That is the only ambient motion.
- Each game is one card, and the whole card is a link. The frame is shared; the inside previews that game's own look.
- Code: `web/src/styles/planet.css` and `web/src/screens/PlanetScene.tsx`.

## Clays SkipBo Paradijs (Skip-Bo)
- Classy and dark: a brass-and-felt card table with glass panels.
- Fonts: Bodoni Moda for titles, Manrope for text.
- Details and decisions: [design/NOTES.md](design/NOTES.md). Code: `web/src/games/skipbo/skipbo.css`.

## Clays Cijfer Polonaise (Rummikub)
- Carnival party in daylight: sunny yellow, pink and teal, with thick plum outlines. No glass, no glow.
- The party stays at the edges; the board in the middle is one plain colour.
- Fonts: Titan One for titles, Fredoka for text and tile numbers.
- Full specification (tiles, sizes, layout, motion): [design/RUMMIKUB.md](design/RUMMIKUB.md).
