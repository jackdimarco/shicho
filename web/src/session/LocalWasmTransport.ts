import {
  type BotMoveMeta,
  type GameSnapshot,
  parseGameSnapshot,
} from "../protocol/snapshot.ts";
import type { Color, Difficulty, GameConfig } from "../protocol/types.ts";
import type {
  ClockState,
  GameTransport,
  MatchEvent,
  MatchEventListener,
  StartLocalMatchParams,
} from "./transport.ts";

interface WorkerReply {
  readonly id: number;
  readonly raw?: string;
  readonly error?: string;
}

interface WasmRpcRequest {
  readonly type:
    | "new_game"
    | "snapshot"
    | "play"
    | "pass"
    | "resign"
    | "timeout"
    | "bot_move";
  readonly config?: GameConfig;
  readonly difficulty?: Difficulty;
  readonly seed?: number;
  readonly point?: number;
  readonly player?: Color;
}

interface ParsedRpcResponse {
  readonly snapshot: GameSnapshot;
  readonly botMove?: BotMoveMeta;
}

export interface WasmRpcClient {
  call(payload: string): Promise<string>;
  dispose(): void;
}

class BrowserWorkerRpcClient implements WasmRpcClient {
  private worker: Worker | null = null;
  private nextId = 1;
  private readonly pending = new Map<
    number,
    { resolve: (raw: string) => void; reject: (err: Error) => void }
  >();

  call(payload: string): Promise<string> {
    const worker = this.ensureWorker();
    const id = this.nextId++;
    return new Promise<string>((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      worker.postMessage({ id, payload });
    });
  }

  dispose(): void {
    if (this.worker) {
      this.worker.terminate();
      this.worker = null;
    }
    for (const entry of this.pending.values()) {
      entry.reject(new Error("worker disposed"));
    }
    this.pending.clear();
  }

  private ensureWorker(): Worker {
    if (this.worker) {
      return this.worker;
    }
    const worker = new Worker(
      new URL("../worker/engine.worker.ts", import.meta.url),
      { type: "module" },
    );
    worker.addEventListener("message", (event: MessageEvent<WorkerReply>) => {
      const { id, raw, error } = event.data;
      const entry = this.pending.get(id);
      if (!entry) {
        return;
      }
      this.pending.delete(id);
      if (error !== undefined) {
        entry.reject(new Error(error));
      } else if (raw !== undefined) {
        entry.resolve(raw);
      } else {
        entry.reject(new Error("empty worker response"));
      }
    });
    worker.addEventListener("error", (event: ErrorEvent) => {
      const err = new Error(event.message || "worker crashed");
      for (const entry of this.pending.values()) {
        entry.reject(err);
      }
      this.pending.clear();
    });
    this.worker = worker;
    return worker;
  }
}

function parseRpcResponse(raw: string): ParsedRpcResponse {
  const parsed: unknown = JSON.parse(raw);
  if (typeof parsed !== "object" || parsed === null) {
    throw new Error("invalid RPC response");
  }
  const obj = parsed as Record<string, unknown>;
  if (obj["ok"] !== true) {
    const msg =
      typeof obj["error"] === "string" ? obj["error"] : "engine error";
    throw new Error(msg);
  }
  const snapRes = parseGameSnapshot(obj["snapshot"]);
  if (!snapRes.ok) {
    throw new Error(snapRes.error);
  }

  let botMove: BotMoveMeta | undefined;
  const rawBot = obj["botMove"];
  if (typeof rawBot === "object" && rawBot !== null) {
    const bm = rawBot as Record<string, unknown>;
    if (
      typeof bm["point"] === "number" &&
      typeof bm["playouts"] === "number" &&
      typeof bm["winRate"] === "number" &&
      typeof bm["elapsedMs"] === "number"
    ) {
      const tacticalHit =
        typeof bm["tacticalHit"] === "string" && bm["tacticalHit"] !== ""
          ? bm["tacticalHit"]
          : undefined;
      botMove = {
        point: bm["point"],
        playouts: bm["playouts"],
        winRate: bm["winRate"],
        elapsedMs: bm["elapsedMs"],
        ...(tacticalHit !== undefined ? { tacticalHit } : {}),
      };
    }
  }

  return {
    snapshot: snapRes.value,
    ...(botMove !== undefined ? { botMove } : {}),
  };
}

export interface LocalWasmTransportOptions {
  readonly client?: WasmRpcClient;
  readonly minBotDelayMs?: number;
  readonly botDelayRangeMs?: readonly [number, number];
  readonly now?: () => number;
  readonly randomFn?: () => number;
}

const UNTIMED_BOT_DELAY_MS: readonly [number, number] = [500, 950];
const TIMED_BOT_DELAY_MS: readonly [number, number] = [650, 1350];

export class LocalWasmTransport implements GameTransport {
  private readonly client: WasmRpcClient;
  private readonly overrideDelayRange: readonly [number, number] | null;
  private readonly now: () => number;
  private readonly randomFn: () => number;
  private readonly listeners = new Set<MatchEventListener>();

  private matchGen = 0;
  private playerColor: Color = "black";
  private botColor: Color = "white";
  private botThinking = false;
  private humanActionPending = false;

  private config: GameConfig | null = null;
  private latestSnapshot: GameSnapshot | null = null;
  private blackMs = 0;
  private whiteMs = 0;
  private activeClockColor: Color | null = null;
  private lastTickAt = 0;
  private clockTimer: ReturnType<typeof setInterval> | null = null;
  private timeoutSent = false;

  constructor(options: LocalWasmTransportOptions = {}) {
    this.client = options.client ?? new BrowserWorkerRpcClient();
    if (options.botDelayRangeMs !== undefined) {
      this.overrideDelayRange = options.botDelayRangeMs;
    } else if (options.minBotDelayMs !== undefined) {
      this.overrideDelayRange = [options.minBotDelayMs, options.minBotDelayMs];
    } else {
      this.overrideDelayRange = null;
    }
    this.now = options.now ?? (() => performance.now());
    this.randomFn = options.randomFn ?? Math.random;
  }

  subscribe(listener: MatchEventListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  preload(): void {
    void this.client.call("warmup").catch(() => undefined);
  }

  async startLocalMatch(params: StartLocalMatchParams): Promise<void> {
    const gen = ++this.matchGen;
    this.stopClock();
    this.setThinking(false);
    this.humanActionPending = false;
    this.playerColor = params.playerColor;
    this.botColor = params.playerColor === "black" ? "white" : "black";
    this.config = params.config;
    this.latestSnapshot = null;
    this.timeoutSent = false;

    const req: WasmRpcRequest = {
      type: "new_game",
      config: params.config,
      difficulty: params.difficulty,
      ...(params.seed !== undefined ? { seed: params.seed } : {}),
    };

    try {
      const resp = await this.send(req);
      if (gen !== this.matchGen) {
        return;
      }
      this.initClock(params.config, resp.snapshot);
      this.latestSnapshot = resp.snapshot;
      this.emit({
        kind: "snapshot",
        snapshot: resp.snapshot,
        clocks: this.currentClockState(),
      });

      if (
        resp.snapshot.status === "playing" &&
        resp.snapshot.turn === this.botColor
      ) {
        void this.runBotTurn(gen);
      }
    } catch (err: unknown) {
      if (gen !== this.matchGen) {
        return;
      }
      this.emitError(err);
    }
  }

  async play(point: number): Promise<void> {
    if (this.botThinking || this.humanActionPending) {
      return;
    }
    await this.applyHumanAction({ type: "play", point });
  }

  async pass(): Promise<void> {
    if (this.botThinking || this.humanActionPending) {
      return;
    }
    await this.applyHumanAction({ type: "pass" });
  }

  async resign(player: Color): Promise<void> {
    const gen = ++this.matchGen;
    this.stopClock();
    this.setThinking(false);
    this.humanActionPending = false;
    try {
      const resp = await this.send({ type: "resign", player });
      if (gen !== this.matchGen) {
        return;
      }
      this.latestSnapshot = resp.snapshot;
      this.emit({
        kind: "snapshot",
        snapshot: resp.snapshot,
        clocks: this.currentClockState(),
      });
    } catch (err: unknown) {
      if (gen !== this.matchGen) {
        return;
      }
      if (err instanceof Error && err.message.includes("already finished")) {
        try {
          const snapResp = await this.send({ type: "snapshot" });
          if (gen !== this.matchGen) {
            return;
          }
          this.latestSnapshot = snapResp.snapshot;
          this.emit({
            kind: "snapshot",
            snapshot: snapResp.snapshot,
            clocks: this.currentClockState(),
          });
          return;
        } catch {
          this.emitError(err);
          return;
        }
      }
      this.emitError(err);
    }
  }

  stop(): void {
    this.matchGen++;
    this.stopClock();
    this.setThinking(false);
    this.humanActionPending = false;
    this.latestSnapshot = null;
    this.config = null;
  }

  dispose(): void {
    this.stop();
    this.client.dispose();
  }

  private async applyHumanAction(req: WasmRpcRequest): Promise<void> {
    const gen = this.matchGen;
    const mover = this.playerColor;
    this.humanActionPending = true;
    try {
      const resp = await this.send(req);
      if (gen !== this.matchGen) {
        return;
      }
      this.advanceClockAfterMove(mover, resp.snapshot);
      this.latestSnapshot = resp.snapshot;
      const startBot =
        resp.snapshot.status === "playing" &&
        resp.snapshot.turn === this.botColor;
      if (startBot) {
        this.setThinking(true);
      }
      this.emit({
        kind: "snapshot",
        snapshot: resp.snapshot,
        clocks: this.currentClockState(),
      });

      if (startBot) {
        void this.runBotTurn(gen);
      }
    } catch (err: unknown) {
      if (gen !== this.matchGen) {
        return;
      }
      this.emitError(err);
    } finally {
      if (gen === this.matchGen) {
        this.humanActionPending = false;
      }
    }
  }

  private async runBotTurn(gen: number): Promise<void> {
    this.setThinking(true);
    const startedAt = this.now();
    const targetDelayMs = this.pickBotDelayMs();
    try {
      const resp = await this.send({ type: "bot_move" });
      if (this.isTurnCanceled(gen)) {
        return;
      }

      const elapsed = this.now() - startedAt;
      const remainingDelay = targetDelayMs - elapsed;
      if (remainingDelay > 0) {
        await new Promise<void>((resolve) => {
          setTimeout(resolve, remainingDelay);
        });
      }
      if (this.isTurnCanceled(gen)) {
        return;
      }

      this.setThinking(false);
      this.advanceClockAfterMove(this.botColor, resp.snapshot);
      this.latestSnapshot = resp.snapshot;
      this.emit({
        kind: "snapshot",
        snapshot: resp.snapshot,
        clocks: this.currentClockState(),
        ...(resp.botMove !== undefined ? { botMove: resp.botMove } : {}),
      });
    } catch (err: unknown) {
      if (gen !== this.matchGen) {
        return;
      }
      this.setThinking(false);
      this.emitError(err);
    }
  }

  private isTurnCanceled(gen: number): boolean {
    return gen !== this.matchGen || this.timeoutSent;
  }

  private pickBotDelayMs(): number {
    const [minMs, maxMs] =
      this.overrideDelayRange ??
      (this.config?.timeControl.kind === "fischer"
        ? TIMED_BOT_DELAY_MS
        : UNTIMED_BOT_DELAY_MS);
    const span = Math.max(0, maxMs - minMs);
    let target = minMs + this.randomFn() * span;
    if (
      this.overrideDelayRange === null &&
      this.config?.timeControl.kind === "fischer" &&
      this.activeClockColor === this.botColor
    ) {
      const botRem = this.botColor === "black" ? this.blackMs : this.whiteMs;
      if (botRem < 15_000) {
        target = Math.min(target, Math.max(220, botRem * 0.12));
      }
    }
    return Math.round(target);
  }

  private async send(req: WasmRpcRequest): Promise<ParsedRpcResponse> {
    const raw = await this.client.call(JSON.stringify(req));
    return parseRpcResponse(raw);
  }

  private initClock(config: GameConfig, _snapshot: GameSnapshot): void {
    this.stopClock();
    if (config.timeControl.kind !== "fischer") {
      this.activeClockColor = null;
      return;
    }
    this.blackMs = config.timeControl.baseMs;
    this.whiteMs = config.timeControl.baseMs;
    this.activeClockColor = null;
  }

  private advanceClockAfterMove(mover: Color, snapshot: GameSnapshot): void {
    if (!this.config || this.config.timeControl.kind !== "fischer") {
      return;
    }
    if (snapshot.status === "finished") {
      this.deductElapsed();
      this.stopClock();
      return;
    }
    const wasTicking = this.activeClockColor !== null;
    if (wasTicking) {
      this.deductElapsed();
      const inc = this.config.timeControl.incrementMs;
      if (mover === "black") {
        this.blackMs += inc;
      } else {
        this.whiteMs += inc;
      }
      this.activeClockColor = snapshot.turn;
      this.lastTickAt = this.now();
      return;
    }
    if (snapshot.moveCount >= 2) {
      this.activeClockColor = snapshot.turn;
      this.lastTickAt = this.now();
      this.clockTimer = setInterval(() => {
        this.tickClock();
      }, 100);
    }
  }

  private deductElapsed(): void {
    if (!this.activeClockColor) {
      return;
    }
    const current = this.now();
    const dt = Math.max(0, current - this.lastTickAt);
    this.lastTickAt = current;
    if (this.activeClockColor === "black") {
      this.blackMs = Math.max(0, this.blackMs - dt);
    } else {
      this.whiteMs = Math.max(0, this.whiteMs - dt);
    }
  }

  private tickClock(): void {
    if (!this.activeClockColor || !this.latestSnapshot) {
      return;
    }
    this.deductElapsed();
    const activeRemaining =
      this.activeClockColor === "black" ? this.blackMs : this.whiteMs;

    if (activeRemaining <= 0 && !this.timeoutSent) {
      this.timeoutSent = true;
      const flaggedPlayer = this.activeClockColor;
      this.stopClock();
      void this.handleTimeout(this.matchGen, flaggedPlayer);
      return;
    }

    this.emit({
      kind: "snapshot",
      snapshot: this.latestSnapshot,
      clocks: this.currentClockState(),
    });
  }

  private async handleTimeout(gen: number, player: Color): Promise<void> {
    this.setThinking(false);
    try {
      const resp = await this.send({ type: "timeout", player });
      if (gen !== this.matchGen) {
        return;
      }
      this.latestSnapshot = resp.snapshot;
      this.emit({
        kind: "snapshot",
        snapshot: resp.snapshot,
        clocks: this.currentClockState(),
      });
    } catch (err: unknown) {
      if (gen !== this.matchGen) {
        return;
      }
      this.emitError(err);
    }
  }

  private currentClockState(): ClockState | null {
    if (!this.config || this.config.timeControl.kind !== "fischer") {
      return null;
    }
    return {
      blackMs: Math.ceil(this.blackMs),
      whiteMs: Math.ceil(this.whiteMs),
      activeColor: this.activeClockColor,
    };
  }

  private stopClock(): void {
    if (this.clockTimer !== null) {
      clearInterval(this.clockTimer);
      this.clockTimer = null;
    }
    this.activeClockColor = null;
  }

  private setThinking(thinking: boolean): void {
    if (this.botThinking === thinking) {
      return;
    }
    this.botThinking = thinking;
    this.emit({ kind: "thinking", thinking });
  }

  private emitError(err: unknown): void {
    const message = err instanceof Error ? err.message : String(err);
    this.emit({ kind: "error", message });
  }

  private emit(event: MatchEvent): void {
    for (const listener of this.listeners) {
      listener(event);
    }
  }
}
