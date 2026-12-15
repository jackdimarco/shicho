import { useRef, useState } from "react";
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
import { FormatMotif } from "./FormatMotif.tsx";
import { Glyph } from "./Glyph.tsx";
import { MatchFormat } from "./MatchFormat.tsx";
import styles from "./SetupPanel.module.css";

export interface SetupPanelProps {
  readonly expanded: boolean;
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

export const DIFFICULTIES: readonly {
  readonly id: Difficulty;
  readonly label: string;
  readonly note: string;
}[] = [
  {
    id: "novice",
    label: "Novice",
    note: "A relaxed starting point for learning the rules.",
  },
  {
    id: "club",
    label: "Club",
    note: "Steady, competitive play for casual matches.",
  },
  {
    id: "strong",
    label: "Strong",
    note: "Sharp and unforgiving against loose moves.",
  },
  {
    id: "master",
    label: "Master",
    note: "Relentless tactical pressure from move one.",
  },
];

const BASE_MINUTES = [1, 2, 3, 5, 10, 15] as const;
const INCREMENT_SECONDS = [0, 2, 3, 5, 10] as const;

function shortName(name: string) {
  return name.replace(/ \d+x\d+$/, "").replace(" Duel", "").replace("Classic ", "");
}

function FormatPicker({
  selectedPresetId, draftConfig, onSelectCustom, onUpdateCustom, onSelectPreset, close,
}: Pick<SetupPanelProps, "selectedPresetId" | "draftConfig" | "onSelectCustom" | "onUpdateCustom" | "onSelectPreset"> & {
  close?: () => void;
}) {
  const [browsing, setBrowsing] = useState(false);
  const editing = selectedPresetId === "custom" && !browsing;
  return (
    <section className={styles.formats}>
      <div className={styles.heading}>
        <h1>{editing ? "Custom rules" : "Match format"}</h1>
        <button
          type="button"
          onClick={() => {
            setBrowsing(editing);
            if (!editing) onSelectCustom();
          }}
        >
          <Glyph name={editing ? "grid" : "rules"} size={17} />
          {editing ? "Presets" : "Custom rules"}
        </button>
      </div>
      {editing ? (
        <CustomRules draftConfig={draftConfig} onUpdateCustom={onUpdateCustom} />
      ) : (
        <div className={styles.presets}>
          {DEFAULT_PRESETS.map(({ id, name, config }) => (
            <button
              key={id}
              className={styles.preset}
              type="button"
              title={name}
              aria-pressed={selectedPresetId === id}
              onClick={() => {
                setBrowsing(false);
                onSelectPreset(id);
                close?.();
              }}
            >
              <FormatMotif id={id} />
              <strong>{shortName(name)}</strong>
              <span className={styles.spec}>
                <span>{config.boardSize}×{config.boardSize}</span>
                {config.opening === "crosscut" && <span>Cross-Cut</span>}
              </span>
              <span>First to {config.captureTarget}</span>
              {selectedPresetId === id && <i><Glyph name="check" size={13} /></i>}
            </button>
          ))}
        </div>
      )}
    </section>
  );
}

export function SetupPanel(props: SetupPanelProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const { difficulty, draftConfig, expanded, error, starting, selectedPresetId } = props;
  const preset = DEFAULT_PRESETS.find((item) => item.id === selectedPresetId);
  const format = preset ? shortName(preset.name) : "Custom rules";
  const close = () => { dialog.current?.close(); };

  return (
    <aside className={styles.panel} aria-label="Match setup">
      {error && (
        <div className={styles.error} role="alert">
          {error}
          <button type="button" aria-label="Dismiss error" onClick={props.onClearError}>
            <Glyph name="close" />
          </button>
        </div>
      )}
      {expanded ? (
        <FormatPicker {...props} />
      ) : (
        <>
          <button
            type="button"
            className={styles.picker}
            aria-haspopup="dialog"
            aria-label={`Match format, ${format}`}
            aria-describedby="selected-rules"
            onClick={() => { dialog.current?.showModal(); }}
          >
            <span className={styles.pickerIcon}>
              {preset ? <FormatMotif id={preset.id} /> : <Glyph name="rules" />}
            </span>
            <strong>{format}</strong>
            <span id="selected-rules" className={styles.pickerRules}>
              <MatchFormat config={draftConfig} />
            </span>
            <Glyph name="down" size={22} />
          </button>
          <dialog
            ref={dialog}
            className={styles.sheet}
            aria-label="Match format"
            onClick={(e) => { if (e.target === e.currentTarget) close(); }}
          >
            <div>
              <FormatPicker {...props} close={close} />
              <button type="button" className={styles.start} onClick={close}>Done</button>
            </div>
          </dialog>
        </>
      )}

      <section className={styles.strength}>
        <h2>Bot strength</h2>
        <div className={styles.segmented}>
          {DIFFICULTIES.map(({ id, label, note }) => (
            <button
              key={id}
              type="button"
              title={note}
              aria-pressed={difficulty === id}
              onClick={() => { props.onSetDifficulty(id); }}
            >
              {label}
            </button>
          ))}
        </div>
        <p>{DIFFICULTIES.find((tier) => tier.id === difficulty)?.note}</p>
      </section>
      <div className={styles.actions}>
        <button type="button" className={styles.start} disabled={starting} onClick={props.onStartMatch}>
          {starting ? "Starting…" : "Play vs. Bot"} <Glyph name="next" size={21} />
        </button>
        <button type="button" className={styles.friend} disabled={starting} onClick={props.onCreateRoom}>
          <Glyph name="friends" size={20} /> Play a friend
        </button>
      </div>
    </aside>
  );
}

function CustomRules({
  draftConfig,
  onUpdateCustom,
}: Pick<SetupPanelProps, "draftConfig" | "onUpdateCustom">) {
  const maxTarget = maxCaptureTarget(draftConfig.boardSize);
  const baseMinutes =
    draftConfig.timeControl.kind === "fischer"
      ? Math.round(draftConfig.timeControl.baseMs / 60_000)
      : 3;
  const incSeconds =
    draftConfig.timeControl.kind === "fischer"
      ? Math.round(draftConfig.timeControl.incrementMs / 1_000)
      : 2;

  return (
    <section className={styles.customBox} aria-label="Custom rules">
      <div className={styles.controlRow}>
        <span className={styles.controlLabel}>Board size</span>
        <div className={styles.segmented}>
          {VALID_BOARD_SIZES.map((sz: BoardSize) => (
            <button
              key={sz}
              type="button"
              aria-pressed={draftConfig.boardSize === sz}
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
            Captures to win
          </label>
          <span className={styles.targetBadge}>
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
              aria-pressed={draftConfig.opening === op}
              onClick={() => {
                onUpdateCustom({ opening: op });
              }}
            >
              {op === "empty" ? "Empty board" : "Cross-Cut"}
            </button>
          ))}
        </div>
      </div>

      <div className={styles.controlRow}>
        <span className={styles.controlLabel}>Clock</span>
        <div className={styles.segmented}>
          <button
            type="button"
            aria-pressed={draftConfig.timeControl.kind === "unlimited"}
            onClick={() => {
              onUpdateCustom({ timeControl: { kind: "unlimited" } });
            }}
          >
            Unlimited
          </button>
          <button
            type="button"
            aria-pressed={draftConfig.timeControl.kind === "fischer"}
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
        <span className={styles.controlLabel}>Play as</span>
        <div className={styles.segmented}>
          {(["black", "random", "white"] as const).map(
            (pref: HostColorPreference) => (
              <button
                key={pref}
                type="button"
                aria-pressed={draftConfig.hostColor === pref}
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
  );
}
