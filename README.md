<div align="center">
  <a href="https://playshicho.com">
    <img src="web/src/assets/crosscut.svg" alt="Shicho logo" width="60" height="60" />
  </a>
  <h1>Shicho</h1>
  <p>Browser-based Capture Go (Atari Go) with client-side WebAssembly bots and live 2-player rooms.</p>
  <p>
    <a href="https://playshicho.com"><strong>Play at playshicho.com</strong></a>
    &nbsp;&middot;&nbsp;
    <a href="https://github.com/jackdimarco/shicho/actions/workflows/ci.yml">
      <img src="https://github.com/jackdimarco/shicho/actions/workflows/ci.yml/badge.svg" alt="CI status" valign="middle" />
    </a>
  </p>
</div>

<p align="center">
  <img src="docs/gameplay.gif" alt="Shicho Cross-Cut Duel match in the Vermilion theme" width="820" />
</p>

## What is Capture Go?

Capture Go (also called Atari Go) uses the same stone-placement and liberty rules as Go, without territory counting. Stones on the board stay alive as long as they have at least one open adjacent intersection (a liberty). Filling the last liberty of an opponent's stone or connected group removes it from the board, and the first player to reach the capture target wins.

Shicho supports `5x5`, `7x7`, `9x9`, and `13x13` boards, six presets ranging from first-to-1 Atari Go to first-to-10 capture races, empty or Cross-Cut openings, optional Fischer clocks, and three board themes (Vermilion, Jade, and Kintsugi). You can play locally against four bot tiers or open a shareable link for a 2-player match.

## How It Works

A single pure-Go game engine (`internal/engine`) and AI package (`internal/ai`) compile into three separate targets:

```mermaid
flowchart LR
    Core["internal/engine + internal/ai"]
    Core --> Wasm["cmd/wasm (Web Worker)"]
    Core --> Server["cmd/server (WS + SPA)"]
    Core --> Arena["cmd/arena (CLI Benchmarks)"]
    Wasm --> UI["React + TypeScript UI"]
    Server <--> UI
```

### Engine and Browser WebAssembly

The board representation in `internal/engine` is a fixed-size value struct backed by 256-bit (`[4]uint64`) bitsets for chains and liberties. Because copying a board is a plain struct copy with no heap allocations, playouts run directly on the stack. Engine legality, ko handling, and capture logic are checked against an independent BFS reference oracle via randomized fuzzing, and steady-state move/search paths are guarded by zero-allocation tests.

Single-player matches do not send moves to the backend. `cmd/wasm` compiles the Go engine and AI to WebAssembly and runs it inside a dedicated Web Worker (`web/src/worker/engine.worker.ts`) so bot searches never block rendering or input. The Docker build pre-compresses `shicho.wasm` (and static JS/CSS/SVG assets) with gzip level 9, bringing the WASM download from 3.3 MB down to ~0.94 MB while serving it with `Content-Type: application/wasm`.

### Bot AI and Calibration

All four playable bots run Monte Carlo Tree Search (MCTS) inside `internal/ai`. Depending on difficulty, the search enables:

- **Tactical heavy playouts:** rollouts bias toward capturing, escaping atari, and avoiding self-atari instead of uniform random moves.
- **RAVE (Rapid Action Value Estimation):** shares all-moves-as-first win statistics across sibling subtrees so good replies converge in hundreds rather than tens of thousands of simulations.
- **Move priors and a ladder (`shicho`) reader:** seeds new tree nodes with local tactical priors and traces forced single-liberty ladder chases to the board edge or a breaker stone.
- **Root temperature:** samples probabilistically among top-visited moves on lower tiers so matches stay varied and leave punishable mistakes.

Because Capture Go does not have a standard external Elo pool, `cmd/arena` validates bot strength two ways: a multi-core color-swapped round-robin fitted with maximum-likelihood Bradley-Terry ratings (anchored at a uniform `RandomBot = 0` with a 1-ply `GreedyBot` as a mid-ladder reference), and a 16-position tactical puzzle suite (`-puzzles`) covering captures, atari escapes, double atari, snapbacks, liberty races, ladders, nets, and self-atari traps.

Measured on `Standard 9x9` (`9x9`, first to 10, 20 games per pair):

| Tier | Budget | Techniques | Temp | Rel Elo (`Random = 0`) | Puzzles |
| --- | --- | --- | --- | --- | --- |
| **Novice** | 150 playouts (30 ms) | Basic UCT, light playouts, immediate win | `1.0` | `+310` | `5/16` |
| **Club** | 350 playouts (50 ms) | + Threat defense, heavy tactical playouts | `0.45` | `+765` | `8/16` |
| **Strong** | 2,200 playouts (160 ms) | + RAVE, move priors, ladder reader | `0.45` | `+1244` | `13/16` |
| **Master** | 22,000 playouts (550 ms) | Full search + exact ladder reader | `0` | `+1795` | `16/16` |

*(Reference bots in the same round-robin: `Random` at `0` Elo / `1/16` puzzles, and 1-ply `Greedy` at `+1100` Elo / `12/16` puzzles.)*

### Multiplayer Server

`cmd/server` is a single Go binary that serves both the built frontend and live 2-player rooms over WebSockets (`github.com/coder/websocket`). Rooms are ephemeral and stay in memory with no database. Each active room runs its own goroutine (`internal/room`) that owns the authoritative `engine.Board`, turn validation, and Fischer clocks; WebSocket read and write loops talk to the room over channels so matches do not share locks.

When clocks are enabled, they wait to start until both players have made one move, so neither side flags before seeing the board. Players get a reconnect token that restores their seat across page refreshes or brief drops during a 60-second grace pause. The server sends 25-second WebSocket ping keepalives, swaps colors on mutual rematch, cleans up idle rooms automatically, and caps concurrency at 500 active rooms (`503` when full).

## Running Locally

Requires Go 1.24+ and Node 24+.

### With Docker

```bash
docker build -t shicho .
docker run --rm -p 8080:8080 shicho
```

Open `http://localhost:8080`.

### Native Build

```bash
go test ./...
GOOS=js GOARCH=wasm go build -o web/public/shicho.wasm ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/public/wasm_exec.js
npm --prefix web ci && npm --prefix web run build
SHICHO_ADDR=127.0.0.1:8080 SHICHO_STATIC_DIR=web/dist go run ./cmd/server
```

On Windows, `pwsh -File scripts/verify.ps1` runs all Go checks, builds the native and WASM binaries, and runs the web typecheck, lint, test, and production build in one command.

### Run the Bot Arena CLI

```bash
# Run the 16-position tactical puzzle suite across all bots
go run ./cmd/arena -puzzles

# Run a 20-game-per-pair round-robin with Bradley-Terry Elo output
go run ./cmd/arena -size 9 -target 10 -games 20 -matchup all
```

## License

MIT. See [LICENSE](LICENSE).
