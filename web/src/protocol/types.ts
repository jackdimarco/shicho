export const PROTOCOL_VERSION = 1 as const;

export type BoardSize = 5 | 7 | 9 | 13;
export type Color = "black" | "white";
export type HostColorPreference = "black" | "white" | "random";
export type Opening = "empty" | "crosscut";
export type Difficulty = "novice" | "club" | "strong" | "master";

export type TimeControl =
  | { readonly kind: "unlimited" }
  | {
      readonly kind: "fischer";
      readonly baseMs: number;
      readonly incrementMs: number;
    };

export interface GameConfig {
  readonly boardSize: BoardSize;
  readonly captureTarget: number;
  readonly opening: Opening;
  readonly timeControl: TimeControl;
  readonly hostColor: HostColorPreference;
}

export interface FormatPreset {
  readonly id: string;
  readonly name: string;
  readonly description: string;
  readonly config: GameConfig;
}

export const VALID_BOARD_SIZES: readonly BoardSize[] = [5, 7, 9, 13];

export const MIN_FISCHER_BASE_MS = 15_000;
export const MAX_FISCHER_BASE_MS = 3_600_000;
export const MAX_FISCHER_INCREMENT_MS = 60_000;

export function maxCaptureTarget(boardSize: number): number {
  switch (boardSize) {
    case 5:
      return 10;
    case 7:
      return 20;
    case 9:
      return 35;
    case 13:
      return 60;
    default:
      return 0;
  }
}

export type ValidationResult<T> =
  | { readonly ok: true; readonly value: T }
  | { readonly ok: false; readonly error: string };

export function validateGameConfig(raw: unknown): ValidationResult<GameConfig> {
  if (typeof raw !== "object" || raw === null) {
    return { ok: false, error: "config must be an object" };
  }
  const obj = raw as Record<string, unknown>;

  const boardSize = obj["boardSize"];
  if (typeof boardSize !== "number" || !Number.isInteger(boardSize)) {
    return { ok: false, error: "boardSize must be an integer" };
  }
  const maxTarget = maxCaptureTarget(boardSize);
  if (maxTarget === 0) {
    return {
      ok: false,
      error: `invalid boardSize ${String(boardSize)}: must be one of 5, 7, 9, 13`,
    };
  }

  const captureTarget = obj["captureTarget"];
  if (
    typeof captureTarget !== "number" ||
    !Number.isInteger(captureTarget) ||
    captureTarget < 1 ||
    captureTarget > maxTarget
  ) {
    return {
      ok: false,
      error: `invalid captureTarget for ${String(boardSize)}x${String(boardSize)}: must be in [1, ${String(maxTarget)}]`,
    };
  }

  const opening = obj["opening"];
  if (opening !== "empty" && opening !== "crosscut") {
    return { ok: false, error: "invalid opening" };
  }

  const hostColor = obj["hostColor"];
  if (
    hostColor !== "black" &&
    hostColor !== "white" &&
    hostColor !== "random"
  ) {
    return { ok: false, error: "invalid hostColor" };
  }

  const tcRaw = obj["timeControl"];
  if (typeof tcRaw !== "object" || tcRaw === null) {
    return { ok: false, error: "timeControl must be an object" };
  }
  const tc = tcRaw as Record<string, unknown>;
  const kind = tc["kind"];

  let timeControl: TimeControl;
  if (kind === "unlimited") {
    const baseMs = tc["baseMs"];
    const incrementMs = tc["incrementMs"];
    if (
      (baseMs !== undefined && baseMs !== 0) ||
      (incrementMs !== undefined && incrementMs !== 0)
    ) {
      return {
        ok: false,
        error: "unlimited timeControl must not specify baseMs or incrementMs",
      };
    }
    timeControl = { kind: "unlimited" };
  } else if (kind === "fischer") {
    const baseMs = tc["baseMs"];
    const incrementMs = tc["incrementMs"] ?? 0;
    if (
      typeof baseMs !== "number" ||
      !Number.isInteger(baseMs) ||
      baseMs < MIN_FISCHER_BASE_MS ||
      baseMs > MAX_FISCHER_BASE_MS
    ) {
      return { ok: false, error: "fischer baseMs out of range" };
    }
    if (
      typeof incrementMs !== "number" ||
      !Number.isInteger(incrementMs) ||
      incrementMs < 0 ||
      incrementMs > MAX_FISCHER_INCREMENT_MS
    ) {
      return { ok: false, error: "fischer incrementMs out of range" };
    }
    timeControl = { kind: "fischer", baseMs, incrementMs };
  } else {
    return { ok: false, error: "invalid timeControl.kind" };
  }

  return {
    ok: true,
    value: {
      boardSize: boardSize as BoardSize,
      captureTarget,
      opening,
      timeControl,
      hostColor,
    },
  };
}

export const DEFAULT_PRESETS = [
  {
    id: "standard-9",
    name: "Standard 9x9",
    description: "9x9 · First to 10 captures · Extended capture race",
    config: {
      boardSize: 9,
      captureTarget: 10,
      opening: "empty",
      timeControl: { kind: "unlimited" },
      hostColor: "black",
    },
  },
  {
    id: "classic-atari",
    name: "Classic Atari Go",
    description: "9x9 · First capture wins · Traditional Capture Go",
    config: {
      boardSize: 9,
      captureTarget: 1,
      opening: "empty",
      timeControl: { kind: "unlimited" },
      hostColor: "black",
    },
  },
  {
    id: "crosscut-duel",
    name: "Cross-Cut Duel",
    description: "9x9 · First capture · Center cross-cut · 3+2 blitz",
    config: {
      boardSize: 9,
      captureTarget: 1,
      opening: "crosscut",
      timeControl: { kind: "fischer", baseMs: 180_000, incrementMs: 2_000 },
      hostColor: "random",
    },
  },
  {
    id: "quick-7",
    name: "Quick 7x7",
    description: "7x7 · First to 5 captures · 3+2 blitz",
    config: {
      boardSize: 7,
      captureTarget: 5,
      opening: "empty",
      timeControl: { kind: "fischer", baseMs: 180_000, incrementMs: 2_000 },
      hostColor: "black",
    },
  },
  {
    id: "micro-5",
    name: "Micro 5x5",
    description: "5x5 · First to 3 captures · Rapid tactical warm-up",
    config: {
      boardSize: 5,
      captureTarget: 3,
      opening: "empty",
      timeControl: { kind: "unlimited" },
      hostColor: "black",
    },
  },
  {
    id: "deep-13",
    name: "Deep 13x13",
    description: "13x13 · First to 10 captures · 5+3 rapid",
    config: {
      boardSize: 13,
      captureTarget: 10,
      opening: "empty",
      timeControl: { kind: "fischer", baseMs: 300_000, incrementMs: 3_000 },
      hostColor: "black",
    },
  },
] as const satisfies readonly FormatPreset[];
