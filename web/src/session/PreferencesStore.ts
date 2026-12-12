export type ThemeId = "kintsugi" | "porcelain" | "goban";

export interface Preferences {
  readonly theme: ThemeId;
  readonly showCoords: boolean;
  readonly showHoverHints: boolean;
  readonly soundEnabled: boolean;
}

export interface StorageLike {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

const STORAGE_KEY = "shicho.preferences.v1";

const DEFAULT_PREFERENCES: Preferences = {
  theme: "kintsugi",
  showCoords: false,
  showHoverHints: true,
  soundEnabled: true,
};

type Listener = () => void;

function isThemeId(value: unknown): value is ThemeId {
  return value === "kintsugi" || value === "porcelain" || value === "goban";
}

function getBrowserStorage(): StorageLike | null {
  try {
    if (typeof window !== "undefined" && "localStorage" in window) {
      return window.localStorage;
    }
  } catch {
    return null;
  }
  return null;
}

function loadPreferences(storage: StorageLike | null): Preferences {
  if (!storage) {
    return DEFAULT_PREFERENCES;
  }
  try {
    const raw = storage.getItem(STORAGE_KEY);
    if (!raw) {
      return DEFAULT_PREFERENCES;
    }
    const parsed: unknown = JSON.parse(raw);
    if (typeof parsed !== "object" || parsed === null) {
      return DEFAULT_PREFERENCES;
    }
    const obj = parsed as Record<string, unknown>;
    return {
      theme: isThemeId(obj["theme"]) ? obj["theme"] : DEFAULT_PREFERENCES.theme,
      showCoords:
        typeof obj["showCoords"] === "boolean"
          ? obj["showCoords"]
          : DEFAULT_PREFERENCES.showCoords,
      showHoverHints:
        typeof obj["showHoverHints"] === "boolean"
          ? obj["showHoverHints"]
          : DEFAULT_PREFERENCES.showHoverHints,
      soundEnabled:
        typeof obj["soundEnabled"] === "boolean"
          ? obj["soundEnabled"]
          : DEFAULT_PREFERENCES.soundEnabled,
    };
  } catch {
    return DEFAULT_PREFERENCES;
  }
}

export class PreferencesStore {
  private snapshot: Preferences;
  private readonly storage: StorageLike | null;
  private readonly listeners = new Set<Listener>();

  constructor(storage: StorageLike | null = getBrowserStorage()) {
    this.storage = storage;
    this.snapshot = loadPreferences(storage);
    this.applyThemeAttribute(this.snapshot.theme);
  }

  getSnapshot = (): Preferences => this.snapshot;

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  setTheme(theme: ThemeId): void {
    this.update({ theme });
  }

  setShowCoords(showCoords: boolean): void {
    this.update({ showCoords });
  }

  setShowHoverHints(showHoverHints: boolean): void {
    this.update({ showHoverHints });
  }

  setSoundEnabled(soundEnabled: boolean): void {
    this.update({ soundEnabled });
  }

  toggleSound(): void {
    this.update({ soundEnabled: !this.snapshot.soundEnabled });
  }

  private update(patch: Partial<Preferences>): void {
    const next: Preferences = { ...this.snapshot, ...patch };
    if (
      next.theme === this.snapshot.theme &&
      next.showCoords === this.snapshot.showCoords &&
      next.showHoverHints === this.snapshot.showHoverHints &&
      next.soundEnabled === this.snapshot.soundEnabled
    ) {
      return;
    }
    this.snapshot = next;
    this.applyThemeAttribute(next.theme);
    this.persist(next);
    for (const listener of this.listeners) {
      listener();
    }
  }

  private persist(prefs: Preferences): void {
    if (!this.storage) {
      return;
    }
    try {
      this.storage.setItem(STORAGE_KEY, JSON.stringify(prefs));
    } catch {
      return;
    }
  }

  private applyThemeAttribute(theme: ThemeId): void {
    if (typeof document !== "undefined") {
      document.documentElement.dataset["theme"] = theme;
    }
  }
}

export const preferencesStore = new PreferencesStore();
