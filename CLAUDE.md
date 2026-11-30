# Notes for working on pixeld

## Cards (`cards/`)

Playlist cards the light draws itself, live at 20 fps, from a small JSON spec sent by the Home Assistant
integration (`ha-govee-pixel-light`, `custom_components/govee_pixel/content.py`). Nothing is a pre-rendered
animation: each frame is drawn from the clock, the spec and deterministic hashes, so scenes keep changing
without Home Assistant sending anything.

- `paint.go`: the float `canvas` (`blend`, additive `glow`, sub-pixel `dot`) and the shared shapes: shaded
  cloud `puff`, `sun`, `moon` at its phase, `rain` / `snow` / `hail`, `bolt`, `gust`, `fog`, text.
- The light is armv7: `int` is 32 bits. Never `int(mix(...)) % n` (negative half the time, an index out of
  range crashes pixeld); use `pick(mix(...), n)` or take `% uint32(n)` first. CI also runs the tests as
  `GOARCH=386`; do the same locally (`GOARCH=386 go test ./cards`).
- Randomness is always `mix(a, b)` / `unit(a, b)` (hashes), never `math/rand`: the same inputs give the same
  frame, which is what makes the scenes stable from frame to frame and testable. Seed with the day
  (`daySeed`), a time window (`int(t / period)`) or a counter to get variety that holds still in between.
- `weather.go`: the live weather scene (`drawSky`, `drawGround`) and its info strip. `layout` (bottom / top /
  overlay) is `w.lay`: draw relative to `w.lay.gy` (the horizon), never the `groundY` constant, so all three
  layouts work. `clock.go` reuses the scene through `drawScene`.
- `festive.go` / `festive_scenes.go`: the festive card (see below).
- New card type: a case in `cards.New`, its name in `Types` (announced in `px/info`; Home Assistant checks
  it before sending that type), and the Home Assistant side (`CARD_KINDS`, `CARD_TYPES`, `OPTIONS`,
  `async_card`, `services.yaml` item types, `strings.json` + `translations/en.json`, the dashboard card's
  `TYPE_ICONS` / editor in `frontend/govee-pixel-playlist-card.js`), and both READMEs.

Look at what you draw: `go run ./cmd/cardpreview -out x.png -frames 4 -step 1s -at 2026-12-08T20:30:00+11:00
'<spec>'` renders an LED-style sheet (read the PNG to check it). Low values are hard to see on the panel:
keep silhouettes clearly darker or lighter than what is behind them. Keep a frame within the cost of the
storm weather scene (`go test ./cards -bench . -run XXX`); the light is a single armv7 core.

## Festive scenes and the elf

`festiveScenes` maps a scene name to `func(c *canvas, s *scene)`; `scene` gives the time (`t`, continuous;
`el`, seconds since the scene came on screen), the local date, `seed` (changes daily), `sleeps` to Christmas
and `visit` (how many times this scene has been shown). `defaultScenes` picks the date's scenes; a spec's
`scenes` overrides it. Pixel art is `c.sprite(rows, x, y, palette, flip, alpha)`.

The elf (`elfScene`): `elfSitting` / `elfHanging` sprites, an `elf(rows, x, y)` helper inside the scene that
adds the eyes (glancing, blinking) and a settling drop with sparkles as the scene starts, and four spots it
moves between on each visit (never seen moving: it only changes place between showings). The owner asks for
scenes matching the real elf's spot of the day during December: add a scene (e.g. `elf_<what>`) or a spot to
`elfScene`, reusing the sprites and helpers, then add the name to `FestiveScenes`, Home Assistant's
`FESTIVE_SCENES` and the dashboard card's `FESTIVE_SCENES`, and document it. A one-day scene can be shown
with the item's `scenes` option, or by date in `defaultScenes`.

When adding a scene: `TestFestiveScenesRender` renders every name in `FestiveScenes` across December dates
and fails if a scene never changes, so register it there.
