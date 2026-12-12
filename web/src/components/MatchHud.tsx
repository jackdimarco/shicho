import { useState } from "react";
import type { EndReason, GameSnapshot } from "../protocol/snapshot.ts";
import type { Color, Difficulty } from "../protocol/types.ts";
import type {
  RemoteRoomInfo,
  SessionMode,
  SessionPhase,
} from "../session/GameSessionStore.ts";
import type { ClockState } from "../session/transport.ts";
import { cx } from "../styles/cx.ts";
import styles from "./MatchHud.module.css";

export interface MatchHudProps {
  readonly mode: SessionMode;
  readonly phase: SessionPhase;
  readonly snapshot: GameSnapshot;
  readonly playerColor: Color;
  readonly difficulty: Difficulty;
  readonly clocks: ClockState | null;
  readonly botThinking: boolean;
  readonly room: RemoteRoomInfo | null;
  readonly error: string | null;
  readonly onPass: () => void;
  readonly onResign: () => void;
  readonly onRematch: () => void;
  readonly onReturnToSetup: () => void;
  readonly onClearError: () => void;
}

function capitalize(s: string): string {
  return s.length > 0 ? s.charAt(0).toUpperCase() + s.slice(1) : s;
}

function formatClock(ms: number): string {
  const clamped = Math.max(0, ms);
  if (clamped < 10_000) {
    const secs = Math.floor(clamped / 1_000);
    const tenths = Math.floor((clamped % 1_000) / 100);
    return `0:${String(secs).padStart(2, "0")}.${String(tenths)}`;
  }
  const totalSec = Math.ceil(clamped / 1_000);
  const mins = Math.floor(totalSec / 60);
  const secs = totalSec % 60;
  return `${String(mins).padStart(2, "0")}:${String(secs).padStart(2, "0")}`;
}

function formatEndSummary(
  snapshot: GameSnapshot,
  reason: EndReason | undefined,
): string {
  const winnerLabel = snapshot.winner ? capitalize(snapshot.winner) : "Draw";
  switch (reason) {
    case "capture_target":
      return `${winnerLabel} reached ${String(snapshot.captureTarget)} ${snapshot.captureTarget === 1 ? "capture" : "captures"}.`;
    case "double_pass":
      return `Double pass — ${winnerLabel} leads ${String(snapshot.captures.black)} to ${String(snapshot.captures.white)}.`;
    case "draw":
      return `Double pass — Tied at ${String(snapshot.captures.black)} captures.`;
    case "resign": {
      const loser = snapshot.winner === "black" ? "White" : "Black";
      return `${loser} resigned.`;
    }
    case "timeout": {
      const flagged = snapshot.winner === "black" ? "White" : "Black";
      return `${flagged} ran out of time.`;
    }
    case "abandon":
      return "Opponent disconnected.";
    default:
      return "Match finished.";
  }
}

export function MatchHud({
  mode,
  phase,
  snapshot,
  playerColor,
  difficulty,
  clocks,
  botThinking,
  room,
  error,
  onPass,
  onResign,
  onRematch,
  onReturnToSetup,
  onClearError,
}: MatchHudProps) {
  const [confirmingResign, setConfirmingResign] = useState(false);

  const oppColor: Color = playerColor === "black" ? "white" : "black";
  const isFinished = snapshot.status === "finished";
  const isPaused = phase === "grace_pause";
  const isHumanTurn =
    !isFinished && !isPaused && !botThinking && snapshot.turn === playerColor;
  const opponentPassed =
    !isFinished &&
    !isPaused &&
    snapshot.consecutivePasses === 1 &&
    snapshot.turn === playerColor;

  const players: readonly {
    readonly color: Color;
    readonly name: string;
    readonly isOpponent: boolean;
  }[] = [
    {
      color: oppColor,
      name:
        mode === "remote" ? "Opponent" : `${capitalize(difficulty)} Bot`,
      isOpponent: true,
    },
    { color: playerColor, name: "You", isOpponent: false },
  ];

  const rematchLabel =
    mode === "remote" && room
      ? room.yourRematchReady
        ? "Waiting for Opponent…"
        : room.opponentRematchReady
          ? "Accept Rematch"
          : "Rematch"
      : "Rematch";
  const rematchDisabled = mode === "remote" && Boolean(room?.yourRematchReady);

  const outcomeTitle = !isFinished
    ? ""
    : !snapshot.winner
      ? "Draw"
      : snapshot.winner === playerColor
        ? "Victory"
        : "Defeat";

  const formatSpec = [
    `${String(snapshot.boardSize)}×${String(snapshot.boardSize)}`,
    `First to ${String(snapshot.captureTarget)}`,
    snapshot.config.timeControl.kind === "fischer"
      ? `${String(Math.round(snapshot.config.timeControl.baseMs / 60_000))}+${String(Math.round(snapshot.config.timeControl.incrementMs / 1_000))}`
      : "Unlimited",
  ].join(" · ");

  return (
    <aside className={styles.panel} aria-label="Match status and controls">
      <div className={styles.metaRow}>
        <span className={styles.metaSpec}>{formatSpec}</span>
        <span className={cx(styles.moveCount, "tabular-nums")}>
          Move {snapshot.moveCount}
        </span>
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

      {isFinished && (
        <div
          className={cx(
            styles.resultCard,
            snapshot.winner === playerColor && styles.resultWin,
          )}
          role="status"
        >
          <div className={styles.resultTitle}>{outcomeTitle}</div>
          <p className={styles.resultDesc}>
            {formatEndSummary(snapshot, snapshot.endReason)}
          </p>
          <div className={styles.resultActions}>
            <button
              type="button"
              className={styles.primaryBtn}
              disabled={rematchDisabled}
              onClick={onRematch}
            >
              {rematchLabel}
            </button>
            <button
              type="button"
              className={styles.secondaryBtn}
              onClick={onReturnToSetup}
            >
              {mode === "remote" ? "Leave Room" : "Change Format"}
            </button>
          </div>
        </div>
      )}

      <div className={styles.playerStack}>
        {players.map((p) => {
          const captures =
            p.color === "black"
              ? snapshot.captures.black
              : snapshot.captures.white;
          const pct = Math.min(100, (captures / snapshot.captureTarget) * 100);
          const isActive = !isFinished && snapshot.turn === p.color;
          const clockMs = clocks
            ? p.color === "black"
              ? clocks.blackMs
              : clocks.whiteMs
            : null;
          const lowTime = clockMs !== null && clockMs <= 15_000;

          return (
            <div
              key={p.color}
              className={cx(
                styles.playerCard,
                isActive && styles.playerCardActive,
              )}
            >
              <div className={styles.playerTop}>
                <div className={styles.playerIdentity}>
                  <span
                    className={cx(
                      styles.stoneDot,
                      p.color === "black"
                        ? styles.stoneDotBlack
                        : styles.stoneDotWhite,
                    )}
                    aria-hidden="true"
                  />
                  <div className={styles.nameBlock}>
                    <span className={styles.playerName}>{p.name}</span>
                    <span className={styles.playerSub}>
                      {p.isOpponent && mode === "local" && botThinking
                        ? "Thinking…"
                        : p.isOpponent &&
                            mode === "remote" &&
                            room &&
                            !room.opponentConnected
                          ? "Disconnected"
                          : isActive && !isPaused
                            ? "To play"
                            : capitalize(p.color)}
                    </span>
                  </div>
                </div>

                {clockMs !== null && (
                  <span
                    className={cx(
                      styles.clock,
                      "tabular-nums",
                      isActive && styles.clockActive,
                      lowTime && styles.clockLow,
                    )}
                  >
                    {formatClock(clockMs)}
                  </span>
                )}
              </div>

              <div className={styles.captureRow}>
                <div className={styles.progressTrack} aria-hidden="true">
                  <div
                    className={styles.progressFill}
                    style={{ width: `${String(pct)}%` }}
                  />
                </div>
                <span className={cx(styles.captureCount, "tabular-nums")}>
                  {captures} / {snapshot.captureTarget}
                </span>
              </div>
            </div>
          );
        })}
      </div>

      {opponentPassed && (
        <div className={styles.passNotice} role="status">
          Opponent passed. Pass again to end and score by captures.
        </div>
      )}

      {!isFinished && (
        <div className={styles.controls}>
          {!confirmingResign ? (
            <div className={styles.actionRow}>
              <button
                type="button"
                className={styles.secondaryBtn}
                disabled={!isHumanTurn}
                onClick={onPass}
              >
                Pass
              </button>
              <button
                type="button"
                className={styles.dangerOutlineBtn}
                onClick={() => {
                  setConfirmingResign(true);
                }}
              >
                Resign
              </button>
            </div>
          ) : (
            <div className={styles.confirmRow}>
              <span className={styles.confirmLabel}>Resign this match?</span>
              <div className={styles.confirmButtons}>
                <button
                  type="button"
                  className={styles.dangerBtn}
                  onClick={() => {
                    setConfirmingResign(false);
                    onResign();
                  }}
                >
                  Confirm
                </button>
                <button
                  type="button"
                  className={styles.secondaryBtn}
                  onClick={() => {
                    setConfirmingResign(false);
                  }}
                >
                  Cancel
                </button>
              </div>
            </div>
          )}

          <button
            type="button"
            className={styles.quietBtn}
            onClick={() => {
              setConfirmingResign(false);
              onReturnToSetup();
            }}
          >
            {mode === "remote" ? "Leave Room" : "Back to Setup"}
          </button>
        </div>
      )}
    </aside>
  );
}
