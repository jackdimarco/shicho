import { useRef } from "react";
import { Glyph } from "./Glyph.tsx";
import styles from "./RulesDialog.module.css";

function CaptureDiagram() {
  return (
    <svg
      className={styles.diagram}
      viewBox="0 0 88 88"
      role="img"
      aria-label="White stone with one remaining liberty surrounded by three black stones"
    >
      <rect width="88" height="88" rx="8" fill="var(--board-bg)" stroke="var(--border-subtle)" />
      <g stroke="var(--board-grid)" strokeWidth="1.2">
        <line x1="20" y1="20" x2="68" y2="20" />
        <line x1="20" y1="44" x2="68" y2="44" />
        <line x1="20" y1="68" x2="68" y2="68" />
        <line x1="20" y1="20" x2="20" y2="68" />
        <line x1="44" y1="20" x2="44" y2="68" />
        <line x1="68" y1="20" x2="68" y2="68" />
      </g>
      <circle cx="44" cy="20" r="9.5" fill="var(--stone-black-base)" stroke="var(--stone-black-ring)" />
      <circle cx="20" cy="44" r="9.5" fill="var(--stone-black-base)" stroke="var(--stone-black-ring)" />
      <circle cx="68" cy="44" r="9.5" fill="var(--stone-black-base)" stroke="var(--stone-black-ring)" />
      <circle cx="44" cy="44" r="9.5" fill="var(--stone-white-top)" stroke="var(--stone-white-ring)" />
      <circle cx="44" cy="68" r="5" fill="none" stroke="var(--accent)" strokeWidth="2.2" />
    </svg>
  );
}

function SuicideDiagram() {
  return (
    <svg
      className={styles.diagram}
      viewBox="0 0 88 88"
      role="img"
      aria-label="Empty intersection surrounded by four black stones marked illegal for white"
    >
      <rect width="88" height="88" rx="8" fill="var(--board-bg)" stroke="var(--border-subtle)" />
      <g stroke="var(--board-grid)" strokeWidth="1.2">
        <line x1="20" y1="20" x2="68" y2="20" />
        <line x1="20" y1="44" x2="68" y2="44" />
        <line x1="20" y1="68" x2="68" y2="68" />
        <line x1="20" y1="20" x2="20" y2="68" />
        <line x1="44" y1="20" x2="44" y2="68" />
        <line x1="68" y1="20" x2="68" y2="68" />
      </g>
      <circle cx="44" cy="20" r="9.5" fill="var(--stone-black-base)" stroke="var(--stone-black-ring)" />
      <circle cx="20" cy="44" r="9.5" fill="var(--stone-black-base)" stroke="var(--stone-black-ring)" />
      <circle cx="68" cy="44" r="9.5" fill="var(--stone-black-base)" stroke="var(--stone-black-ring)" />
      <circle cx="44" cy="68" r="9.5" fill="var(--stone-black-base)" stroke="var(--stone-black-ring)" />
      <path d="M39 39l10 10M49 39l-10 10" stroke="var(--danger)" strokeWidth="2.2" strokeLinecap="round" />
    </svg>
  );
}

export function RulesDialog() {
  const dialog = useRef<HTMLDialogElement>(null);

  return (
    <>
      <button
        type="button"
        aria-label="How to play"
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
          <circle cx="12" cy="12" r="9.5" />
          <path d="M9.5 9.2a2.6 2.6 0 0 1 5 .8c0 1.8-2.5 2.2-2.5 3.6" />
          <circle cx="12" cy="17.2" r="0.7" fill="currentColor" stroke="none" />
        </svg>
      </button>

      <dialog
        ref={dialog}
        className={styles.dialog}
        aria-label="How to play Capture Go"
        onClick={(event) => {
          if (event.target === event.currentTarget) event.currentTarget.close();
        }}
      >
        <div className={styles.header}>
          <h2>How to play</h2>
          <button
            type="button"
            aria-label="Close rules"
            onClick={() => { dialog.current?.close(); }}
          >
            <Glyph name="close" size={20} />
          </button>
        </div>

        <div className={styles.body}>
          <section className={styles.section}>
            <h3>Goal</h3>
            <p>
              Black moves first. Players take turns placing stones on empty{" "}
              <strong>intersections</strong> (where lines cross). The first
              player to reach the match capture target wins.
            </p>
          </section>

          <section className={styles.illustrated}>
            <div>
              <h3>Liberties &amp; capturing</h3>
              <p>
                Every stone—and every orthogonally connected chain—relies on
                adjacent empty intersections called <strong>liberties</strong>{" "}
                (diagonals do not connect). Fill an opponent group’s last
                liberty to capture and remove every stone in that group.
              </p>
            </div>
            <CaptureDiagram />
          </section>

          <section className={styles.illustrated}>
            <div>
              <h3>No suicide</h3>
              <p>
                You cannot place a stone that leaves your own group with zero
                liberties—unless that move immediately captures one or more
                opponent stones first.
              </p>
            </div>
            <SuicideDiagram />
          </section>

          <section className={styles.section}>
            <h3>Simple Ko</h3>
            <p>
              If a move captures a single stone and leaves the capturing stone
              vulnerable to an immediate recapture, your opponent cannot replay
              on that exact intersection on the very next turn. Play elsewhere
              first.
            </p>
          </section>

          <section className={styles.section}>
            <h3>Passing, openings &amp; clocks</h3>
            <ul className={styles.list}>
              <li>
                <strong>Double pass:</strong> Two consecutive passes end the
                game—more captures wins, or equal captures draw.
              </li>
              <li>
                <strong>Cross-Cut opening:</strong> Starts with 4 alternating
                stones in the center for immediate contact.
              </li>
              <li>
                <strong>Fischer clocks:</strong> Start ticking after both
                players make their first move, adding the increment after each
                turn.
              </li>
            </ul>
          </section>
        </div>
      </dialog>
    </>
  );
}
