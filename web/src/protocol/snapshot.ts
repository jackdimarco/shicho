import {
  type Color,
  type GameConfig,
  type ValidationResult,
  validateGameConfig,
} from "./types.ts";

export const CELL_EMPTY = 0 as const;
export const CELL_BLACK = 1 as const;
export const CELL_WHITE = 2 as const;

export type CellValue =
  | typeof CELL_EMPTY
  | typeof CELL_BLACK
  | typeof CELL_WHITE;

export type IllegalReason = "ko" | "suicide";

export type MatchStatus = "playing" | "finished";

export type EndReason =
  | ""
  | "capture_target"
  | "double_pass"
  | "draw"
  | "resign"
  | "timeout"
  | "abandon";

export interface CaptureScore {
  readonly black: number;
  readonly white: number;
}

export interface LastMove {
  readonly player: Color;
  readonly point: number;
  readonly captured: readonly number[];
}

export interface GameSnapshot {
  readonly config: GameConfig;
  readonly boardSize: number;
  readonly cells: readonly CellValue[];
  readonly illegalEmpty: Readonly<Record<number, IllegalReason>>;
  readonly turn: Color;
  readonly captures: CaptureScore;
  readonly captureTarget: number;
  readonly consecutivePasses: number;
  readonly moveCount: number;
  readonly lastMove?: LastMove;
  readonly status: MatchStatus;
  readonly winner?: Color;
  readonly endReason?: EndReason;
}

export interface BotMoveMeta {
  readonly point: number;
  readonly playouts: number;
  readonly winRate: number;
  readonly elapsedMs: number;
  readonly tacticalHit?: string;
}

const VALID_END_REASONS: ReadonlySet<string> = new Set<EndReason>([
  "",
  "capture_target",
  "double_pass",
  "draw",
  "resign",
  "timeout",
  "abandon",
]);

function isColor(v: unknown): v is Color {
  return v === "black" || v === "white";
}

function isIllegalReason(v: unknown): v is IllegalReason {
  return v === "ko" || v === "suicide";
}

function isCellValue(v: unknown): v is CellValue {
  return v === CELL_EMPTY || v === CELL_BLACK || v === CELL_WHITE;
}

function isNonNegativeInt(v: unknown): v is number {
  return typeof v === "number" && Number.isInteger(v) && v >= 0;
}

export function parseGameSnapshot(raw: unknown): ValidationResult<GameSnapshot> {
  if (typeof raw !== "object" || raw === null) {
    return { ok: false, error: "snapshot must be an object" };
  }
  const obj = raw as Record<string, unknown>;

  const cfgRes = validateGameConfig(obj["config"]);
  if (!cfgRes.ok) {
    return { ok: false, error: `invalid snapshot config: ${cfgRes.error}` };
  }

  const boardSize = cfgRes.value.boardSize;
  if (obj["boardSize"] !== boardSize) {
    return { ok: false, error: "snapshot boardSize does not match config" };
  }

  const rawCells = obj["cells"];
  const expectedCount = boardSize * boardSize;
  if (!Array.isArray(rawCells) || rawCells.length !== expectedCount) {
    return { ok: false, error: "snapshot cells length mismatch" };
  }
  const cells: CellValue[] = [];
  for (const c of rawCells) {
    if (!isCellValue(c)) {
      return { ok: false, error: "snapshot contains invalid cell value" };
    }
    cells.push(c);
  }

  const illegalEmpty: Record<number, IllegalReason> = {};
  const rawIllegal = obj["illegalEmpty"];
  if (rawIllegal !== undefined && rawIllegal !== null) {
    if (typeof rawIllegal !== "object" || Array.isArray(rawIllegal)) {
      return { ok: false, error: "snapshot illegalEmpty must be an object" };
    }
    for (const [key, val] of Object.entries(rawIllegal as Record<string, unknown>)) {
      const pt = Number(key);
      if (
        !Number.isInteger(pt) ||
        pt < 0 ||
        pt >= expectedCount ||
        !isIllegalReason(val)
      ) {
        return { ok: false, error: "snapshot illegalEmpty contains invalid entry" };
      }
      illegalEmpty[pt] = val;
    }
  }

  const turn = obj["turn"];
  if (!isColor(turn)) {
    return { ok: false, error: "snapshot turn must be black or white" };
  }

  const rawCaptures = obj["captures"];
  if (typeof rawCaptures !== "object" || rawCaptures === null) {
    return { ok: false, error: "snapshot captures must be an object" };
  }
  const capObj = rawCaptures as Record<string, unknown>;
  if (!isNonNegativeInt(capObj["black"]) || !isNonNegativeInt(capObj["white"])) {
    return { ok: false, error: "snapshot captures must be non-negative integers" };
  }
  const captures: CaptureScore = {
    black: capObj["black"],
    white: capObj["white"],
  };

  const captureTarget = obj["captureTarget"];
  if (!isNonNegativeInt(captureTarget) || captureTarget < 1) {
    return { ok: false, error: "snapshot captureTarget invalid" };
  }

  const consecutivePasses = obj["consecutivePasses"];
  if (!isNonNegativeInt(consecutivePasses)) {
    return { ok: false, error: "snapshot consecutivePasses invalid" };
  }

  const moveCount = obj["moveCount"];
  if (!isNonNegativeInt(moveCount)) {
    return { ok: false, error: "snapshot moveCount invalid" };
  }

  const status = obj["status"];
  if (status !== "playing" && status !== "finished") {
    return { ok: false, error: "snapshot status invalid" };
  }

  let lastMove: LastMove | undefined;
  const rawLast = obj["lastMove"];
  if (rawLast !== undefined && rawLast !== null) {
    if (typeof rawLast !== "object" || Array.isArray(rawLast)) {
      return { ok: false, error: "snapshot lastMove must be an object" };
    }
    const lm = rawLast as Record<string, unknown>;
    const lmPlayer = lm["player"];
    const lmPoint = lm["point"];
    const lmCaptured = lm["captured"];
    if (!isColor(lmPlayer)) {
      return { ok: false, error: "snapshot lastMove.player invalid" };
    }
    if (
      typeof lmPoint !== "number" ||
      !Number.isInteger(lmPoint) ||
      lmPoint < -1 ||
      lmPoint >= expectedCount
    ) {
      return { ok: false, error: "snapshot lastMove.point invalid" };
    }
    if (!Array.isArray(lmCaptured)) {
      return { ok: false, error: "snapshot lastMove.captured must be an array" };
    }
    const captured: number[] = [];
    for (const cp of lmCaptured) {
      if (
        typeof cp !== "number" ||
        !Number.isInteger(cp) ||
        cp < 0 ||
        cp >= expectedCount
      ) {
        return { ok: false, error: "snapshot lastMove.captured contains invalid point" };
      }
      captured.push(cp);
    }
    lastMove = { player: lmPlayer, point: lmPoint, captured };
  }

  let winner: Color | undefined;
  const rawWinner = obj["winner"];
  if (rawWinner !== undefined && rawWinner !== "") {
    if (!isColor(rawWinner)) {
      return { ok: false, error: "snapshot winner invalid" };
    }
    winner = rawWinner;
  }

  let endReason: EndReason | undefined;
  const rawReason = obj["endReason"];
  if (rawReason !== undefined && rawReason !== "") {
    if (typeof rawReason !== "string" || !VALID_END_REASONS.has(rawReason)) {
      return { ok: false, error: "snapshot endReason invalid" };
    }
    endReason = rawReason as EndReason;
  }

  const snapshot: GameSnapshot = {
    config: cfgRes.value,
    boardSize,
    cells,
    illegalEmpty,
    turn,
    captures,
    captureTarget,
    consecutivePasses,
    moveCount,
    status,
    ...(lastMove !== undefined ? { lastMove } : {}),
    ...(winner !== undefined ? { winner } : {}),
    ...(endReason !== undefined ? { endReason } : {}),
  };

  return { ok: true, value: snapshot };
}

export function buildPreviewSnapshot(config: GameConfig): GameSnapshot {
  const size = config.boardSize;
  const cells: CellValue[] = new Array<CellValue>(size * size).fill(CELL_EMPTY);

  if (config.opening === "crosscut") {
    const center = Math.floor(size / 2);
    cells[(center - 1) * size + (center - 1)] = CELL_BLACK;
    cells[(center - 1) * size + center] = CELL_WHITE;
    cells[center * size + center] = CELL_BLACK;
    cells[center * size + (center - 1)] = CELL_WHITE;
  }

  return {
    config,
    boardSize: size,
    cells,
    illegalEmpty: {},
    turn: "black",
    captures: { black: 0, white: 0 },
    captureTarget: config.captureTarget,
    consecutivePasses: 0,
    moveCount: 0,
    status: "playing",
  };
}
