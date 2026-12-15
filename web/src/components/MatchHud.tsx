import { useRef, useState } from "react";
import type { EndReason, GameSnapshot } from "../protocol/snapshot.ts";
import type { Color, Difficulty } from "../protocol/types.ts";
import type {
  RemoteRoomInfo,
  SessionMode,
  SessionPhase,
} from "../session/GameSessionStore.ts";
import type { ClockState } from "../session/transport.ts";
import { cx } from "../styles/cx.ts";
import { Glyph } from "./Glyph.tsx";
import { MatchFormat } from "./MatchFormat.tsx";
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
  const dialog = useRef<HTMLDialogElement>(null);
  const [confirm, setConfirm] = useState<"resign" | "leave" | null>(null);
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
  }[] = [
    { color: playerColor, name: "You" },
    {
      color: oppColor,
      name:
        mode === "remote" ? "Opponent" : `${capitalize(difficulty)} Bot`,
    },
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

  const outcomeTitle = !snapshot.winner
    ? "Draw"
    : snapshot.winner === playerColor
      ? "Victory"
      : "Defeat";

  const turn = isPaused
    ? "Match paused"
    : isHumanTurn
      ? "Your turn"
      : mode === "local"
        ? "Bot thinking…"
        : "Opponent’s turn";

  return (
    <aside className={styles.panel} aria-label="Match status and controls">
      <div className={styles.meta}>
        <h1 aria-live="polite">{isFinished ? outcomeTitle : turn}</h1>
        <span className="tabular-nums">Move {snapshot.moveCount}</span>
        <MatchFormat config={snapshot.config} />
      </div>

      {error && (
        <div className={styles.error} role="alert">
          <span>{error}</span>
          <button
            type="button"
            aria-label="Dismiss error"
            onClick={onClearError}
          >
            ×
          </button>
        </div>
      )}

      <div className={styles.playerStack}>
        {players.map((p) => {
          const captures = snapshot.captures[p.color];
          const target = snapshot.captureTarget;
          const pct = Math.min(100, (captures / target) * 100);
          const active = !isFinished && !isPaused && snapshot.turn === p.color;
          const clockMs = clocks
            ? p.color === "black" ? clocks.blackMs : clocks.whiteMs
            : null;
          const thinking =
            mode === "local" && botThinking && !isFinished && p.color === oppColor;
          return (
            <div key={p.color} className={cx(styles.player, active && styles.active)}>
              <div className={styles.identity}>
                <span className={styles.stone} role="img" aria-label={capitalize(p.color)} data-color={p.color} />
                <strong>{p.name}</strong>
                {thinking && <span className={styles.thinkingDot} aria-hidden="true" />}
              </div>
              {clockMs !== null && (
                <span className={cx(styles.clock, "tabular-nums", clockMs <= 15_000 && styles.low)}>
                  {formatClock(clockMs)}
                </span>
              )}
              <div className={cx(styles.count, "tabular-nums")}>
                <strong>{captures}</strong> / {target} {target === 1 ? "capture" : "captures"}
              </div>
              <div
                aria-hidden="true"
                className={styles.track}
                style={{ maskSize: target <= 12 ? `${String(100 / target)}% 100%` : "100% 100%" }}
              >
                <div style={{ width: `${String(pct)}%` }} />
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

      {isFinished ? (
        <div className={styles.result}>
          <p>{formatEndSummary(snapshot, snapshot.endReason)}</p>
          <div className={styles.buttons}>
            <button type="button" className={styles.primary} disabled={rematchDisabled} onClick={onRematch}>
              {rematchLabel}
            </button>
            <button type="button" onClick={onReturnToSetup}>
              {mode === "remote" ? "Leave room" : "Change format"}
            </button>
          </div>
        </div>
      ) : (
        <div className={styles.actions}>
          <button type="button" disabled={!isHumanTurn} onClick={onPass}>Pass</button>
          <button
            type="button"
            aria-label="Match options"
            aria-haspopup="dialog"
            onClick={() => {
              setConfirm(null);
              dialog.current?.showModal();
            }}
          >
            <Glyph name="more" size={22} />
          </button>
          <dialog
            ref={dialog}
            aria-label="Match options"
            onClick={(e) => { if (e.target === e.currentTarget) e.currentTarget.close(); }}
          >
            <div className={styles.options}>
              {confirm === null ? (
                <>
                  <h2>Match options</h2>
                  <button type="button" onClick={() => { setConfirm("leave"); }}>
                    {mode === "remote" ? "Leave room" : "Back to setup"}
                  </button>
                  <button type="button" className={styles.danger} onClick={() => { setConfirm("resign"); }}>
                    Resign
                  </button>
                </>
              ) : (
                <>
                  <h2>{confirm === "resign" ? "Resign this match?" : "Leave this match?"}</h2>
                  <button
                    type="button"
                    className={styles.danger}
                    onClick={() => {
                      dialog.current?.close();
                      if (confirm === "resign") onResign();
                      else onReturnToSetup();
                    }}
                  >
                    {confirm === "resign" ? "Confirm resignation" : "Leave match"}
                  </button>
                </>
              )}
              <button type="button" onClick={() => { dialog.current?.close(); }}>Cancel</button>
            </div>
          </dialog>
        </div>
      )}
    </aside>
  );
}
