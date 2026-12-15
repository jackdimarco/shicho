import { describe, expect, it, vi } from "vitest";
import {
  buildPreviewSnapshot,
  CELL_BLACK,
  type GameSnapshot,
} from "../protocol/snapshot.ts";
import type { Color } from "../protocol/types.ts";
import { GameSessionStore, type SoundCue } from "./GameSessionStore.ts";
import type {
  GameTransport,
  MatchEvent,
  MatchEventListener,
  StartLocalMatchParams,
} from "./transport.ts";

class FakeTransport implements GameTransport {
  private readonly listeners = new Set<MatchEventListener>();
  readonly startCalls: StartLocalMatchParams[] = [];
  readonly playCalls: number[] = [];
  passCalls = 0;
  readonly resignCalls: Color[] = [];
  stopCalls = 0;

  subscribe(listener: MatchEventListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  startLocalMatch(params: StartLocalMatchParams): Promise<void> {
    this.startCalls.push(params);
    return Promise.resolve();
  }

  play(point: number): Promise<void> {
    this.playCalls.push(point);
    return Promise.resolve();
  }

  pass(): Promise<void> {
    this.passCalls++;
    return Promise.resolve();
  }

  resign(player: Color): Promise<void> {
    this.resignCalls.push(player);
    return Promise.resolve();
  }

  stop(): void {
    this.stopCalls++;
  }

  dispose(): void {
    this.listeners.clear();
  }

  emit(event: MatchEvent): void {
    for (const listener of this.listeners) {
      listener(event);
    }
  }
}

import type { GameConfig } from "../protocol/types.ts";
import type {
  RemoteRoomClient,
  RemoteRoomEvent,
  RemoteRoomListener,
} from "./RemoteWsTransport.ts";

class FakeRemoteClient implements RemoteRoomClient {
  private readonly listeners = new Set<RemoteRoomListener>();
  readonly createdConfigs: GameConfig[] = [];
  readonly joinedCodes: string[] = [];
  readonly playedPoints: number[] = [];
  rematchCalls = 0;
  leaveCalls = 0;

  subscribe(listener: RemoteRoomListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  createRoom(config: GameConfig): Promise<void> {
    this.createdConfigs.push(config);
    return Promise.resolve();
  }

  joinOrReconnect(code: string): Promise<void> {
    this.joinedCodes.push(code);
    return Promise.resolve();
  }

  play(point: number): void {
    this.playedPoints.push(point);
  }

  pass(): void {
    return;
  }

  resign(): void {
    return;
  }

  rematch(): void {
    this.rematchCalls++;
  }

  leave(): void {
    this.leaveCalls++;
  }

  dispose(): void {
    this.listeners.clear();
  }

  emit(event: RemoteRoomEvent): void {
    for (const listener of this.listeners) {
      listener(event);
    }
  }
}

describe("GameSessionStore", () => {
  it("updates live preview snapshot on preset and custom config edits and clamps captureTarget", () => {
    const transport = new FakeTransport();
    const store = new GameSessionStore({ transport });

    expect(store.getSnapshot().phase).toBe("setup");
    expect(store.getSnapshot().snapshot.boardSize).toBe(5);

    store.selectPreset("deep-13");
    expect(store.getSnapshot().draftConfig.boardSize).toBe(13);
    expect(store.getSnapshot().snapshot.boardSize).toBe(13);

    store.updateCustomConfig({ captureTarget: 45, opening: "crosscut" });
    expect(store.getSnapshot().selectedPresetId).toBe("custom");
    expect(store.getSnapshot().draftConfig.captureTarget).toBe(45);
    expect(
      store.getSnapshot().snapshot.cells.filter((c) => c !== 0),
    ).toHaveLength(4);

    store.updateCustomConfig({ boardSize: 5 });
    expect(store.getSnapshot().draftConfig.captureTarget).toBe(10);
    expect(store.getSnapshot().snapshot.boardSize).toBe(5);
  });

  it("runs setup -> starting -> playing -> finished -> rematch -> setup with turn guards and sound cues", () => {
    const transport = new FakeTransport();
    const store = new GameSessionStore({ transport, randomFn: () => 0.1 });
    const cues: SoundCue[] = [];
    store.subscribeSound((cue) => {
      cues.push(cue);
    });

    store.selectPreset("crosscut-duel");
    store.setDifficulty("strong");
    store.startMatch();

    expect(store.getSnapshot().phase).toBe("starting");
    expect(store.getSnapshot().playerColor).toBe("black");
    expect(transport.startCalls).toHaveLength(1);
    expect(transport.startCalls[0]?.difficulty).toBe("strong");

    const base = buildPreviewSnapshot(store.getSnapshot().draftConfig);
    transport.emit({ kind: "snapshot", snapshot: base, clocks: null });
    expect(store.getSnapshot().phase).toBe("playing");
    expect(cues).toEqual([]);

    store.play(0);
    expect(transport.playCalls).toEqual([0]);

    const afterBlack: GameSnapshot = {
      ...base,
      cells: base.cells.map((c, idx) => (idx === 0 ? CELL_BLACK : c)),
      turn: "white",
      moveCount: 1,
      lastMove: { player: "black", point: 0, captured: [] },
    };
    transport.emit({ kind: "snapshot", snapshot: afterBlack, clocks: null });
    expect(cues).toEqual(["place"]);

    store.play(1);
    expect(transport.playCalls).toEqual([0]);

    const finished: GameSnapshot = {
      ...afterBlack,
      turn: "white",
      captures: { black: 1, white: 0 },
      moveCount: 2,
      lastMove: { player: "black", point: 2, captured: [1] },
      status: "finished",
      winner: "black",
      endReason: "capture_target",
    };
    transport.emit({ kind: "snapshot", snapshot: finished, clocks: null });
    expect(store.getSnapshot().phase).toBe("finished");
    expect(cues).toEqual(["place", "capture", "win"]);

    store.rematch();
    expect(store.getSnapshot().phase).toBe("starting");
    expect(transport.startCalls).toHaveLength(2);

    store.returnToSetup();
    expect(store.getSnapshot().phase).toBe("setup");
    expect(transport.stopCalls).toBe(1);
  });

  it("returns to setup with error if match boot fails, and allows resigning while bot thinks", () => {
    const transport = new FakeTransport();
    const store = new GameSessionStore({ transport });
    const listener = vi.fn();
    store.subscribe(listener);

    store.startMatch();
    transport.emit({ kind: "error", message: "wasm failed" });
    expect(store.getSnapshot().phase).toBe("setup");
    expect(store.getSnapshot().error).toBe("wasm failed");

    store.clearError();
    expect(store.getSnapshot().error).toBeNull();

    store.startMatch();
    const base = buildPreviewSnapshot(store.getSnapshot().draftConfig);
    transport.emit({ kind: "snapshot", snapshot: base, clocks: null });
    transport.emit({ kind: "thinking", thinking: true });

    store.play(10);
    expect(transport.playCalls).toEqual([]);

    store.resign();
    expect(transport.resignCalls).toEqual(["black"]);
    expect(listener).toHaveBeenCalled();
  });

  it("handles remote room lifecycle: create -> waiting -> playing -> grace_pause -> finished -> rematch", () => {
    const transport = new FakeTransport();
    const remote = new FakeRemoteClient();
    const store = new GameSessionStore({ transport, remote });

    store.createRoom();
    expect(store.getSnapshot().mode).toBe("remote");
    expect(store.getSnapshot().phase).toBe("starting");
    expect(remote.createdConfigs).toHaveLength(1);

    const baseGame = buildPreviewSnapshot(store.getSnapshot().draftConfig);
    remote.emit({
      kind: "room_state",
      shareUrl: "http://localhost/room/ABC234",
      clocks: null,
      state: {
        code: "ABC234",
        phase: "waiting",
        yourColor: "black",
        seats: [
          {
            color: "black",
            player: { id: "1", displayName: "Player 1", isGuest: true },
            connected: true,
            rematchReady: false,
          },
        ],
        game: baseGame,
        clocks: null,
        graceRemainingMs: 0,
        gracePlayer: null,
        matchNumber: 1,
      },
    });

    expect(store.getSnapshot().phase).toBe("waiting");
    expect(store.getSnapshot().room?.code).toBe("ABC234");

    remote.emit({
      kind: "room_state",
      shareUrl: "http://localhost/room/ABC234",
      clocks: null,
      state: {
        code: "ABC234",
        phase: "playing",
        yourColor: "black",
        seats: [
          {
            color: "black",
            player: { id: "1", displayName: "Player 1", isGuest: true },
            connected: true,
            rematchReady: false,
          },
          {
            color: "white",
            player: { id: "2", displayName: "Player 2", isGuest: true },
            connected: true,
            rematchReady: false,
          },
        ],
        game: baseGame,
        clocks: null,
        graceRemainingMs: 0,
        gracePlayer: null,
        matchNumber: 1,
      },
    });

    expect(store.getSnapshot().phase).toBe("playing");
    store.play(12);
    expect(remote.playedPoints).toEqual([12]);

    remote.emit({
      kind: "room_state",
      shareUrl: "http://localhost/room/ABC234",
      clocks: null,
      state: {
        code: "ABC234",
        phase: "finished",
        yourColor: "black",
        seats: [
          {
            color: "black",
            player: { id: "1", displayName: "Player 1", isGuest: true },
            connected: true,
            rematchReady: false,
          },
          {
            color: "white",
            player: { id: "2", displayName: "Player 2", isGuest: true },
            connected: true,
            rematchReady: true,
          },
        ],
        game: {
          ...baseGame,
          status: "finished",
          winner: "black",
          endReason: "resign",
        },
        clocks: null,
        graceRemainingMs: 0,
        gracePlayer: null,
        matchNumber: 1,
      },
    });

    expect(store.getSnapshot().room?.opponentRematchReady).toBe(true);
    store.rematch();
    expect(remote.rematchCalls).toBe(1);
  });
});
