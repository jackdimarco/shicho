import type { GameConfig } from "../protocol/types.ts";
import { Glyph } from "./Glyph.tsx";
import styles from "./MatchFormat.module.css";

export function timeLabel({ timeControl }: GameConfig): string {
  if (timeControl.kind === "unlimited") return "Untimed";
  return `${String(timeControl.baseMs / 60_000)}+${String(timeControl.incrementMs / 1_000)}`;
}

export function MatchFormat({ config }: { config: GameConfig }) {
  return (
    <span className={styles.summary}>
      <span><Glyph name="grid" size={16} />{config.boardSize}×{config.boardSize}</span>
      <span><Glyph name="stones" size={17} />First to {config.captureTarget}</span>
      <span><Glyph name="clock" size={16} />{timeLabel(config)}</span>
    </span>
  );
}
