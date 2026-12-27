# Clays Spellen Planeet

Multi-game platform. Games include Skip-Bo and Rummikub.
On screen Skip-Bo is called "Clays SkipBo Paradijs" and Rummikub "Clays Cijfer Polonaise".

## Project facts
- Stack: Go 1.24 WebSocket server, React 19 + TypeScript + Vite in `web/` (Node 22), plain CSS, embedded into one binary and Docker image. No database.
- Run locally: `make run` (server on :8080), and in a second terminal `cd web && npm ci && npm run dev`; open the URL that Vite prints.
- Run tests: `make test` (Go) and `cd web && npm test` (web); `make e2e` plays full games in real browsers.
- Build and lint: `cd web && npm run build && cd .. && git checkout web/dist/.gitkeep && make build` (web first, the binary embeds it); `make lint` and `cd web && npm run lint && npm run format:check && npm run typecheck`.
- Where games live: rules in `internal/games/<id>/`, UI in `web/src/games/<id>/`, with ids `skipbo` and `rummikub`; adding a game is in `docs/PLATFORM.md`.

## Starting a thread
- Read docs/HANDOFF.md first, if it exists.
- Work on one feature or milestone per thread.

## Delegation
- The orchestrator plans, delegates and reviews. It does not read
  large files or logs itself.
- Use scout to find code, runner for tests and small edits, builder
  for feature work. Do not use other subagents for these jobs.
- Run at most 2 subagents at a time.
- Give each subagent one complete task with exact file paths and
  acceptance criteria. Do not split work into tiny pieces.
- Subagents reply in max 10 lines: result, files changed, blockers.
  Longer details go in docs/notes/.
- Very small changes: just make them, without a subagent.
- If a subagent fails twice, stop and report. Do not loop.

## Working style
- Read only what the task needs. Search before opening files.
- Make targeted edits. Do not rewrite whole files.
- Show only failures from tests, builds and logs.
- Keep replies short. Do not repeat code that is already in the files.
- Ask before adding a dependency or changing the architecture.

## Hard rules

- **Never leak hidden information.** Anything sent to a client goes through the game's `ViewFor(seat)`. Do not serialize a full `Game`, other players' hands or racks, the order of the draw pile or pool, or hidden stock cards. One deliberate exception: once a game is over, `result` (stats and awards, see `docs/protocol.md`) may carry counts derived from hands (wilds left in hand, turns with nothing playable) and, for Rummikub, scores and counts from racks, never the cards or tiles themselves.
- **Clients send intents; the server decides.** The engine validates every move against its own state and never trusts cards or tiles the client claims to have. Rummikub clients send ids of tiles they can see; the server checks them against the table and their rack.
- **Wire-format changes touch four places together:** `internal/protocol/protocol.go` (source of truth), `docs/protocol.md`, `web/src/protocol/types.ts` (hand-written mirror), and fixtures (`go test ./internal/protocol -update`, then commit the diff in `web/src/protocol/fixtures/`). Bump `protocol.Version` only for breaking changes; additive fields/events are not breaking and clients must ignore unknown ones. The server itself rejects unknown fields.
- **Room state lives on the room goroutine.** Don't read or mutate it from connection goroutines; use `Session` / `Room.exec`. `Sender.Send` must never block.
- **Don't hand-edit** `CHANGELOG.md`, `.release-please-manifest.json` or version numbers; release-please owns them.
- Don't read or edit the files in `design/export/` (one is about 9 MB). Use [DESIGN.md](DESIGN.md) and `web/src/styles/`.
- **PR titles are Conventional Commits** (`feat(web): ...`); CI checks them and only `feat`, `fix` and `perf` cut a release. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Visual work
- Follow DESIGN.md. When a look is agreed, record it there in words,
  so the screenshots are not needed again.

## Ending a milestone
1. Have runner run the tests.
2. Update docs/HANDOFF.md, max 40 lines: what is done, what is next,
   key decisions, known problems. Replace old content, do not append.
3. Stop and wait. Do not start the next milestone.

## Compact instructions
When compacting, keep the current goal, decisions, changed files and
open problems. Drop logs, file contents and failed attempts.

## Where to look
Open these only when the task needs them.
- Architecture, all commands (one test, e2e, fixtures), conventions, gotchas: [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)
- How a game plugs in: [docs/PLATFORM.md](docs/PLATFORM.md)
- Rummikub rules: [docs/rummikub.md](docs/rummikub.md)
- Wire protocol, error codes, limits: [docs/protocol.md](docs/protocol.md)
- Deployment: [docs/deployment.md](docs/deployment.md); server flags: [README](README.md)
- The `CLAUDE.md` in a folder you work in (`web/`, `e2e/`, `internal/room/`, `internal/server/`, `internal/games/<id>/`)
