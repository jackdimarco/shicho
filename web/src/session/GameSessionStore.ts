import {
  type BotMoveMeta,
  buildPreviewSnapshot,
  type GameSnapshot,
} from "../protocol/snapshot.ts";
import {
  type BoardSize,
  type Color,
  DEFAULT_PRESETS,
  type Difficulty,
  type GameConfig,
  type HostColorPreference,
  maxCaptureTarget,
  type Opening,
  type TimeControl,
} from "../protocol/types.ts";
import type { ClockState, GameTransport, MatchEvent } from "./transport.ts";

export type SessionPhase = "setup" | "starting" | "playing" | "finished";

export type SoundCue = "place" | "capture" | "pass" | "win" | "lose" | "draw";

export interface SessionState {
  readonly phase: SessionPhase;
  readonly selectedPresetId: string;
  readonly draftConfig: GameConfig;
  readonly difficulty: Difficulty;
  readonly playerColor: Color;
  readonly snapshot: GameSnapshot;
  readonly clocks: ClockState | null;
  readonly botThinking: boolean;
  readonly lastBotMove: BotMoveMeta | null;
  readonly error: string | null;
}

export interface CustomConfigPatch {
  readonly boardSize?: BoardSize;
  readonly captureTarget?: number;
  readonly opening?: Opening;
  readonly timeControl?: TimeControl;
  readonly hostColor?: HostColorPreference;
}

type Listener = () => void;
type SoundListener = (cue: SoundCue) => void;

const FALLBACK_CONFIG: GameConfig = {
  boardSize: 9,
  captureTarget: 10,
  opening: "empty",
  timeControl: { kind: "unlimited" },
  hostColor: "black",
};

function resolvePlayerColor(
  pref: HostColorPreference,
  randomFn: () => number,
): Color {
  if (pref === "black" || pref === "white") {
    return pref;
  }
  return randomFn() < 0.5 ? "black" : "white";
}

function clampCaptureTarget(boardSize: BoardSize, target: number): number {
  const max = maxCaptureTarget(boardSize);
  return Math.max(1, Math.min(max, Math.round(target)));
}

export interface GameSessionStoreOptions {
  readonly transport: GameTransport;
  readonly randomFn?: () => number;
}

export class GameSessionStore {
  private readonly transport: GameTransport;
  private readonly randomFn: () => number;
  private readonly listeners = new Set<Listener>();
  private readonly soundListeners = new Set<SoundListener>();
  private readonly unsubscribeTransport: () => void;

  private state: SessionState;

  constructor(options: GameSessionStoreOptions) {
    this.transport = options.transport;
    this.randomFn = options.randomFn ?? Math.random;

    const initialPreset = DEFAULT_PRESETS[0];
    const initialConfig = initialPreset ? initialPreset.config : FALLBACK_CONFIG;

    this.state = {
      phase: "setup",
      selectedPresetId: initialPreset ? initialPreset.id : "standard-9",
      draftConfig: initialConfig,
      difficulty: "club",
      playerColor: "black",
      snapshot: buildPreviewSnapshot(initialConfig),
      clocks: null,
      botThinking: false,
      lastBotMove: null,
      error: null,
    };

    this.unsubscribeTransport = this.transport.subscribe((event) => {
      this.handleTransportEvent(event);
    });
  }

  getSnapshot = (): SessionState => this.state;

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  subscribeSound = (listener: SoundListener): (() => void) => {
    this.soundListeners.add(listener);
    return () => {
      this.soundListeners.delete(listener);
    };
  };

  selectPreset(presetId: string): void {
    const preset = DEFAULT_PRESETS.find((p) => p.id === presetId);
    if (!preset) {
      return;
    }
    this.setState({
      ...this.state,
      selectedPresetId: preset.id,
      draftConfig: preset.config,
      snapshot:
        this.state.phase === "setup"
          ? buildPreviewSnapshot(preset.config)
          : this.state.snapshot,
      error: null,
    });
  }

  selectCustom(): void {
    if (this.state.selectedPresetId === "custom") {
      return;
    }
    this.setState({
      ...this.state,
      selectedPresetId: "custom",
      error: null,
    });
  }

  updateCustomConfig(patch: CustomConfigPatch): void {
    const boardSize = patch.boardSize ?? this.state.draftConfig.boardSize;
    const rawTarget =
      patch.captureTarget ?? this.state.draftConfig.captureTarget;
    const nextConfig: GameConfig = {
      boardSize,
      captureTarget: clampCaptureTarget(boardSize, rawTarget),
      opening: patch.opening ?? this.state.draftConfig.opening,
      timeControl: patch.timeControl ?? this.state.draftConfig.timeControl,
      hostColor: patch.hostColor ?? this.state.draftConfig.hostColor,
    };

    this.setState({
      ...this.state,
      selectedPresetId: "custom",
      draftConfig: nextConfig,
      snapshot:
        this.state.phase === "setup"
          ? buildPreviewSnapshot(nextConfig)
          : this.state.snapshot,
      error: null,
    });
  }

  setDifficulty(difficulty: Difficulty): void {
    if (this.state.difficulty === difficulty) {
      return;
    }
    this.setState({ ...this.state, difficulty });
  }

  startMatch(): void {
    const config = this.state.draftConfig;
    const playerColor = resolvePlayerColor(config.hostColor, this.randomFn);

    this.setState({
      ...this.state,
      phase: "starting",
      playerColor,
      snapshot: buildPreviewSnapshot(config),
      clocks:
        config.timeControl.kind === "fischer"
          ? {
              blackMs: config.timeControl.baseMs,
              whiteMs: config.timeControl.baseMs,
              activeColor: null,
            }
          : null,
      botThinking: false,
      lastBotMove: null,
      error: null,
    });

    void this.transport.startLocalMatch({
      config,
      difficulty: this.state.difficulty,
      playerColor,
    });
  }

  rematch(): void {
    this.startMatch();
  }

  play(point: number): void {
    if (!this.canHumanAct()) {
      return;
    }
    if (this.state.snapshot.cells[point] !== 0) {
      return;
    }
    if (this.state.snapshot.illegalEmpty[point] !== undefined) {
      return;
    }
    void this.transport.play(point);
  }

  pass(): void {
    if (!this.canHumanAct()) {
      return;
    }
    void this.transport.pass();
  }

  resign(): void {
    if (this.state.phase !== "playing") {
      return;
    }
    void this.transport.resign(this.state.playerColor);
  }

  returnToSetup(): void {
    this.transport.stop();
    this.setState({
      ...this.state,
      phase: "setup",
      snapshot: buildPreviewSnapshot(this.state.draftConfig),
      clocks: null,
      botThinking: false,
      lastBotMove: null,
      error: null,
    });
  }

  clearError(): void {
    if (this.state.error === null) {
      return;
    }
    this.setState({ ...this.state, error: null });
  }

  dispose(): void {
    this.unsubscribeTransport();
    this.transport.dispose();
    this.listeners.clear();
    this.soundListeners.clear();
  }

  private canHumanAct(): boolean {
    return (
      this.state.phase === "playing" &&
      !this.state.botThinking &&
      this.state.snapshot.status === "playing" &&
      this.state.snapshot.turn === this.state.playerColor
    );
  }

  private handleTransportEvent(event: MatchEvent): void {
    if (this.state.phase === "setup") {
      return;
    }

    switch (event.kind) {
      case "thinking":
        if (this.state.botThinking !== event.thinking) {
          this.setState({ ...this.state, botThinking: event.thinking });
        }
        return;

      case "error":
        this.setState({
          ...this.state,
          phase: this.state.phase === "starting" ? "setup" : this.state.phase,
          botThinking: false,
          error: event.message,
        });
        return;

      case "snapshot": {
        const prev = this.state;
        const nextSnap = event.snapshot;
        const nextPhase: SessionPhase =
          nextSnap.status === "finished" ? "finished" : "playing";

        this.setState({
          ...prev,
          phase: nextPhase,
          snapshot: nextSnap,
          clocks: event.clocks,
          lastBotMove: event.botMove ?? prev.lastBotMove,
          error: null,
        });

        this.emitSoundCues(prev, nextSnap);
        return;
      }
    }
  }

  private emitSoundCues(prev: SessionState, nextSnap: GameSnapshot): void {
    const moveAdvanced =
      prev.phase !== "starting" && nextSnap.moveCount > prev.snapshot.moveCount;

    if (moveAdvanced && nextSnap.lastMove) {
      if (nextSnap.lastMove.point === -1) {
        this.emitSound("pass");
      } else if (nextSnap.lastMove.captured.length > 0) {
        this.emitSound("capture");
      } else {
        this.emitSound("place");
      }
    }

    if (prev.phase !== "finished" && nextSnap.status === "finished") {
      if (!nextSnap.winner) {
        this.emitSound("draw");
      } else if (nextSnap.winner === this.state.playerColor) {
        this.emitSound("win");
      } else {
        this.emitSound("lose");
      }
    }
  }

  private emitSound(cue: SoundCue): void {
    for (const listener of this.soundListeners) {
      listener(cue);
    }
  }

  private setState(next: SessionState): void {
    this.state = next;
    for (const listener of this.listeners) {
      listener();
    }
  }
}
