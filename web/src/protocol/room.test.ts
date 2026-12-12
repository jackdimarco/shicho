import { describe, expect, it } from "vitest";
import { parseWSServerMessage } from "./room.ts";
import { buildPreviewSnapshot } from "./snapshot.ts";
import type { GameConfig } from "./types.ts";

const CFG: GameConfig = {
  boardSize: 5,
  captureTarget: 3,
  opening: "empty",
  timeControl: { kind: "fischer", baseMs: 60_000, incrementMs: 2_000 },
  hostColor: "black",
};

describe("room protocol parsers", () => {
  it("parses a room state message with clocks and grace pause fields", () => {
    const res = parseWSServerMessage({
      type: "state",
      state: {
        code: "ABC234",
        phase: "grace_pause",
        yourColor: "black",
        seats: [
          {
            color: "black",
            player: { id: "g1", displayName: "Player 1", isGuest: true },
            connected: true,
            rematchReady: false,
          },
          {
            color: "white",
            player: { id: "g2", displayName: "Player 2", isGuest: true },
            connected: false,
            rematchReady: false,
          },
        ],
        game: buildPreviewSnapshot(CFG),
        clocks: { blackMs: 55_000, whiteMs: 60_000 },
        graceRemainingMs: 42_000,
        gracePlayer: "white",
        matchNumber: 2,
      },
    });

    expect(res.ok).toBe(true);
    if (!res.ok || res.value.type !== "state") return;
    expect(res.value.state.phase).toBe("grace_pause");
    expect(res.value.state.gracePlayer).toBe("white");
    expect(res.value.state.graceRemainingMs).toBe(42_000);
    expect(res.value.state.clocks?.activeColor).toBeNull();
    expect(res.value.state.matchNumber).toBe(2);
  });

  it("rejects unknown message types", () => {
    const res = parseWSServerMessage({ type: "mystery" });
    expect(res.ok).toBe(false);
  });
});
