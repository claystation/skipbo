# The look of Clays Cijfer Polonaise

Boards: [`export/rummikub-v1.html`](export/rummikub-v1.html). Open it in a browser; it needs nothing else. Status: **approved by the owner on 2026-12-25**.

## Direction

- **Carnival party.** Sunny yellow, pink and teal in daylight, the opposite of the dark Skip-Bo table.
- **A run is a polonaise.** Tiles with party hats and striped tights dance in line, hands on the shoulders of the tile in front. They appear on the landing page and for the winner, never on the table.
- **The party stays at the edges.** Bunting, streamers and confetti frame the screen. The board in the middle is one plain colour.
- **Thick plum outlines and solid bottom edges** on everything you can press. No glass, no glow.

## How it is built

All sizes of a tile follow from its width `w`, so one component covers every size.

| Part        | How                                                                                                                                                    |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Tile        | `w` × 1.32`w`, radius 0.2`w`, cream face, a solid 0.1`w` lower edge. Number in Fredoka 700 at 0.7`w` (two digits 0.64`w`), shape of 0.27`w` below it.  |
| Shapes      | black ■, blue ●, orange ▲, red ◆, joker ★. The number uses `--tile-<colour>`, the shape `--tile-<colour>-mark`, except orange: there the shape uses `--tile-orange` too.                           |
| Joker       | Our own drawing: a carnival mask in pink and teal with two feathers. It has no face.                                                                   |
| Back        | Pink harlequin diamonds inside a cream border.                                                                                                         |
| Picked up   | Raised 0.26`w`, tilted 3 degrees, plum outline.                                                                                                        |
| Just placed | Teal inner edge **and** a star on the corner.                                                                                                          |
| Set         | Tiles 2 px apart (1 px on a phone), sets at least 18 px apart (8 px on a phone). A set wider than the board continues on a second line inside the set. |
| Set states  | Can take the picked-up tiles: teal outline. Not valid: dashed outline, warning icon and "Not a set yet".                                               |
| Rack        | Teal painted planks, two ledges (`--rack-lip` with `--rack-ledge` below), a pink and yellow diamond trim, bare wood at the bottom.                     |
| Buttons     | One pink button per screen in Titan One; the others white with a plum outline.                                                                         |

**Sizes.** Large 54 px on the desktop rack, medium 48 px on the desktop table, small 32 px on a phone table or when the desktop board is full. The rack on a phone uses 42 px: two rows of seven.

**Layout.** Desktop: header, opponents, board, then sort and pool, rack, and actions side by side. Phone: header, opponents with the pool, board, rack, actions.

**Motion.** Played tiles hop in over 420 ms, 60 ms apart; shorten the gap for big plays so that 14 tiles are done within 1.5 s. The winner's line dances across once and then stands still. Reduced motion: no hop and no dance, the star stays.

## Decisions

- **Fonts:** Titan One (display) and Fredoka (text and tile numbers), both SIL OFL 1.1, Latin subsets, 39 KB together. Manrope and Bodoni Moda are not used in this game.
- **Orange numbers are a deep orange**, because bright orange is not readable on cream. The triangle has the same deep orange as the number (owner, 2026-12-26); the bright one is only for party clothes.
- **Red leans to crimson**, which keeps it apart from orange with red-green colour blindness. Colour difference (CIE76) between the two numbers: 45 normal, 32 deuteranopia, 46 protanopia.
- **Pink and teal carry the interface**, so buttons and outlines are not mistaken for a tile colour.
- **The theme is light only.** Set `color-scheme: light`.
- Tokens from `tokens.css` that are not listed here keep their value, including all `--motion-duration-*`. The card, Skip-Bo and show-stage tokens are not used.

## Tokens

New names are only `--tile-*` and `--rack-*`.

| Token                      | Value                                                          |
| -------------------------- | -------------------------------------------------------------- |
| `--color-bg-0`             | `#ffb91f`                                                      |
| `--color-bg-1`             | `#ffcb3d`                                                      |
| `--color-bg-2`             | `#ffeebc`                                                      |
| `--color-surface-1`        | `#fff7e0`                                                      |
| `--color-surface-2`        | `#ffffff`                                                      |
| `--color-surface-3`        | `#ffe9f1`                                                      |
| `--color-surface-solid`    | `#fffaf0`                                                      |
| `--color-overlay`          | `rgba(58,18,48,.62)`                                           |
| `--color-border`           | `rgba(58,18,48,.2)`                                            |
| `--color-border-strong`    | `#3a1230`                                                      |
| `--color-text`             | `#3a1230`                                                      |
| `--color-text-muted`       | `#66324f`                                                      |
| `--color-text-faint`       | `#74405e`                                                      |
| `--color-text-inverse`     | `#fffaf0`                                                      |
| `--color-accent`           | `#c2186a`                                                      |
| `--color-accent-strong`    | `#9c0f53`                                                      |
| `--color-accent-deep`      | `#7a0a40`                                                      |
| `--color-on-accent`        | `#ffffff`                                                      |
| `--color-accent-glow`      | `rgba(194,24,106,.45)`                                         |
| `--color-accent-glow-soft` | `rgba(194,24,106,.16)`                                         |
| `--color-focus`            | `#1257c9`                                                      |
| `--color-info`             | `#0f4cb0`                                                      |
| `--color-info-bg`          | `#e2ecff`                                                      |
| `--color-danger`           | `#9b1022`                                                      |
| `--color-danger-bg`        | `#ffe3df`                                                      |
| `--color-success`          | `#0a6650`                                                      |
| `--color-success-bg`       | `#d8f5e8`                                                      |
| `--color-warning`          | `#7d4300`                                                      |
| `--color-warning-bg`       | `#ffe5bd`                                                      |
| `--color-seat-0`           | `#c2186a`                                                      |
| `--color-seat-1`           | `#0b766d`                                                      |
| `--color-seat-2`           | `#6b3fc4`                                                      |
| `--color-seat-3`           | `#4d6600`                                                      |
| `--color-on-seat`          | `#ffffff`                                                      |
| `--tile-face`              | `#fffaf0`                                                      |
| `--tile-face-lo`           | `#fbf0da`                                                      |
| `--tile-edge`              | `#dcae66`                                                      |
| `--tile-line`              | `#c08d45`                                                      |
| `--tile-black`             | `#231a26`                                                      |
| `--tile-blue`              | `#1257c9`                                                      |
| `--tile-orange`            | `#b84e00`                                                      |
| `--tile-red`               | `#a80039`                                                      |
| `--tile-black-mark`        | `#231a26`                                                      |
| `--tile-blue-mark`         | `#1257c9`                                                      |
| `--tile-orange-mark`       | `#f07800`                                                      |
| `--tile-red-mark`          | `#cf0f3c`                                                      |
| `--tile-joker-1`           | `#c2186a`                                                      |
| `--tile-joker-2`           | `#0b766d`                                                      |
| `--tile-back-1`            | `#c2186a`                                                      |
| `--tile-back-2`            | `#dd4c8f`                                                      |
| `--tile-fresh`             | `#0b766d`                                                      |
| `--tile-selected`          | `#3a1230`                                                      |
| `--tile-ratio`             | `1.32`                                                         |
| `--tile-w-sm`              | `32px`                                                         |
| `--tile-w-md`              | `48px`                                                         |
| `--tile-w-lg`              | `54px`                                                         |
| `--rack-paint`             | `#0f8c81`                                                      |
| `--rack-paint-lo`          | `#0b766d`                                                      |
| `--rack-ledge`             | `#075a53`                                                      |
| `--rack-lip`               | `#2bab9e`                                                      |
| `--rack-trim-1`            | `#ffcb3d`                                                      |
| `--rack-trim-2`            | `#c2186a`                                                      |
| `--rack-wood`              | `#c98b4a`                                                      |
| `--font-display`           | `'Titan One','Arial Rounded MT Bold','Arial Black',sans-serif` |
| `--font-show`              | `'Titan One','Arial Rounded MT Bold','Arial Black',sans-serif` |
| `--font-body`              | `'Fredoka','Arial Rounded MT Bold',system-ui,sans-serif`       |
| `--radius-xs`              | `6px`                                                          |
| `--radius-sm`              | `10px`                                                         |
| `--radius-md`              | `14px`                                                         |
| `--radius-lg`              | `20px`                                                         |
| `--radius-xl`              | `30px`                                                         |
| `--shadow-panel`           | `0 5px 0 rgba(58,18,48,.16)`                                   |
| `--shadow-toast`           | `0 6px 0 rgba(58,18,48,.25)`                                   |
| `--shadow-button`          | `0 5px 0 var(--color-accent-deep)`                             |
| `--shadow-focus`           | `0 0 0 3px #fff,0 0 0 6px var(--color-focus)`                  |
| `--motion-ease-spring`     | `cubic-bezier(.34,1.7,.5,1)`                                   |

## Measured contrast

| Text                    | On                   | Contrast |
| ----------------------- | -------------------- | -------- |
| `--tile-black`          | `--tile-face`        | 16.1:1   |
| `--tile-blue`           | `--tile-face`        | 6.2:1    |
| `--tile-orange`         | `--tile-face`        | 4.8:1    |
| `--tile-red`            | `--tile-face`        | 7.4:1    |
| `--tile-orange`         | `--tile-face-lo`     | 4.5:1    |
| `--color-text`          | `--color-bg-0`       | 9.3:1    |
| `--color-text`          | `--color-bg-2`       | 13.9:1   |
| `--color-text-muted`    | `--color-bg-2`       | 8.5:1    |
| `--color-text-muted`    | `--color-surface-1`  | 9.1:1    |
| `--color-text-faint`    | `--color-surface-2`  | 7.9:1    |
| `--color-on-accent`     | `--color-accent`     | 5.7:1    |
| `--color-accent-strong` | `--color-surface-1`  | 7.5:1    |
| `--color-info`          | `--color-info-bg`    | 6.5:1    |
| `--color-danger`        | `--color-danger-bg`  | 6.9:1    |
| `--color-success`       | `--color-success-bg` | 5.9:1    |
| `--color-warning`       | `--color-warning-bg` | 6.4:1    |
| `--color-on-seat`       | `--color-seat-0`     | 5.7:1    |
| `--color-on-seat`       | `--color-seat-1`     | 5.4:1    |
| `--color-on-seat`       | `--color-seat-2`     | 6.7:1    |
| `--color-on-seat`       | `--color-seat-3`     | 6.5:1    |
