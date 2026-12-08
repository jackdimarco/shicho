import { useSyncExternalStore } from "react";
import { appStore, type ThemeId } from "../session/AppStore.ts";
import { cx } from "../styles/cx.ts";
import styles from "./App.module.css";

const THEMES: readonly { readonly id: ThemeId; readonly label: string }[] = [
  { id: "slate", label: "Slate" },
  { id: "goban", label: "Goban" },
  { id: "paper", label: "Paper" },
];

export function App() {
  const state = useSyncExternalStore(appStore.subscribe, appStore.getSnapshot);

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
                state.theme === t.id && styles.themeButtonActive,
              )}
              onClick={() => {
                appStore.setTheme(t.id);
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
            Repository scaffold verified. Choose a format preset below as we
            build the Go engine, MCTS bot, SVG board, and ephemeral multiplayer
            rooms.
          </p>

          <div className={styles.presetGrid}>
            {state.presets.map((preset) => {
              const active = state.selectedPresetId === preset.id;
              return (
                <button
                  key={preset.id}
                  type="button"
                  className={cx(
                    styles.presetCard,
                    active && styles.presetCardActive,
                  )}
                  onClick={() => {
                    appStore.selectPreset(preset.id);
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
