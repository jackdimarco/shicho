import { describe, expect, it, vi } from "vitest";
import { AppStore } from "./AppStore.ts";

describe("AppStore (pure TS external store)", () => {
  it("notifies subscribers on theme and preset changes without redundant emits", () => {
    const store = new AppStore("slate");
    const listener = vi.fn();
    const unsubscribe = store.subscribe(listener);

    expect(store.getSnapshot().theme).toBe("slate");

    store.setTheme("slate");
    expect(listener).toHaveBeenCalledTimes(0);

    store.setTheme("goban");
    expect(store.getSnapshot().theme).toBe("goban");
    expect(listener).toHaveBeenCalledTimes(1);

    store.selectPreset("classic-atari");
    expect(store.getSnapshot().selectedPresetId).toBe("classic-atari");
    expect(listener).toHaveBeenCalledTimes(2);

    unsubscribe();
    store.setTheme("paper");
    expect(listener).toHaveBeenCalledTimes(2);
  });
});
