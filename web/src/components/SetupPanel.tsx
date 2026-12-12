import {
  type BoardSize,
  DEFAULT_PRESETS,
  type Difficulty,
  type GameConfig,
  type HostColorPreference,
  maxCaptureTarget,
  type Opening,
  VALID_BOARD_SIZES,
} from "../protocol/types.ts";
import type { CustomConfigPatch } from "../session/GameSessionStore.ts";
import { cx } from "../styles/cx.ts";
import styles from "./SetupPanel.module.css";

export interface SetupPanelProps {
  readonly selectedPresetId: string;
  readonly draftConfig: GameConfig;
  readonly difficulty: Difficulty;
  readonly starting: boolean;
  readonly error: string | null;
  readonly onSelectPreset: (presetId: string) => void;
  readonly onSelectCustom: () => void;
  readonly onUpdateCustom: (patch: CustomConfigPatch) => void;
  readonly onSetDifficulty: (difficulty: Difficulty) => void;
  readonly onStartMatch: () => void;
  readonly onCreateRoom: () => void;
  readonly onClearError: () => void;
}

const DIFFICULTIES: readonly {
  readonly id: Difficulty;
  readonly label: string;
  readonly note: string;
}[] = [
  {
    id: "novice",
    label: "Novice",
    note: "Relaxed warm-up. Spots direct captures, forgiving on deeper traps.",
  },
  {
    id: "club",
    label: "Club",
    note: "Solid tactical fighter. Reads local atari exchanges and cuts.",
  },
  {
    id: "strong",
    label: "Strong",
    note: "Sharp search with ladder reading. Punishes overextensions quickly.",
  },
  {
    id: "master",
    label: "Master",
    note: "Deep MCTS + RAVE reading up to 600ms/move. Relentless in tactics.",
  },
];

const BASE_MINUTES = [1, 2, 3, 5, 10, 15] as const;
const INCREMENT_SECONDS = [0, 2, 3, 5, 10] as const;

function formatPresetMeta(config: GameConfig): string {
  const parts = [
    `${String(config.boardSize)}×${String(config.boardSize)}`,
    `First to ${String(config.captureTarget)}`,
  ];
  if (config.opening === "crosscut") {
    parts.push("Cross-Cut");
  }
  if (config.timeControl.kind === "fischer") {
    const mins = Math.round(config.timeControl.baseMs / 60_000);
    const inc = Math.round(config.timeControl.incrementMs / 1_000);
    parts.push(`${String(mins)}+${String(inc)}`);
  }
  return parts.join(" · ");
}

export function SetupPanel({
  selectedPresetId,
  draftConfig,
  difficulty,
  starting,
  error,
  onSelectPreset,
  onSelectCustom,
  onUpdateCustom,
  onSetDifficulty,
  onStartMatch,
  onCreateRoom,
  onClearError,
}: SetupPanelProps) {
  const isCustom = selectedPresetId === "custom";
  const maxTarget = maxCaptureTarget(draftConfig.boardSize);
  const activeDiff =
    DIFFICULTIES.find((d) => d.id === difficulty) ?? DIFFICULTIES[1];

  const baseMinutes =
    draftConfig.timeControl.kind === "fischer"
      ? Math.round(draftConfig.timeControl.baseMs / 60_000)
      : 3;
  const incSeconds =
    draftConfig.timeControl.kind === "fischer"
      ? Math.round(draftConfig.timeControl.incrementMs / 1_000)
      : 2;

  return (
    <aside className={styles.panel} aria-label="Match setup">
      <div className={styles.headerBlock}>
        <h1 className={styles.title}>New Match</h1>
        <p className={styles.subtitle}>
          Capture opponent stones before they capture yours.
        </p>
      </div>

      {error && (
        <div className={styles.errorBanner} role="alert">
          <span>{error}</span>
          <button
            type="button"
            className={styles.errorDismiss}
            aria-label="Dismiss error"
            onClick={onClearError}
          >
            ×
          </button>
        </div>
      )}

      <section className={styles.section}>
        <div className={styles.sectionLabel}>Format</div>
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
                  onSelectPreset(preset.id);
                }}
              >
                <span className={styles.presetName}>{preset.name}</span>
                <span className={styles.presetMeta}>
                  {formatPresetMeta(preset.config)}
                </span>
              </button>
            );
          })}
          <button
            type="button"
            className={cx(
              styles.presetCard,
              styles.customCard,
              isCustom && styles.presetCardActive,
            )}
            onClick={onSelectCustom}
          >
            <span className={styles.presetName}>Custom Rules</span>
            <span className={styles.presetMeta}>
              Configure board size, captures, opening, clock &amp; color
            </span>
          </button>
        </div>
      </section>

      {isCustom && (
        <section className={styles.customBox} aria-label="Custom rules">
          <div className={styles.controlRow}>
            <span className={styles.controlLabel}>Board Size</span>
            <div className={styles.segmented}>
              {VALID_BOARD_SIZES.map((sz: BoardSize) => (
                <button
                  key={sz}
                  type="button"
                  className={cx(
                    styles.segBtn,
                    draftConfig.boardSize === sz && styles.segBtnActive,
                  )}
                  onClick={() => {
                    onUpdateCustom({ boardSize: sz });
                  }}
                >
                  {sz}×{sz}
                </button>
              ))}
            </div>
          </div>

          <div className={styles.controlRow}>
            <div className={styles.sliderHeader}>
              <label htmlFor="capture-target" className={styles.controlLabel}>
                Captures to Win
              </label>
              <span className={cx(styles.targetBadge, "tabular-nums")}>
                {draftConfig.captureTarget}
              </span>
            </div>
            <input
              id="capture-target"
              type="range"
              min={1}
              max={maxTarget}
              value={draftConfig.captureTarget}
              className={styles.slider}
              onChange={(e) => {
                onUpdateCustom({ captureTarget: Number(e.target.value) });
              }}
            />
          </div>

          <div className={styles.controlRow}>
            <span className={styles.controlLabel}>Opening</span>
            <div className={styles.segmented}>
              {(["empty", "crosscut"] as const).map((op: Opening) => (
                <button
                  key={op}
                  type="button"
                  className={cx(
                    styles.segBtn,
                    draftConfig.opening === op && styles.segBtnActive,
                  )}
                  onClick={() => {
                    onUpdateCustom({ opening: op });
                  }}
                >
                  {op === "empty" ? "Empty Board" : "Cross-Cut"}
                </button>
              ))}
            </div>
          </div>

          <div className={styles.controlRow}>
            <span className={styles.controlLabel}>Clock</span>
            <div className={styles.segmented}>
              <button
                type="button"
                className={cx(
                  styles.segBtn,
                  draftConfig.timeControl.kind === "unlimited" &&
                    styles.segBtnActive,
                )}
                onClick={() => {
                  onUpdateCustom({ timeControl: { kind: "unlimited" } });
                }}
              >
                Unlimited
              </button>
              <button
                type="button"
                className={cx(
                  styles.segBtn,
                  draftConfig.timeControl.kind === "fischer" &&
                    styles.segBtnActive,
                )}
                onClick={() => {
                  onUpdateCustom({
                    timeControl: {
                      kind: "fischer",
                      baseMs: baseMinutes * 60_000,
                      incrementMs: incSeconds * 1_000,
                    },
                  });
                }}
              >
                Fischer
              </button>
            </div>

            {draftConfig.timeControl.kind === "fischer" && (
              <div className={styles.clockRow}>
                <label className={styles.clockField}>
                  <span className={styles.clockLabel}>Base</span>
                  <select
                    className={styles.select}
                    value={baseMinutes}
                    onChange={(e) => {
                      onUpdateCustom({
                        timeControl: {
                          kind: "fischer",
                          baseMs: Number(e.target.value) * 60_000,
                          incrementMs: incSeconds * 1_000,
                        },
                      });
                    }}
                  >
                    {BASE_MINUTES.map((m) => (
                      <option key={m} value={m}>
                        {m} min
                      </option>
                    ))}
                  </select>
                </label>

                <label className={styles.clockField}>
                  <span className={styles.clockLabel}>Increment</span>
                  <select
                    className={styles.select}
                    value={incSeconds}
                    onChange={(e) => {
                      onUpdateCustom({
                        timeControl: {
                          kind: "fischer",
                          baseMs: baseMinutes * 60_000,
                          incrementMs: Number(e.target.value) * 1_000,
                        },
                      });
                    }}
                  >
                    {INCREMENT_SECONDS.map((s) => (
                      <option key={s} value={s}>
                        +{s}s
                      </option>
                    ))}
                  </select>
                </label>
              </div>
            )}
          </div>

          <div className={styles.controlRow}>
            <span className={styles.controlLabel}>Play As</span>
            <div className={styles.segmented}>
              {(["black", "random", "white"] as const).map(
                (pref: HostColorPreference) => (
                  <button
                    key={pref}
                    type="button"
                    className={cx(
                      styles.segBtn,
                      draftConfig.hostColor === pref && styles.segBtnActive,
                    )}
                    onClick={() => {
                      onUpdateCustom({ hostColor: pref });
                    }}
                  >
                    {pref === "black"
                      ? "Black"
                      : pref === "white"
                        ? "White"
                        : "Random"}
                  </button>
                ),
              )}
            </div>
          </div>
        </section>
      )}

      <section className={styles.section}>
        <div className={styles.sectionLabel}>Bot Strength</div>
        <div className={styles.segmented}>
          {DIFFICULTIES.map((tier) => (
            <button
              key={tier.id}
              type="button"
              className={cx(
                styles.segBtn,
                difficulty === tier.id && styles.segBtnActive,
              )}
              onClick={() => {
                onSetDifficulty(tier.id);
              }}
            >
              {tier.label}
            </button>
          ))}
        </div>
        {activeDiff && <p className={styles.diffNote}>{activeDiff.note}</p>}
      </section>

      <div className={styles.ctaStack}>
        <button
          type="button"
          className={styles.startBtn}
          disabled={starting}
          onClick={onStartMatch}
        >
          {starting ? "Starting…" : "Play vs. Bot"}
        </button>
        <button
          type="button"
          className={styles.friendBtn}
          disabled={starting}
          onClick={onCreateRoom}
        >
          Play a Friend (Share Link)
        </button>
      </div>
    </aside>
  );
}
