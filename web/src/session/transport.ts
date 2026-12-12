import type { BotMoveMeta, GameSnapshot } from "../protocol/snapshot.ts";
import type { Color, Difficulty, GameConfig } from "../protocol/types.ts";

export interface ClockState {
  readonly blackMs: number;
  readonly whiteMs: number;
  readonly activeColor: Color | null;
}

export type MatchEvent =
  | {
      readonly kind: "snapshot";
      readonly snapshot: GameSnapshot;
      readonly clocks: ClockState | null;
      readonly botMove?: BotMoveMeta;
    }
  | {
      readonly kind: "thinking";
      readonly thinking: boolean;
    }
  | {
      readonly kind: "error";
      readonly message: string;
    };

export interface StartLocalMatchParams {
  readonly config: GameConfig;
  readonly difficulty: Difficulty;
  readonly playerColor: Color;
  readonly seed?: number;
}

export type MatchEventListener = (event: MatchEvent) => void;

export interface GameTransport {
  subscribe(listener: MatchEventListener): () => void;
  startLocalMatch(params: StartLocalMatchParams): Promise<void>;
  play(point: number): Promise<void>;
  pass(): Promise<void>;
  resign(player: Color): Promise<void>;
  stop(): void;
  dispose(): void;
}
