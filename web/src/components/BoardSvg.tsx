import { type KeyboardEvent, useId, useState } from "react";
import {
  CELL_BLACK,
  CELL_EMPTY,
  CELL_WHITE,
  type GameSnapshot,
  type IllegalReason,
} from "../protocol/snapshot.ts";
import type { Color } from "../protocol/types.ts";
import { cx } from "../styles/cx.ts";
import {
  formatCoordLabel,
  GO_COLUMNS,
  hoshiPoints,
  stepGridPoint,
} from "./boardGeometry.ts";
import styles from "./BoardSvg.module.css";

export interface BoardSvgProps {
  readonly snapshot: GameSnapshot;
  readonly interactive: boolean;
  readonly hoverColor: Color;
  readonly showCoords: boolean;
  readonly showHoverHints: boolean;
  readonly onPlay: (point: number) => void;
}

const CELL = 44;
const STONE_R = CELL * 0.458;

function illegalLabel(reason: IllegalReason): string {
  return reason === "ko" ? "Ko" : "Suicide";
}

export function BoardSvg({
  snapshot,
  interactive,
  hoverColor,
  showCoords,
  showHoverHints,
  onPlay,
}: BoardSvgProps) {
  const uid = useId().replace(/:/g, "");
  const [hoveredPoint, setHoveredPoint] = useState<number | null>(null);
  const [focusedPoint, setFocusedPoint] = useState<number | null>(null);

  const size = snapshot.boardSize;
  const pad = showCoords ? 40 : 30;
  const span = (size - 1) * CELL;
  const total = span + pad * 2;
  const hoshi = hoshiPoints(size);

  const activePoint = interactive ? (hoveredPoint ?? focusedPoint) : null;
  const validActivePoint =
    activePoint !== null && activePoint >= 0 && activePoint < size * size
      ? activePoint
      : null;

  const activeCell =
    validActivePoint !== null ? snapshot.cells[validActivePoint] : undefined;
  const activeIllegal =
    validActivePoint !== null
      ? snapshot.illegalEmpty[validActivePoint]
      : undefined;

  const handleKeyDown = (event: KeyboardEvent<SVGSVGElement>): void => {
    if (!interactive) {
      return;
    }
    if (event.key === "Escape") {
      setFocusedPoint(null);
      return;
    }
    if (event.key === "Enter" || event.key === " ") {
      if (
        validActivePoint !== null &&
        activeCell === CELL_EMPTY &&
        activeIllegal === undefined
      ) {
        event.preventDefault();
        onPlay(validActivePoint);
      }
      return;
    }
    const next = stepGridPoint(size, focusedPoint, event.key);
    if (next !== null) {
      event.preventDefault();
      setHoveredPoint(null);
      setFocusedPoint(next);
    }
  };

  const blackGradId = `shicho-black-${uid}`;
  const whiteGradId = `shicho-white-${uid}`;
  const boardGradId = `shicho-board-${uid}`;
  const shadowFilterId = `shicho-shadow-${uid}`;

  const lastMove = snapshot.lastMove;
  const capturedColor: Color | null = lastMove
    ? lastMove.player === "black"
      ? "white"
      : "black"
    : null;

  return (
    <div className={styles.frame}>
      <svg
        className={cx(styles.svg, interactive && styles.interactive)}
        viewBox={`0 0 ${String(total)} ${String(total)}`}
        role="grid"
        aria-label={`${String(size)} by ${String(size)} Capture Go board`}
        tabIndex={interactive ? 0 : -1}
        onKeyDown={handleKeyDown}
        onBlur={() => {
          setFocusedPoint(null);
        }}
        onPointerLeave={() => {
          setHoveredPoint(null);
        }}
      >
        <defs>
          <radialGradient id={boardGradId} cx="46%" cy="38%" r="72%">
            <stop offset="0%" stopColor="var(--board-bg)" />
            <stop offset="100%" stopColor="var(--board-bg-edge)" />
          </radialGradient>

          <radialGradient id={blackGradId} cx="34%" cy="29%" r="68%">
            <stop offset="0%" stopColor="var(--stone-black-top)" />
            <stop offset="100%" stopColor="var(--stone-black-base)" />
          </radialGradient>

          <radialGradient id={whiteGradId} cx="34%" cy="28%" r="70%">
            <stop offset="0%" stopColor="var(--stone-white-top)" />
            <stop offset="100%" stopColor="var(--stone-white-base)" />
          </radialGradient>

          <filter
            id={shadowFilterId}
            x="-22%"
            y="-18%"
            width="148%"
            height="152%"
          >
            <feDropShadow
              dx="1.2"
              dy="2.2"
              stdDeviation="1.9"
              floodColor="#000000"
              floodOpacity="0.34"
            />
          </filter>
        </defs>

        <rect
          x="1"
          y="1"
          width={total - 2}
          height={total - 2}
          rx="10"
          fill={`url(#${boardGradId})`}
          stroke="var(--board-border)"
          strokeWidth="1.4"
        />

        <rect
          x="6"
          y="6"
          width={total - 12}
          height={total - 12}
          rx="7"
          fill="none"
          stroke="var(--board-grid)"
          strokeOpacity="0.32"
          strokeWidth="0.7"
        />

        <g shapeRendering="geometricPrecision">
          {Array.from({ length: size }, (_, i) => {
            const offset = pad + i * CELL;
            const isEdge = i === 0 || i === size - 1;
            const width = isEdge ? 1.55 : 1.05;
            return (
              <g key={i}>
                <line
                  x1={pad}
                  y1={offset}
                  x2={pad + span}
                  y2={offset}
                  stroke="var(--board-grid)"
                  strokeWidth={width}
                />
                <line
                  x1={offset}
                  y1={pad}
                  x2={offset}
                  y2={pad + span}
                  stroke="var(--board-grid)"
                  strokeWidth={width}
                />
              </g>
            );
          })}

          {hoshi.map((pt) => (
            <circle
              key={`${String(pt.row)}-${String(pt.col)}`}
              cx={pad + pt.col * CELL}
              cy={pad + pt.row * CELL}
              r={size >= 13 ? 3.1 : 3.5}
              fill="var(--board-hoshi)"
            />
          ))}
        </g>

        {showCoords && (
          <g className={styles.coords} aria-hidden="true">
            {Array.from({ length: size }, (_, i) => {
              const x = pad + i * CELL;
              const y = pad + i * CELL;
              const colLabel = GO_COLUMNS[i] ?? "";
              const rankLabel = String(size - i);
              return (
                <g key={i}>
                  <text x={x} y={17} textAnchor="middle">
                    {colLabel}
                  </text>
                  <text x={x} y={total - 11} textAnchor="middle">
                    {colLabel}
                  </text>
                  <text x={15} y={y + 3.5} textAnchor="middle">
                    {rankLabel}
                  </text>
                  <text x={total - 15} y={y + 3.5} textAnchor="middle">
                    {rankLabel}
                  </text>
                </g>
              );
            })}
          </g>
        )}

        {lastMove &&
          capturedColor &&
          lastMove.captured.map((pt) => {
            const row = Math.floor(pt / size);
            const col = pt % size;
            const cxPos = pad + col * CELL;
            const cyPos = pad + row * CELL;
            return (
              <g
                key={`cap-${String(snapshot.moveCount)}-${String(pt)}`}
                className={styles.capturedGhost}
                aria-hidden="true"
              >
                <circle
                  cx={cxPos}
                  cy={cyPos}
                  r={STONE_R}
                  fill={`url(#${capturedColor === "black" ? blackGradId : whiteGradId})`}
                  stroke={
                    capturedColor === "black"
                      ? "var(--stone-black-ring)"
                      : "var(--stone-white-ring)"
                  }
                  strokeWidth="0.9"
                />
              </g>
            );
          })}

        {snapshot.cells.map((cell, pt) => {
          if (cell === CELL_EMPTY) {
            return null;
          }
          const row = Math.floor(pt / size);
          const col = pt % size;
          const cxPos = pad + col * CELL;
          const cyPos = pad + row * CELL;
          const isBlack = cell === CELL_BLACK;
          const isLast = lastMove !== undefined && lastMove.point === pt;

          return (
            <g
              key={`stone-${String(pt)}-${String(cell)}`}
              className={styles.stone}
              filter={`url(#${shadowFilterId})`}
            >
              <circle
                cx={cxPos}
                cy={cyPos}
                r={STONE_R}
                fill={`url(#${isBlack ? blackGradId : whiteGradId})`}
                stroke={
                  isBlack
                    ? "var(--stone-black-ring)"
                    : "var(--stone-white-ring)"
                }
                strokeWidth="0.9"
              />
              {isLast && (
                <circle
                  cx={cxPos}
                  cy={cyPos}
                  r={STONE_R * 0.4}
                  fill="none"
                  stroke={
                    isBlack
                      ? "var(--last-move-on-black)"
                      : "var(--last-move-on-white)"
                  }
                  strokeWidth="2.3"
                />
              )}
            </g>
          );
        })}

        {interactive &&
          validActivePoint !== null &&
          activeCell === CELL_EMPTY &&
          showHoverHints && (
            <g className={styles.hoverLayer} aria-hidden="true">
              {(() => {
                const row = Math.floor(validActivePoint / size);
                const col = validActivePoint % size;
                const cxPos = pad + col * CELL;
                const cyPos = pad + row * CELL;

                if (activeIllegal !== undefined) {
                  const cross = 7;
                  const label = illegalLabel(activeIllegal);
                  const pillW = label.length * 7.2 + 16;
                  const pillX = Math.max(
                    8,
                    Math.min(total - pillW - 8, cxPos - pillW / 2),
                  );
                  const pillY = row === 0 ? cyPos + 15 : cyPos - 35;
                  return (
                    <>
                      <line
                        x1={cxPos - cross}
                        y1={cyPos - cross}
                        x2={cxPos + cross}
                        y2={cyPos + cross}
                        stroke="var(--danger)"
                        strokeWidth="2.2"
                        strokeLinecap="round"
                      />
                      <line
                        x1={cxPos + cross}
                        y1={cyPos - cross}
                        x2={cxPos - cross}
                        y2={cyPos + cross}
                        stroke="var(--danger)"
                        strokeWidth="2.2"
                        strokeLinecap="round"
                      />
                      <rect
                        x={pillX}
                        y={pillY}
                        width={pillW}
                        height={20}
                        rx="5"
                        fill="var(--surface-1)"
                        stroke="var(--danger)"
                        strokeWidth="1"
                      />
                      <text
                        x={pillX + pillW / 2}
                        y={pillY + 13.5}
                        textAnchor="middle"
                        className={styles.illegalTooltip}
                      >
                        {label}
                      </text>
                    </>
                  );
                }

                return (
                  <circle
                    cx={cxPos}
                    cy={cyPos}
                    r={STONE_R}
                    fill={`url(#${hoverColor === "black" ? blackGradId : whiteGradId})`}
                    opacity="0.44"
                    stroke={
                      hoverColor === "black"
                        ? "var(--stone-black-ring)"
                        : "var(--stone-white-ring)"
                    }
                    strokeWidth="0.9"
                  />
                );
              })()}
            </g>
          )}

        {interactive && focusedPoint !== null && focusedPoint < size * size && (
          <circle
            cx={pad + (focusedPoint % size) * CELL}
            cy={pad + Math.floor(focusedPoint / size) * CELL}
            r={STONE_R + 2.4}
            fill="none"
            stroke="var(--accent)"
            strokeWidth="1.8"
            strokeDasharray="3 2.5"
            className={styles.focusRing}
          />
        )}

        <g>
          {snapshot.cells.map((cell, pt) => {
            const row = Math.floor(pt / size);
            const col = pt % size;
            const x = pad + col * CELL - CELL / 2;
            const y = pad + row * CELL - CELL / 2;
            const illegal = snapshot.illegalEmpty[pt];
            const clickable =
              interactive && cell === CELL_EMPTY && illegal === undefined;
            const coord = formatCoordLabel(size, pt);
            const stateDesc =
              cell === CELL_BLACK
                ? "Black stone"
                : cell === CELL_WHITE
                  ? "White stone"
                  : illegal !== undefined
                    ? `Illegal (${illegalLabel(illegal)})`
                    : "Empty";

            return (
              <rect
                key={pt}
                x={x}
                y={y}
                width={CELL}
                height={CELL}
                fill="transparent"
                className={
                  clickable
                    ? styles.hitLegal
                    : interactive && cell === CELL_EMPTY
                      ? styles.hitIllegal
                      : styles.hitStatic
                }
                aria-label={`${coord} ${stateDesc}`}
                onPointerEnter={() => {
                  if (interactive) {
                    setHoveredPoint(pt);
                  }
                }}
                onClick={() => {
                  if (clickable) {
                    onPlay(pt);
                  }
                }}
              />
            );
          })}
        </g>
      </svg>
    </div>
  );
}
