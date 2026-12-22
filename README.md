<h1>
  <img src="web/src/assets/crosscut.svg" alt="Shicho" width="40" height="40" align="top" />
  Shicho
</h1>

Capture Go in the browser, with WebAssembly bots and live 2-player rooms.

[![CI](https://img.shields.io/github/actions/workflow/status/jackdimarco/shicho/ci.yml?branch=main&label=CI)](https://github.com/jackdimarco/shicho/actions/workflows/ci.yml) ![Go 1.24](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white) ![TypeScript 5.8](https://img.shields.io/badge/TypeScript-5.8-3178C6?logo=typescript&logoColor=white)

<img src="docs/gameplay.gif" alt="Shicho mid-game match in the Vermilion theme" width="800" />

## What is Capture Go?

Capture Go uses the same stone and liberty rules as Go, without territory scoring. Any stone or connected group needs at least one open adjacent intersection (a liberty) to stay on the board. Fill an opponent group's last liberty to capture it; first to the target capture count wins.

Supports `5x5` through `13x13` boards, Cross-Cut starts, optional Fischer clocks, and local bot or 2-player link matches.

## How It Works

One Go codebase (`internal/engine` and `internal/ai`) builds into three targets:

```mermaid
flowchart LR
    Core["internal/engine + internal/ai"]
    Core --> Wasm["cmd/wasm (Web Worker)"]
    Core --> Server["cmd/server (Rooms + UI)"]
    Core --> Arena["cmd/arena (Bot Benchmarks)"]
    Wasm --> UI["React + TypeScript UI"]
    Server <--> UI
```

### Go Engine and WebAssembly

The rules engine represents the board as a fixed-size value struct with bitsets for stone groups and liberties. Copying a board is a plain stack copy, so search playouts don't allocate on the heap.

Bot games run entirely in the browser. `cmd/wasm` compiles the engine and AI to WebAssembly inside a Web Worker (`web/src/worker/engine.worker.ts`) so bot thinking never freezes the page. The Docker build pre-gzips `shicho.wasm` from 3.3 MB to ~0.94 MB.

### Bots

All four bots use Monte Carlo Tree Search (MCTS). Higher tiers add tactical rollouts (preferring captures and atari escapes over random moves), RAVE (reusing move stats across related branches), move priors, and a ladder (`shicho`) reader that traces forced chases to the edge or a breaker stone. Lower tiers sample among top moves so they still leave beatable mistakes.

Since Capture Go has no external Elo ladder, `cmd/arena` benchmarks the bots with 9x9 round-robin Elo ratings (anchored against a `Random` mover at `0` / `1/16` puzzles and a 1-move `Greedy` bot at `+1100` / `12/16`) and a 16-position tactics suite:

| Tier | Budget | Techniques | Rel Elo | Puzzles |
| --- | --- | --- | --- | --- |
| **Novice** | 150 playouts (30 ms) | Basic search, light rollouts, immediate win | `+310` | `5/16` |
| **Club** | 350 playouts (50 ms) | + Threat defense, tactical rollouts | `+765` | `8/16` |
| **Strong** | 2,200 playouts (160 ms) | + RAVE, move priors, ladder reader | `+1244` | `13/16` |
| **Master** | 22,000 playouts (550 ms) | Full search + exact ladder reader | `+1795` | `16/16` |

### Multiplayer Server

`cmd/server` is a single Go binary serving both the frontend and ephemeral 2-player rooms over WebSockets, with no database. Each room runs in its own goroutine (`internal/room`) owning the board state and clocks, receiving actions over channels instead of sharing locks. Clocks stay paused until both sides play a move, players get a reconnect token with a 60-second grace window, and idle rooms are cleaned up automatically.

## Running Locally

```bash
docker build -t shicho .
docker run --rm -p 8080:8080 shicho
```

Then open `http://localhost:8080`. See [Dockerfile](Dockerfile) or [scripts/verify.ps1](scripts/verify.ps1) for building natively with Go 1.24+ and Node 24+.

To run the bot benchmarks:

```bash
go run ./cmd/arena -puzzles
go run ./cmd/arena -size 9 -target 10 -games 20 -matchup all
```

## License

MIT. See [LICENSE](LICENSE).
