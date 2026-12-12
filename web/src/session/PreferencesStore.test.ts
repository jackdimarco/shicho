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
  it("starts with Kintsugi defaults and deduplicates no-op updates", () => {
    const store = new PreferencesStore(createMemoryStorage());
    const listener = vi.fn();
    const unsubscribe = store.subscribe(listener);

    expect(store.getSnapshot()).toEqual({
      theme: "kintsugi",
      showCoords: false,
      showHoverHints: true,
      soundEnabled: true,
    });

    store.setTheme("kintsugi");
    expect(listener).toHaveBeenCalledTimes(0);

    store.setTheme("porcelain");
    expect(store.getSnapshot().theme).toBe("porcelain");
    expect(listener).toHaveBeenCalledTimes(1);

    store.toggleSound();
    expect(store.getSnapshot().soundEnabled).toBe(false);
    expect(listener).toHaveBeenCalledTimes(2);

    unsubscribe();
    store.setShowCoords(true);
    expect(listener).toHaveBeenCalledTimes(2);
  });

  it("persists preferences and restores them across sessions", () => {
    const storage = createMemoryStorage();
    const first = new PreferencesStore(storage);
    first.setTheme("goban");
    first.setShowCoords(true);
    first.setShowHoverHints(false);
    first.setSoundEnabled(false);

    const restored = new PreferencesStore(storage);
    expect(restored.getSnapshot()).toEqual({
      theme: "goban",
      showCoords: true,
      showHoverHints: false,
      soundEnabled: false,
    });
  });

  it("falls back safely when stored JSON is corrupt or has unknown theme", () => {
    const corrupt = new PreferencesStore(
      createMemoryStorage({ "shicho.preferences.v1": "{not-json" }),
    );
    expect(corrupt.getSnapshot().theme).toBe("kintsugi");

    const invalidTheme = new PreferencesStore(
      createMemoryStorage({
        "shicho.preferences.v1": JSON.stringify({
          theme: "neon",
          showCoords: true,
        }),
      }),
    );
    expect(invalidTheme.getSnapshot().theme).toBe("kintsugi");
    expect(invalidTheme.getSnapshot().showCoords).toBe(true);
  });
});
