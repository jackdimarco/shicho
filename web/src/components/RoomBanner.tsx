import { useState } from "react";
import type { RemoteRoomInfo, SessionPhase } from "../session/GameSessionStore.ts";
import { cx } from "../styles/cx.ts";
import styles from "./RoomBanner.module.css";

export interface RoomBannerProps {
  readonly phase: SessionPhase;
  readonly room: RemoteRoomInfo;
  readonly onCancel: () => void;
}

export function RoomBanner({ phase, room, onCancel }: RoomBannerProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = (): void => {
    void navigator.clipboard.writeText(room.shareUrl).then(() => {
      setCopied(true);
      setTimeout(() => {
        setCopied(false);
      }, 2000);
    });
  };

  if (phase === "waiting") {
    return (
      <aside className={styles.waitingCard} aria-label="Room invite">
        <div className={styles.eyebrow}>2-Player Room</div>
        <h2 className={styles.heading}>Waiting for Opponent</h2>
        <p className={styles.body}>
          Share this link with a friend. The match begins the moment they join.
        </p>

        <div className={styles.codeBox}>
          <span className={styles.codeLabel}>Room Code</span>
          <span className={cx(styles.codeValue, "tabular-nums")}>
            {room.code}
          </span>
        </div>

        <div className={styles.urlRow}>
          <input
            type="text"
            readOnly
            value={room.shareUrl}
            aria-label="Shareable room URL"
            className={styles.urlInput}
            onFocus={(e) => {
              e.currentTarget.select();
            }}
          />
          <button
            type="button"
            className={styles.copyBtn}
            onClick={handleCopy}
          >
            {copied ? "Copied" : "Copy Link"}
          </button>
        </div>

        <button
          type="button"
          className={styles.cancelBtn}
          onClick={onCancel}
        >
          Cancel Room
        </button>
      </aside>
    );
  }

  if (room.reconnecting) {
    return (
      <div className={styles.alertBanner} role="status">
        Connection lost — reconnecting to room {room.code}…
      </div>
    );
  }

  if (phase === "grace_pause") {
    const secs = Math.max(0, Math.ceil(room.graceRemainingMs / 1000));
    return (
      <div className={styles.alertBanner} role="status">
        Opponent disconnected — clocks paused ({secs}s grace window)
      </div>
    );
  }

  return null;
}
