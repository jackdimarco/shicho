import { describe, expect, it, vi } from "vitest";
import { PreferencesStore, type StorageLike } from "./PreferencesStore.ts";

function createMemoryStorage(initial: Record<string, string> = {}): StorageLike {
  const map = new Map<string, string>(Object.entries(initial));
  return {
    getItem(key) {
      return map.get(key) ?? null;
    },
    setItem(key, value) {
      map.set(key, value);
    },
  };
}

describe("PreferencesStore", () => {
  it("starts with Vermilion and only publishes changes", () => {
    const store = new PreferencesStore(createMemoryStorage());
    const listener = vi.fn();
    const unsubscribe = store.subscribe(listener);
    expect(store.getSnapshot()).toEqual({
      theme: "vermilion",
      showCoords: false,
      showHoverHints: true,
      soundEnabled: true,
    });

    store.setTheme("vermilion");
    expect(listener).not.toHaveBeenCalled();
    store.setTheme("jade");
    store.setTheme("jade");
    expect(listener).toHaveBeenCalledTimes(1);
    store.toggleSound();
    expect(store.getSnapshot().soundEnabled).toBe(false);
    unsubscribe();
    store.setShowCoords(true);
    expect(listener).toHaveBeenCalledTimes(2);
  });

  it.each(["vermilion", "jade", "kintsugi"] as const)("restores %s with the board and audio settings", (theme) => {
    const storage = createMemoryStorage();
    const store = new PreferencesStore(storage);
    store.setTheme(theme);
    store.setShowCoords(true);
    store.setShowHoverHints(false);
    store.setSoundEnabled(false);
    expect(new PreferencesStore(storage).getSnapshot()).toEqual(store.getSnapshot());
  });

  it("migrates display and audio preferences independently of the old board", () => {
    const storage = createMemoryStorage({
      "shicho.preferences.v1": JSON.stringify({
        theme: "kintsugi", showCoords: true, showHoverHints: false, soundEnabled: false,
      }),
    });
    const store = new PreferencesStore(storage);
    expect(store.getSnapshot()).toEqual({
      theme: "vermilion", showCoords: true, showHoverHints: false, soundEnabled: false,
    });
    store.setTheme("jade");
    expect(new PreferencesStore(storage).getSnapshot().theme).toBe("jade");
  });

  it.each(["{not-json", "null", '{"theme":"neon"}'])("ignores invalid settings %s", (raw) => {
    const storage = createMemoryStorage({ "shicho.preferences.v2": raw });
    expect(new PreferencesStore(storage).getSnapshot()).toEqual(new PreferencesStore(null).getSnapshot());
  });
});
