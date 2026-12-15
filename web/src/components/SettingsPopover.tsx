import { useRef } from "react";
import type { Preferences, ThemeId } from "../session/PreferencesStore.ts";
import { Glyph } from "./Glyph.tsx";
import styles from "./SettingsPopover.module.css";

export interface SettingsPopoverProps {
  readonly prefs: Preferences;
  readonly onThemeChange: (theme: ThemeId) => void;
  readonly onToggleCoords: (enabled: boolean) => void;
  readonly onToggleHoverHints: (enabled: boolean) => void;
  readonly onToggleSound: (enabled: boolean) => void;
}

const themes = [
  { id: "vermilion", label: "Vermilion" },
  { id: "jade", label: "Jade" },
  { id: "kintsugi", label: "Kintsugi" },
] as const;

export function SettingsPopover({
  prefs,
  onThemeChange,
  onToggleCoords,
  onToggleHoverHints,
  onToggleSound,
}: SettingsPopoverProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  return (
    <>
      <button
        type="button"
        aria-label="Board and display settings"
        aria-haspopup="dialog"
        onClick={() => { dialog.current?.showModal(); }}
      >
        <svg
          width="21"
          height="21"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.8"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
        >
          <circle cx="12" cy="12" r="3.2" />
          <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.08a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51h.08a1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.08a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
        </svg>
      </button>
      <dialog
        ref={dialog}
        className={styles.panel}
        aria-label="Display and audio settings"
        onClick={(event) => {
          if (event.target === event.currentTarget) event.currentTarget.close();
        }}
      >
        <div className={styles.content}>
          <div className={styles.heading}>
            <h2>Settings</h2>
            <button type="button" aria-label="Close settings" onClick={() => { dialog.current?.close(); }}>
              <Glyph name="close" size={20} />
            </button>
          </div>
          <div className={styles.themeGrid} role="group" aria-label="Theme">
            {themes.map(({ id, label }) => (
              <button
                key={id}
                type="button"
                aria-pressed={prefs.theme === id}
                onClick={() => { onThemeChange(id); }}
              >
                <span data-theme={id} className={styles.swatch} aria-hidden="true" />
                {label}
              </button>
            ))}
          </div>
          <label className={styles.toggleRow}>
            <span className={styles.toggleText}>
              <span className={styles.toggleTitle}>Coordinates</span>
              <span className={styles.toggleDesc}>
                Show labels along the board edges
              </span>
            </span>
            <input
              type="checkbox"
              className={styles.switch}
              checked={prefs.showCoords}
              onChange={(e) => {
                onToggleCoords(e.target.checked);
              }}
            />
          </label>

          <label className={styles.toggleRow}>
            <span className={styles.toggleText}>
              <span className={styles.toggleTitle}>Hover feedback</span>
              <span className={styles.toggleDesc}>
                Preview placements and illegal moves
              </span>
            </span>
            <input
              type="checkbox"
              className={styles.switch}
              checked={prefs.showHoverHints}
              onChange={(e) => {
                onToggleHoverHints(e.target.checked);
              }}
            />
          </label>

          <label className={styles.toggleRow}>
            <span className={styles.toggleText}>
              <span className={styles.toggleTitle}>Stone audio</span>
              <span className={styles.toggleDesc}>
                Play placement and capture sounds
              </span>
            </span>
            <input
              type="checkbox"
              className={styles.switch}
              checked={prefs.soundEnabled}
              onChange={(e) => {
                onToggleSound(e.target.checked);
              }}
            />
          </label>

        </div>
      </dialog>
    </>
  );
}
