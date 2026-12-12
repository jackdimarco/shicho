import { describe, expect, it } from "vitest";
import {
  buildPreviewSnapshot,
  CELL_BLACK,
  CELL_EMPTY,
  CELL_WHITE,
  parseGameSnapshot,
} from "./snapshot.ts";
import { type GameConfig } from "./types.ts";

const STANDARD_CONFIG: GameConfig = {
  boardSize: 9,
  captureTarget: 10,
  opening: "empty",
  timeControl: { kind: "unlimited" },
  hostColor: "black",
};

describe("GameSnapshot parser and preview builder", () => {
  const standardConfig = STANDARD_CONFIG;

  it("parses a full wire snapshot including string-keyed illegalEmpty and lastMove", () => {
    const cells = new Array<number>(81).fill(0);
    cells[40] = 1;
    const raw = {
      config: standardConfig,
      boardSize: 9,
      cells,
      illegalEmpty: { "0": "suicide", "41": "ko" },
      turn: "white",
      captures: { black: 2, white: 1 },
      captureTarget: 10,
      consecutivePasses: 0,
      moveCount: 5,
      lastMove: { player: "black", point: 40, captured: [31] },
      status: "playing",
    };

    const res = parseGameSnapshot(raw);
    expect(res.ok).toBe(true);
    if (!res.ok) return;

    expect(res.value.cells[40]).toBe(CELL_BLACK);
    expect(res.value.illegalEmpty[0]).toBe("suicide");
    expect(res.value.illegalEmpty[41]).toBe("ko");
    expect(res.value.lastMove).toEqual({
      player: "black",
      point: 40,
      captured: [31],
    });
    expect(res.value.winner).toBeUndefined();
    expect(res.value.endReason).toBeUndefined();
  });

  it("parses finished snapshots with winner and endReason", () => {
    const raw = {
      config: standardConfig,
      boardSize: 9,
      cells: new Array<number>(81).fill(0),
      illegalEmpty: {},
      turn: "black",
      captures: { black: 10, white: 3 },
      captureTarget: 10,
      consecutivePasses: 0,
      moveCount: 34,
      status: "finished",
      winner: "black",
      endReason: "capture_target",
    };

    const res = parseGameSnapshot(raw);
    expect(res.ok).toBe(true);
    if (!res.ok) return;

    expect(res.value.status).toBe("finished");
    expect(res.value.winner).toBe("black");
    expect(res.value.endReason).toBe("capture_target");
  });

  it("rejects mismatched cell length or invalid illegal reason", () => {
    const badLen = parseGameSnapshot({
      config: standardConfig,
      boardSize: 9,
      cells: [0, 0, 0],
      illegalEmpty: {},
      turn: "black",
      captures: { black: 0, white: 0 },
      captureTarget: 10,
      consecutivePasses: 0,
      moveCount: 0,
      status: "playing",
    });
    expect(badLen.ok).toBe(false);

    const badIllegal = parseGameSnapshot({
      config: standardConfig,
      boardSize: 9,
      cells: new Array<number>(81).fill(0),
      illegalEmpty: { "0": "occupied" },
      turn: "black",
      captures: { black: 0, white: 0 },
      captureTarget: 10,
      consecutivePasses: 0,
      moveCount: 0,
      status: "playing",
    });
    expect(badIllegal.ok).toBe(false);
  });

  it("builds empty and crosscut preview snapshots matching engine placement", () => {
    const emptySnap = buildPreviewSnapshot(standardConfig);
    expect(emptySnap.cells.every((c) => c === CELL_EMPTY)).toBe(true);

    const crossConfig = { ...standardConfig, opening: "crosscut" as const };
    const crossSnap = buildPreviewSnapshot(crossConfig);
    expect(crossSnap.cells[3 * 9 + 3]).toBe(CELL_BLACK);
    expect(crossSnap.cells[3 * 9 + 4]).toBe(CELL_WHITE);
    expect(crossSnap.cells[4 * 9 + 4]).toBe(CELL_BLACK);
    expect(crossSnap.cells[4 * 9 + 3]).toBe(CELL_WHITE);
    expect(crossSnap.cells.filter((c) => c !== CELL_EMPTY)).toHaveLength(4);
  });
});
