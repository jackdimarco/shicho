import { useState, useSyncExternalStore } from "react";
import { DEFAULT_PRESETS } from "../protocol/types.ts";
import { preferencesStore, type ThemeId } from "../session/PreferencesStore.ts";
import { cx } from "../styles/cx.ts";
import styles from "./App.module.css";

const THEMES: readonly { readonly id: ThemeId; readonly label: string }[] = [
  { id: "kintsugi", label: "Kintsugi" },
  { id: "porcelain", label: "Porcelain" },
  { id: "goban", label: "Goban" },
];

export function App() {
  const prefs = useSyncExternalStore(
    preferencesStore.subscribe,
    preferencesStore.getSnapshot,
  );
  const [selectedPresetId, setSelectedPresetId] = useState(
    DEFAULT_PRESETS[0]?.id ?? "standard-9",
  );

  return (
    <div className={styles.shell}>
      <header className={styles.header}>
        <div className={styles.brand}>
          <span className={styles.wordmark}>SHICHO</span>
          <span className={styles.tagline}>Capture Go</span>
        </div>

        <nav className={styles.themeBar} aria-label="Board theme">
          {THEMES.map((t) => (
            <button
              key={t.id}
              type="button"
              className={cx(
                styles.themeButton,
                prefs.theme === t.id && styles.themeButtonActive,
              )}
              onClick={() => {
                preferencesStore.setTheme(t.id);
              }}
            >
              {t.label}
            </button>
          ))}
        </nav>
      </header>

      <main className={styles.main}>
        <section className={styles.card}>
          <h1 className={styles.title}>Play Capture Go</h1>
          <p className={styles.subtitle}>
            Choose a format preset below.
          </p>

          <div className={styles.presetGrid}>
            {DEFAULT_PRESETS.map((preset) => {
              const active = selectedPresetId === preset.id;
              return (
                <button
                  key={preset.id}
                  type="button"
                  className={cx(
                    styles.presetCard,
                    active && styles.presetCardActive,
                  )}
                  onClick={() => {
                    setSelectedPresetId(preset.id);
                  }}
                >
                  <span className={styles.presetName}>{preset.name}</span>
                  <span className={styles.presetDesc}>
                    {preset.description}
                  </span>
                </button>
              );
            })}
          </div>
        </section>
      </main>
    </div>
  );
}
