import { describe, expect, it } from "vitest";
import {
  buildPreviewSnapshot,
  CELL_BLACK,
  CELL_WHITE,
} from "../protocol/snapshot.ts";
import type { GameConfig } from "../protocol/types.ts";
import {
  LocalWasmTransport,
  type WasmRpcClient,
} from "./LocalWasmTransport.ts";
import type { MatchEvent } from "./transport.ts";

const TIMED_CONFIG: GameConfig = {
  boardSize: 5,
  captureTarget: 3,
  opening: "empty",
  timeControl: { kind: "fischer", baseMs: 60_000, incrementMs: 2_000 },
  hostColor: "white",
};

describe("LocalWasmTransport", () => {
  it("keeps clocks paused for opening moves 1-2, then deducts bot thinking time and applies Fischer increment", async () => {
    let nowMs = 1_000;
    let botCallCount = 0;
    const requests: Array<Record<string, unknown>> = [];
    const baseSnap = buildPreviewSnapshot(TIMED_CONFIG);
    const afterMove1 = {
      ...baseSnap,
      cells: baseSnap.cells.map((c, i) => (i === 12 ? CELL_BLACK : c)),
      turn: "white" as const,
      moveCount: 1,
      lastMove: { player: "black" as const, point: 12, captured: [] },
    };
    const afterMove2 = {
      ...afterMove1,
      cells: afterMove1.cells.map((c, i) => (i === 6 ? CELL_WHITE : c)),
      turn: "black" as const,
      moveCount: 2,
      lastMove: { player: "white" as const, point: 6, captured: [] },
    };
    const afterMove3 = {
      ...afterMove2,
      cells: afterMove2.cells.map((c, i) => (i === 13 ? CELL_BLACK : c)),
      turn: "white" as const,
      moveCount: 3,
      lastMove: { player: "black" as const, point: 13, captured: [] },
    };

    const client: WasmRpcClient = {
      call(payload: string): Promise<string> {
        const req = JSON.parse(payload) as Record<string, unknown>;
        requests.push(req);
        if (req["type"] === "new_game") {
          return Promise.resolve(
            JSON.stringify({ ok: true, snapshot: baseSnap }),
          );
        }
        if (req["type"] === "play") {
          nowMs += 4_000;
          return Promise.resolve(
            JSON.stringify({ ok: true, snapshot: afterMove2 }),
          );
        }
        if (req["type"] === "bot_move") {
          botCallCount++;
          nowMs += 800;
          const snap = botCallCount === 1 ? afterMove1 : afterMove3;
          return Promise.resolve(
            JSON.stringify({
              ok: true,
              snapshot: snap,
              botMove: {
                point: snap.lastMove.point,
                playouts: 300,
                winRate: 0.52,
                elapsedMs: 12,
              },
            }),
          );
        }
        return Promise.resolve(JSON.stringify({ ok: false, error: "unexpected" }));
      },
      dispose() {
        return;
      },
    };

    const transport = new LocalWasmTransport({
      client,
      minBotDelayMs: 0,
      now: () => nowMs,
    });
    const events: MatchEvent[] = [];
    transport.subscribe((e) => {
      events.push(e);
    });

    await transport.startLocalMatch({
      config: TIMED_CONFIG,
      difficulty: "club",
      playerColor: "white",
    });

    await new Promise<void>((resolve) => {
      setTimeout(resolve, 10);
    });

    await transport.play(6);
    await new Promise<void>((resolve) => {
      setTimeout(resolve, 10);
    });

    transport.dispose();

    expect(requests.map((r) => r["type"])).toEqual([
      "new_game",
      "bot_move",
      "play",
      "bot_move",
    ]);
    const moveSnapshots = events.filter((e) => e.kind === "snapshot");
    const afterOpen1 = moveSnapshots.find((e) => e.snapshot.moveCount === 1);
    const afterOpen2 = moveSnapshots.find((e) => e.snapshot.moveCount === 2);
    const afterBot3 = moveSnapshots.find((e) => e.snapshot.moveCount === 3);

    expect(afterOpen1?.clocks?.blackMs).toBe(60_000);
    expect(afterOpen1?.clocks?.activeColor).toBeNull();

    expect(afterOpen2?.clocks?.blackMs).toBe(60_000);
    expect(afterOpen2?.clocks?.whiteMs).toBe(60_000);
    expect(afterOpen2?.clocks?.activeColor).toBe("black");

    expect(afterBot3?.clocks?.blackMs).toBe(61_200);
    expect(afterBot3?.clocks?.activeColor).toBe("white");
  });

  it("drops stale bot responses after stop()", async () => {
    let resolveBot: ((raw: string) => void) | null = null;
    const baseSnap = buildPreviewSnapshot(TIMED_CONFIG);

    const client: WasmRpcClient = {
      call(payload: string): Promise<string> {
        const req = JSON.parse(payload) as Record<string, unknown>;
        if (req["type"] === "new_game") {
          return Promise.resolve(
            JSON.stringify({ ok: true, snapshot: baseSnap }),
          );
        }
        return new Promise<string>((resolve) => {
          resolveBot = resolve;
        });
      },
      dispose() {
        return;
      },
    };

    const transport = new LocalWasmTransport({ client, minBotDelayMs: 0 });
    const snapshots: number[] = [];
    transport.subscribe((e) => {
      if (e.kind === "snapshot") {
        snapshots.push(e.snapshot.moveCount);
      }
    });

    await transport.startLocalMatch({
      config: TIMED_CONFIG,
      difficulty: "master",
      playerColor: "white",
    });

    transport.stop();
    const pendingResolve = resolveBot as ((raw: string) => void) | null;
    if (pendingResolve) {
      pendingResolve(
        JSON.stringify({
          ok: true,
          snapshot: { ...baseSnap, moveCount: 1, turn: "white" },
        }),
      );
    }
    await new Promise<void>((resolve) => {
      setTimeout(resolve, 10);
    });

    expect(snapshots).toEqual([0]);
  });

  it("ignores rapid duplicate play clicks while the first move is in flight", async () => {
    let resolvePlay: ((raw: string) => void) | null = null;
    const playPoints: number[] = [];
    const baseSnap = buildPreviewSnapshot({
      ...TIMED_CONFIG,
      timeControl: { kind: "unlimited" },
      hostColor: "black",
    });

    const client: WasmRpcClient = {
      call(payload: string): Promise<string> {
        const req = JSON.parse(payload) as Record<string, unknown>;
        if (req["type"] === "new_game") {
          return Promise.resolve(
            JSON.stringify({ ok: true, snapshot: baseSnap }),
          );
        }
        if (req["type"] === "play") {
          playPoints.push(Number(req["point"]));
          return new Promise<string>((resolve) => {
            resolvePlay = resolve;
          });
        }
        return Promise.resolve(
          JSON.stringify({
            ok: true,
            snapshot: { ...baseSnap, moveCount: 2, turn: "black" },
          }),
        );
      },
      dispose() {
        return;
      },
    };

    const transport = new LocalWasmTransport({ client, minBotDelayMs: 0 });
    await transport.startLocalMatch({
      config: baseSnap.config,
      difficulty: "club",
      playerColor: "black",
    });

    const first = transport.play(12);
    const second = transport.play(13);
    const done = resolvePlay as ((raw: string) => void) | null;
    if (done) {
      done(
        JSON.stringify({
          ok: true,
          snapshot: { ...baseSnap, moveCount: 1, turn: "white" },
        }),
      );
    }
    await Promise.all([first, second]);
    transport.dispose();

    expect(playPoints).toEqual([12]);
  });

  it("cancels delayed bot moves when the player resigns mid-think", async () => {
    const baseSnap = buildPreviewSnapshot({
      ...TIMED_CONFIG,
      timeControl: { kind: "unlimited" },
      hostColor: "white",
    });
    const resignedSnap = {
      ...baseSnap,
      status: "finished" as const,
      winner: "black" as const,
      endReason: "resign" as const,
    };

    const client: WasmRpcClient = {
      call(payload: string): Promise<string> {
        const req = JSON.parse(payload) as Record<string, unknown>;
        if (req["type"] === "new_game") {
          return Promise.resolve(
            JSON.stringify({ ok: true, snapshot: baseSnap }),
          );
        }
        if (req["type"] === "bot_move") {
          return Promise.resolve(
            JSON.stringify({
              ok: true,
              snapshot: { ...baseSnap, moveCount: 1, turn: "white" },
            }),
          );
        }
        return Promise.resolve(
          JSON.stringify({ ok: true, snapshot: resignedSnap }),
        );
      },
      dispose() {
        return;
      },
    };

    const transport = new LocalWasmTransport({ client, minBotDelayMs: 60 });
    const statuses: string[] = [];
    transport.subscribe((e) => {
      if (e.kind === "snapshot") {
        statuses.push(e.snapshot.status);
      }
    });

    await transport.startLocalMatch({
      config: baseSnap.config,
      difficulty: "club",
      playerColor: "white",
    });
    await transport.resign("white");
    await new Promise<void>((resolve) => {
      setTimeout(resolve, 90);
    });
    transport.dispose();

    expect(statuses[statuses.length - 1]).toBe("finished");
    expect(statuses).toEqual(["playing", "finished"]);
  });
});
