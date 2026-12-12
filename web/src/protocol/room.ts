import {
  type GameSnapshot,
  parseGameSnapshot,
} from "./snapshot.ts";
import type { Color, ValidationResult } from "./types.ts";

export interface PlayerRef {
  readonly id: string;
  readonly displayName: string;
  readonly isGuest: boolean;
}

export type RoomPhase =
  | "waiting"
  | "playing"
  | "grace_pause"
  | "finished"
  | "expired";

export interface ClockSnapshot {
  readonly blackMs: number;
  readonly whiteMs: number;
  readonly activeColor: Color | null;
}

export interface SeatSnapshot {
  readonly color: Color;
  readonly player: PlayerRef;
  readonly connected: boolean;
  readonly rematchReady: boolean;
}

export interface RoomState {
  readonly code: string;
  readonly phase: RoomPhase;
  readonly yourColor: Color;
  readonly seats: readonly SeatSnapshot[];
  readonly game: GameSnapshot;
  readonly clocks: ClockSnapshot | null;
  readonly graceRemainingMs: number;
  readonly gracePlayer: Color | null;
  readonly matchNumber: number;
}

export interface CreateRoomResponse {
  readonly code: string;
  readonly seatToken: string;
  readonly color: Color;
  readonly sharePath: string;
}

export interface JoinRoomResponse {
  readonly code: string;
  readonly seatToken: string;
  readonly color: Color;
}

export type WSServerMessage =
  | { readonly type: "state"; readonly state: RoomState }
  | { readonly type: "error"; readonly error: string }
  | { readonly type: "pong" }
  | { readonly type: "expired" };

const VALID_PHASES: ReadonlySet<string> = new Set<RoomPhase>([
  "waiting",
  "playing",
  "grace_pause",
  "finished",
  "expired",
]);

function isColor(v: unknown): v is Color {
  return v === "black" || v === "white";
}

function parseSeat(raw: unknown): ValidationResult<SeatSnapshot> {
  if (typeof raw !== "object" || raw === null) {
    return { ok: false, error: "seat must be an object" };
  }
  const obj = raw as Record<string, unknown>;
  if (!isColor(obj["color"])) {
    return { ok: false, error: "seat.color invalid" };
  }
  const rawPlayer = obj["player"];
  if (typeof rawPlayer !== "object" || rawPlayer === null) {
    return { ok: false, error: "seat.player invalid" };
  }
  const p = rawPlayer as Record<string, unknown>;
  if (
    typeof p["id"] !== "string" ||
    typeof p["displayName"] !== "string" ||
    typeof p["isGuest"] !== "boolean"
  ) {
    return { ok: false, error: "seat.player fields invalid" };
  }
  if (
    typeof obj["connected"] !== "boolean" ||
    typeof obj["rematchReady"] !== "boolean"
  ) {
    return { ok: false, error: "seat status flags invalid" };
  }
  return {
    ok: true,
    value: {
      color: obj["color"],
      player: {
        id: p["id"],
        displayName: p["displayName"],
        isGuest: p["isGuest"],
      },
      connected: obj["connected"],
      rematchReady: obj["rematchReady"],
    },
  };
}

export function parseRoomState(raw: unknown): ValidationResult<RoomState> {
  if (typeof raw !== "object" || raw === null) {
    return { ok: false, error: "room state must be an object" };
  }
  const obj = raw as Record<string, unknown>;

  if (typeof obj["code"] !== "string" || obj["code"] === "") {
    return { ok: false, error: "room state missing code" };
  }
  const phase = obj["phase"];
  if (typeof phase !== "string" || !VALID_PHASES.has(phase)) {
    return { ok: false, error: "room state invalid phase" };
  }
  if (!isColor(obj["yourColor"])) {
    return { ok: false, error: "room state invalid yourColor" };
  }

  const rawSeats = obj["seats"];
  if (!Array.isArray(rawSeats)) {
    return { ok: false, error: "room state seats must be an array" };
  }
  const seats: SeatSnapshot[] = [];
  for (const s of rawSeats) {
    const res = parseSeat(s);
    if (!res.ok) {
      return res;
    }
    seats.push(res.value);
  }

  const gameRes = parseGameSnapshot(obj["game"]);
  if (!gameRes.ok) {
    return { ok: false, error: `invalid room game: ${gameRes.error}` };
  }

  let clocks: ClockSnapshot | null = null;
  const rawClocks = obj["clocks"];
  if (rawClocks !== undefined && rawClocks !== null) {
    if (typeof rawClocks !== "object") {
      return { ok: false, error: "room clocks invalid" };
    }
    const c = rawClocks as Record<string, unknown>;
    if (typeof c["blackMs"] !== "number" || typeof c["whiteMs"] !== "number") {
      return { ok: false, error: "room clock times invalid" };
    }
    const activeRaw = c["activeColor"];
    const activeColor = isColor(activeRaw) ? activeRaw : null;
    clocks = {
      blackMs: c["blackMs"],
      whiteMs: c["whiteMs"],
      activeColor,
    };
  }

  const graceRemainingMs =
    typeof obj["graceRemainingMs"] === "number" ? obj["graceRemainingMs"] : 0;
  const gracePlayer = isColor(obj["gracePlayer"]) ? obj["gracePlayer"] : null;
  const matchNumber =
    typeof obj["matchNumber"] === "number" && obj["matchNumber"] >= 1
      ? obj["matchNumber"]
      : 1;

  return {
    ok: true,
    value: {
      code: obj["code"],
      phase: phase as RoomPhase,
      yourColor: obj["yourColor"],
      seats,
      game: gameRes.value,
      clocks,
      graceRemainingMs,
      gracePlayer,
      matchNumber,
    },
  };
}

export function parseWSServerMessage(
  raw: unknown,
): ValidationResult<WSServerMessage> {
  if (typeof raw !== "object" || raw === null) {
    return { ok: false, error: "ws message must be an object" };
  }
  const obj = raw as Record<string, unknown>;
  switch (obj["type"]) {
    case "state": {
      const stateRes = parseRoomState(obj["state"]);
      if (!stateRes.ok) {
        return stateRes;
      }
      return { ok: true, value: { type: "state", state: stateRes.value } };
    }
    case "error": {
      const msg =
        typeof obj["error"] === "string" ? obj["error"] : "server error";
      return { ok: true, value: { type: "error", error: msg } };
    }
    case "pong":
      return { ok: true, value: { type: "pong" } };
    case "expired":
      return { ok: true, value: { type: "expired" } };
    default:
      return { ok: false, error: "unknown ws message type" };
  }
}

export function parseCreateRoomResponse(
  raw: unknown,
): ValidationResult<CreateRoomResponse> {
  if (typeof raw !== "object" || raw === null) {
    return { ok: false, error: "invalid create room response" };
  }
  const obj = raw as Record<string, unknown>;
  if (
    typeof obj["code"] !== "string" ||
    typeof obj["seatToken"] !== "string" ||
    !isColor(obj["color"]) ||
    typeof obj["sharePath"] !== "string"
  ) {
    return { ok: false, error: "missing create room fields" };
  }
  return {
    ok: true,
    value: {
      code: obj["code"],
      seatToken: obj["seatToken"],
      color: obj["color"],
      sharePath: obj["sharePath"],
    },
  };
}

export function parseJoinRoomResponse(
  raw: unknown,
): ValidationResult<JoinRoomResponse> {
  if (typeof raw !== "object" || raw === null) {
    return { ok: false, error: "invalid join room response" };
  }
  const obj = raw as Record<string, unknown>;
  if (
    typeof obj["code"] !== "string" ||
    typeof obj["seatToken"] !== "string" ||
    !isColor(obj["color"])
  ) {
    return { ok: false, error: "missing join room fields" };
  }
  return {
    ok: true,
    value: {
      code: obj["code"],
      seatToken: obj["seatToken"],
      color: obj["color"],
    },
  };
}
