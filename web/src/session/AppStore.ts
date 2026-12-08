import { DEFAULT_PRESETS, type FormatPreset } from "../protocol/types.ts";

export type ThemeId = "slate" | "goban" | "paper";

export interface AppSnapshot {
  readonly theme: ThemeId;
  readonly selectedPresetId: string;
  readonly presets: readonly FormatPreset[];
}

type Listener = () => void;

export class AppStore {
  private snapshot: AppSnapshot;
  private readonly listeners = new Set<Listener>();

  constructor(initialTheme: ThemeId = "slate") {
    this.snapshot = {
      theme: initialTheme,
      selectedPresetId: DEFAULT_PRESETS[0]?.id ?? "standard-9",
      presets: DEFAULT_PRESETS,
    };
    this.applyThemeAttribute(initialTheme);
  }

  getSnapshot = (): AppSnapshot => this.snapshot;

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  setTheme(theme: ThemeId): void {
    if (this.snapshot.theme === theme) {
      return;
    }
    this.snapshot = { ...this.snapshot, theme };
    this.applyThemeAttribute(theme);
    this.emit();
  }

  selectPreset(presetId: string): void {
    if (this.snapshot.selectedPresetId === presetId) {
      return;
    }
    this.snapshot = { ...this.snapshot, selectedPresetId: presetId };
    this.emit();
  }

  private applyThemeAttribute(theme: ThemeId): void {
    if (typeof document !== "undefined") {
      document.documentElement.dataset["theme"] = theme;
    }
  }

  private emit(): void {
    for (const listener of this.listeners) {
      listener();
    }
  }
}

export const appStore = new AppStore();
