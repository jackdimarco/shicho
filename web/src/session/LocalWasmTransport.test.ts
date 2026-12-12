import { describe, expect, it } from "vitest";
import { buildPreviewSnapshot, CELL_BLACK } from "../protocol/snapshot.ts";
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
  it("triggers bot opening move when human plays white and applies Fischer increment", async () => {
    let nowMs = 1_000;
    const requests: Array<Record<string, unknown>> = [];
    const baseSnap = buildPreviewSnapshot(TIMED_CONFIG);
    const afterBotSnap = {
      ...baseSnap,
      cells: baseSnap.cells.map((c, i) => (i === 12 ? CELL_BLACK : c)),
      turn: "white" as const,
      moveCount: 1,
      lastMove: { player: "black" as const, point: 12, captured: [] },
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
        if (req["type"] === "bot_move") {
          nowMs += 500;
          return Promise.resolve(
            JSON.stringify({
              ok: true,
              snapshot: afterBotSnap,
              botMove: {
                point: 12,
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

    transport.dispose();

    expect(requests.map((r) => r["type"])).toEqual(["new_game", "bot_move"]);
    const snapshots = events.filter((e) => e.kind === "snapshot");
    expect(snapshots).toHaveLength(2);
    const second = snapshots[1];
    expect(second?.snapshot.moveCount).toBe(1);
    expect(second?.clocks?.blackMs).toBe(61_500);
    expect(second?.clocks?.activeColor).toBe("white");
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
});
