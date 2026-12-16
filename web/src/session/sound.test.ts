import { describe, expect, it, vi } from "vitest";
import { SoundEngine } from "./sound.ts";

describe("SoundEngine", () => {
  it("skips creating AudioContext while muted", () => {
    const createContext = vi.fn(() => null);
    const engine = new SoundEngine({
      isEnabled: () => false,
      createContext,
    });

    engine.play("place");
    engine.play("capture");
    engine.play("win");
    expect(createContext).not.toHaveBeenCalled();
  });

  it("no-ops safely when AudioContext is unavailable", () => {
    const createContext = vi.fn(() => null);
    const engine = new SoundEngine({
      isEnabled: () => true,
      createContext,
    });

    expect(() => {
      engine.unlock();
      engine.play("place");
      engine.play("pass");
      engine.play("draw");
    }).not.toThrow();
    expect(createContext).toHaveBeenCalledTimes(4);
  });

  it("unlocks and primes a suspended AudioContext synchronously on user gesture", () => {
    const start = vi.fn();
    const connect = vi.fn();
    const resume = vi.fn(() => {
      fakeCtx.state = "running";
      return Promise.resolve();
    });
    const fakeCtx = {
      state: "suspended" as AudioContextState,
      sampleRate: 44100,
      currentTime: 0,
      destination: {},
      resume,
      close: vi.fn(() => Promise.resolve()),
      createBuffer: vi.fn(() => ({ getChannelData: () => new Float32Array(1) })),
      createBufferSource: vi.fn(() => ({ buffer: null, connect, start, stop: vi.fn() })),
    };

    const engine = new SoundEngine({
      isEnabled: () => true,
      createContext: () => fakeCtx as unknown as AudioContext,
    });

    engine.unlock();
    expect(resume).toHaveBeenCalledTimes(1);
    expect(start).toHaveBeenCalledWith(0);

    engine.unlock();
    expect(resume).toHaveBeenCalledTimes(1);
    expect(start).toHaveBeenCalledTimes(1);
  });

  it("skips unlock while muted", () => {
    const createContext = vi.fn(() => null);
    const engine = new SoundEngine({
      isEnabled: () => false,
      createContext,
    });

    engine.unlock();
    expect(createContext).not.toHaveBeenCalled();
  });

  it("defers cue playback until suspended AudioContext resumes", async () => {
    const oscStart = vi.fn();
    let resolveResume!: () => void;
    const resume = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          resolveResume = () => {
            fakeCtx.state = "running";
            resolve();
          };
        }),
    );
    const fakeCtx = {
      state: "suspended" as AudioContextState,
      sampleRate: 44100,
      currentTime: 0,
      destination: {},
      resume,
      close: vi.fn(() => Promise.resolve()),
      createOscillator: vi.fn(() => ({
        type: "sine",
        frequency: { setValueAtTime: vi.fn(), exponentialRampToValueAtTime: vi.fn() },
        connect: vi.fn(),
        start: oscStart,
        stop: vi.fn(),
      })),
      createGain: vi.fn(() => ({
        gain: {
          setValueAtTime: vi.fn(),
          linearRampToValueAtTime: vi.fn(),
          exponentialRampToValueAtTime: vi.fn(),
        },
        connect: vi.fn(),
      })),
    };

    const engine = new SoundEngine({
      isEnabled: () => true,
      createContext: () => fakeCtx as unknown as AudioContext,
    });

    engine.play("pass");
    expect(resume).toHaveBeenCalledTimes(1);
    expect(oscStart).not.toHaveBeenCalled();

    resolveResume();
    await Promise.resolve();
    expect(oscStart).toHaveBeenCalledTimes(1);
  });
});
