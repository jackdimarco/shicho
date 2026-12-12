import { type KeyboardEvent, useState } from "react";
import type { Preferences, ThemeId } from "../session/PreferencesStore.ts";
import { cx } from "../styles/cx.ts";
import styles from "./SettingsPopover.module.css";

export interface SettingsPopoverProps {
  readonly prefs: Preferences;
  readonly onThemeChange: (theme: ThemeId) => void;
  readonly onToggleCoords: (enabled: boolean) => void;
  readonly onToggleHoverHints: (enabled: boolean) => void;
  readonly onToggleSound: (enabled: boolean) => void;
}

const THEME_OPTIONS: readonly {
  readonly id: ThemeId;
  readonly label: string;
  readonly note: string;
  readonly swatchBg: string;
  readonly swatchAccent: string;
}[] = [
  {
    id: "kintsugi",
    label: "Kintsugi",
    note: "Stoneware & gold",
    swatchBg: "#1f2229",
    swatchAccent: "#d6ad60",
  },
  {
    id: "porcelain",
    label: "Porcelain",
    note: "Ceramic & leaf",
    swatchBg: "#ebe4d5",
    swatchAccent: "#b08434",
  },
  {
    id: "goban",
    label: "Goban",
    note: "Kaya wood",
    swatchBg: "#dba95f",
    swatchAccent: "#2a1b0a",
  },
];

export function SettingsPopover({
  prefs,
  onThemeChange,
  onToggleCoords,
  onToggleHoverHints,
  onToggleSound,
}: SettingsPopoverProps) {
  const [open, setOpen] = useState(false);

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>): void => {
    if (event.key === "Escape") {
      setOpen(false);
    }
  };

  return (
    <div className={styles.anchor} onKeyDown={handleKeyDown}>
      <button
        type="button"
        className={cx(styles.iconButton, open && styles.iconButtonActive)}
        aria-label="Board and display settings"
        aria-expanded={open}
        aria-haspopup="dialog"
        onClick={() => {
          setOpen((prev) => !prev);
        }}
      >
        <svg
          width="18"
          height="18"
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

      {open && (
        <>
          <button
            type="button"
            className={styles.backdrop}
            aria-label="Close settings"
            tabIndex={-1}
            onClick={() => {
              setOpen(false);
            }}
          />
          <div
            className={styles.panel}
            role="dialog"
            aria-label="Display and audio settings"
          >
            <div className={styles.sectionLabel}>Board Theme</div>
            <div className={styles.themeGrid}>
              {THEME_OPTIONS.map((opt) => {
                const active = prefs.theme === opt.id;
                return (
                  <button
                    key={opt.id}
                    type="button"
                    className={cx(
                      styles.themeCard,
                      active && styles.themeCardActive,
                    )}
                    onClick={() => {
                      onThemeChange(opt.id);
                    }}
                  >
                    <span
                      className={styles.swatch}
                      style={{ backgroundColor: opt.swatchBg }}
                      aria-hidden="true"
                    >
                      <span
                        className={styles.swatchLine}
                        style={{ backgroundColor: opt.swatchAccent }}
                      />
                    </span>
                    <span className={styles.themeName}>{opt.label}</span>
                    <span className={styles.themeNote}>{opt.note}</span>
                  </button>
                );
              })}
            </div>

            <div className={styles.divider} />

            <div className={styles.toggleList}>
              <label className={styles.toggleRow}>
                <span className={styles.toggleText}>
                  <span className={styles.toggleTitle}>Coordinates</span>
                  <span className={styles.toggleDesc}>
                    Show A–N and 1–13 edge labels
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
                    Ghost stone &amp; Ko / Suicide markers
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
                    Placement clack &amp; capture chimes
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
          </div>
        </>
      )}
    </div>
  );
}
