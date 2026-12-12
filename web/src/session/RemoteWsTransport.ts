import {
  parseCreateRoomResponse,
  parseJoinRoomResponse,
  parseWSServerMessage,
  type RoomState,
} from "../protocol/room.ts";
import type { GameConfig } from "../protocol/types.ts";
import type { ClockState } from "./transport.ts";

export type RemoteRoomEvent =
  | {
      readonly kind: "room_state";
      readonly state: RoomState;
      readonly clocks: ClockState | null;
      readonly shareUrl: string;
    }
  | { readonly kind: "reconnecting"; readonly reconnecting: boolean }
  | { readonly kind: "expired" }
  | { readonly kind: "error"; readonly message: string };

export type RemoteRoomListener = (event: RemoteRoomEvent) => void;

export interface RemoteRoomClient {
  subscribe(listener: RemoteRoomListener): () => void;
  createRoom(config: GameConfig): Promise<void>;
  joinOrReconnect(code: string): Promise<void>;
  play(point: number): void;
  pass(): void;
  resign(): void;
  rematch(): void;
  leave(): void;
  dispose(): void;
}

const SEAT_STORAGE_PREFIX = "shicho.seat.";
const RECONNECT_DELAYS_MS = [600, 1200, 2000, 3000, 4000, 5000] as const;

export function parseRoomCodeFromPath(pathname: string): string | null {
  const match = /^\/room\/([A-Za-z0-9]{4,12})\/?$/.exec(pathname);
  const code = match?.[1];
  return code ? code.toUpperCase() : null;
}

function getSeatStorageKey(code: string): string {
  return `${SEAT_STORAGE_PREFIX}${code.toUpperCase()}`;
}

function readStoredSeatToken(code: string): string | null {
  try {
    if (typeof window === "undefined") {
      return null;
    }
    return window.sessionStorage.getItem(getSeatStorageKey(code));
  } catch {
    return null;
  }
}

function writeStoredSeatToken(code: string, token: string): void {
  try {
    if (typeof window !== "undefined") {
      window.sessionStorage.setItem(getSeatStorageKey(code), token);
    }
  } catch {
    return;
  }
}

function clearStoredSeatToken(code: string): void {
  try {
    if (typeof window !== "undefined") {
      window.sessionStorage.removeItem(getSeatStorageKey(code));
    }
  } catch {
    return;
  }
}

function buildShareUrl(code: string): string {
  if (typeof window === "undefined") {
    return `/room/${code}`;
  }
  return `${window.location.origin}/room/${code}`;
}

function buildWebSocketUrl(code: string, token: string): string {
  const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
  return `${proto}//${window.location.host}/ws/rooms/${encodeURIComponent(code)}?token=${encodeURIComponent(token)}`;
}

async function readErrorMessage(resp: Response, fallback: string): Promise<string> {
  try {
    const data: unknown = await resp.json();
    if (
      typeof data === "object" &&
      data !== null &&
      typeof (data as Record<string, unknown>)["error"] === "string"
    ) {
      return (data as Record<string, unknown>)["error"] as string;
    }
  } catch {
    return fallback;
  }
  return fallback;
}

export class RemoteWsTransport implements RemoteRoomClient {
  private readonly listeners = new Set<RemoteRoomListener>();

  private sessionGen = 0;
  private socket: WebSocket | null = null;
  private code: string | null = null;
  private token: string | null = null;
  private reconnectAttempt = 0;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  private latestState: RoomState | null = null;
  private baseClocks: ClockState | null = null;
  private baseClocksAt = 0;
  private clockTimer: ReturnType<typeof setInterval> | null = null;

  subscribe(listener: RemoteRoomListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  async createRoom(config: GameConfig): Promise<void> {
    this.leave();
    const gen = this.sessionGen;

    try {
      const resp = await fetch("/api/rooms", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ config }),
      });
      if (gen !== this.sessionGen) {
        return;
      }
      if (!resp.ok) {
        const msg = await readErrorMessage(resp, "Failed to create room");
        this.emit({ kind: "error", message: msg });
        return;
      }
      const parsed = parseCreateRoomResponse(await resp.json());
      if (gen !== this.sessionGen) {
        return;
      }
      if (!parsed.ok) {
        this.emit({ kind: "error", message: parsed.error });
        return;
      }

      const { code, seatToken } = parsed.value;
      writeStoredSeatToken(code, seatToken);
      this.syncBrowserPath(`/room/${code}`);
      this.openSocket(gen, code, seatToken);
    } catch (err: unknown) {
      if (gen !== this.sessionGen) {
        return;
      }
      this.emit({
        kind: "error",
        message: err instanceof Error ? err.message : "Network error",
      });
    }
  }

  async joinOrReconnect(rawCode: string): Promise<void> {
    this.leave();
    const gen = this.sessionGen;
    const code = rawCode.trim().toUpperCase();

    const storedToken = readStoredSeatToken(code);
    if (storedToken) {
      this.syncBrowserPath(`/room/${code}`);
      this.openSocket(gen, code, storedToken);
      return;
    }

    try {
      const resp = await fetch(`/api/rooms/${encodeURIComponent(code)}/join`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({}),
      });
      if (gen !== this.sessionGen) {
        return;
      }
      if (!resp.ok) {
        const msg = await readErrorMessage(resp, "Could not join room");
        this.emit({ kind: "error", message: msg });
        return;
      }
      const parsed = parseJoinRoomResponse(await resp.json());
      if (gen !== this.sessionGen) {
        return;
      }
      if (!parsed.ok) {
        this.emit({ kind: "error", message: parsed.error });
        return;
      }

      writeStoredSeatToken(parsed.value.code, parsed.value.seatToken);
      this.syncBrowserPath(`/room/${parsed.value.code}`);
      this.openSocket(gen, parsed.value.code, parsed.value.seatToken);
    } catch (err: unknown) {
      if (gen !== this.sessionGen) {
        return;
      }
      this.emit({
        kind: "error",
        message: err instanceof Error ? err.message : "Network error",
      });
    }
  }

  play(point: number): void {
    this.sendJSON({ type: "play", point });
  }

  pass(): void {
    this.sendJSON({ type: "pass" });
  }

  resign(): void {
    this.sendJSON({ type: "resign" });
  }

  rematch(): void {
    this.sendJSON({ type: "rematch" });
  }

  leave(): void {
    this.sessionGen++;
    this.clearTimers();
    if (this.socket) {
      this.socket.close(1000, "left room");
      this.socket = null;
    }
    this.code = null;
    this.token = null;
    this.latestState = null;
    this.baseClocks = null;
    this.reconnectAttempt = 0;
  }

  dispose(): void {
    this.leave();
    this.listeners.clear();
  }

  private openSocket(gen: number, code: string, token: string): void {
    this.code = code;
    this.token = token;
    const ws = new WebSocket(buildWebSocketUrl(code, token));
    this.socket = ws;
    let receivedState = false;

    ws.addEventListener("open", () => {
      if (gen !== this.sessionGen) {
        ws.close();
        return;
      }
      this.reconnectAttempt = 0;
      this.emit({ kind: "reconnecting", reconnecting: false });
    });

    ws.addEventListener("message", (event: MessageEvent<unknown>) => {
      if (gen !== this.sessionGen || typeof event.data !== "string") {
        return;
      }
      let decoded: unknown;
      try {
        decoded = JSON.parse(event.data);
      } catch {
        return;
      }
      const parsed = parseWSServerMessage(decoded);
      if (!parsed.ok) {
        return;
      }

      switch (parsed.value.type) {
        case "state": {
          receivedState = true;
          const st = parsed.value.state;
          this.latestState = st;
          this.updateBaseClocks(st);
          this.emit({
            kind: "room_state",
            state: st,
            clocks: this.interpolatedClocks(),
            shareUrl: buildShareUrl(st.code),
          });
          return;
        }
        case "error":
          this.emit({ kind: "error", message: parsed.value.error });
          return;
        case "expired":
          clearStoredSeatToken(code);
          this.leave();
          this.emit({ kind: "expired" });
          return;
        case "pong":
          return;
      }
    });

    ws.addEventListener("close", () => {
      if (gen !== this.sessionGen) {
        return;
      }
      this.socket = null;
      this.stopClockTimer();

      if (!receivedState && this.latestState === null) {
        clearStoredSeatToken(code);
        this.emit({
          kind: "error",
          message: "Room not found or session expired.",
        });
        return;
      }

      this.scheduleReconnect(gen);
    });
  }

  private scheduleReconnect(gen: number): void {
    if (!this.code || !this.token) {
      return;
    }
    if (this.reconnectAttempt >= 10) {
      this.emit({ kind: "reconnecting", reconnecting: false });
      this.emit({
        kind: "error",
        message: "Lost connection to room. Refresh to try again.",
      });
      return;
    }
    const idx = Math.min(this.reconnectAttempt, RECONNECT_DELAYS_MS.length - 1);
    const delay = RECONNECT_DELAYS_MS[idx] ?? 2000;
    this.reconnectAttempt++;
    this.emit({ kind: "reconnecting", reconnecting: true });

    const code = this.code;
    const token = this.token;
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      if (gen !== this.sessionGen) {
        return;
      }
      this.openSocket(gen, code, token);
    }, delay);
  }

  private updateBaseClocks(state: RoomState): void {
    this.stopClockTimer();
    if (!state.clocks) {
      this.baseClocks = null;
      return;
    }
    this.baseClocks = {
      blackMs: state.clocks.blackMs,
      whiteMs: state.clocks.whiteMs,
      activeColor: state.clocks.activeColor,
    };
    this.baseClocksAt = performance.now();

    if (state.phase === "playing" && state.clocks.activeColor !== null) {
      this.clockTimer = setInterval(() => {
        if (!this.latestState || !this.baseClocks) {
          return;
        }
        this.emit({
          kind: "room_state",
          state: this.latestState,
          clocks: this.interpolatedClocks(),
          shareUrl: buildShareUrl(this.latestState.code),
        });
      }, 100);
    }
  }

  private interpolatedClocks(): ClockState | null {
    if (!this.baseClocks) {
      return null;
    }
    if (!this.baseClocks.activeColor) {
      return this.baseClocks;
    }
    const dt = Math.max(0, performance.now() - this.baseClocksAt);
    return {
      blackMs:
        this.baseClocks.activeColor === "black"
          ? Math.max(0, Math.ceil(this.baseClocks.blackMs - dt))
          : this.baseClocks.blackMs,
      whiteMs:
        this.baseClocks.activeColor === "white"
          ? Math.max(0, Math.ceil(this.baseClocks.whiteMs - dt))
          : this.baseClocks.whiteMs,
      activeColor: this.baseClocks.activeColor,
    };
  }

  private sendJSON(payload: Record<string, unknown>): void {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return;
    }
    this.socket.send(JSON.stringify(payload));
  }

  private syncBrowserPath(path: string): void {
    if (typeof window !== "undefined" && window.location.pathname !== path) {
      window.history.replaceState(null, "", path);
    }
  }

  private stopClockTimer(): void {
    if (this.clockTimer !== null) {
      clearInterval(this.clockTimer);
      this.clockTimer = null;
    }
  }

  private clearTimers(): void {
    this.stopClockTimer();
    if (this.reconnectTimer !== null) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  private emit(event: RemoteRoomEvent): void {
    for (const listener of this.listeners) {
      listener(event);
    }
  }
}
