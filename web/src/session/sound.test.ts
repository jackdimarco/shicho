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
      engine.play("place");
      engine.play("pass");
      engine.play("draw");
    }).not.toThrow();
    expect(createContext).toHaveBeenCalledTimes(3);
  });
});
