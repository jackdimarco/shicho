import { useSyncExternalStore } from "react";
import { preferencesStore } from "../session/PreferencesStore.ts";
import { sessionStore } from "../session/runtime.ts";
import { cx } from "../styles/cx.ts";
import styles from "./App.module.css";
import { BoardSvg } from "./BoardSvg.tsx";
import { MatchHud } from "./MatchHud.tsx";
import { RoomBanner } from "./RoomBanner.tsx";
import { SettingsPopover } from "./SettingsPopover.tsx";
import { SetupPanel } from "./SetupPanel.tsx";

export function App() {
  const prefs = useSyncExternalStore(
    preferencesStore.subscribe,
    preferencesStore.getSnapshot,
  );
  const session = useSyncExternalStore(
    sessionStore.subscribe,
    sessionStore.getSnapshot,
  );

  const isInMatch =
    session.phase === "playing" ||
    session.phase === "grace_pause" ||
    session.phase === "finished";
  const interactive =
    session.phase === "playing" &&
    !session.botThinking &&
    session.snapshot.status === "playing" &&
    session.snapshot.turn === session.playerColor;

  return (
    <div className={styles.shell}>
      <header className={styles.header}>
        <div className={styles.brand}>
          <span className={styles.wordmark}>SHICHO</span>
          <span className={styles.brandDivider} aria-hidden="true" />
          <span className={styles.tagline}>Capture Go</span>
        </div>

        <div className={styles.headerActions}>
          <button
            type="button"
            className={cx(
              styles.muteBtn,
              !prefs.soundEnabled && styles.muteBtnMuted,
            )}
            aria-label={prefs.soundEnabled ? "Mute audio" : "Unmute audio"}
            aria-pressed={!prefs.soundEnabled}
            onClick={() => {
              preferencesStore.toggleSound();
            }}
          >
            {prefs.soundEnabled ? (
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
                <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
                <path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
                <path d="M19.07 4.93a10 10 0 0 1 0 14.14" />
              </svg>
            ) : (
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
                <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
                <line x1="23" y1="9" x2="17" y2="15" />
                <line x1="17" y1="9" x2="23" y2="15" />
              </svg>
            )}
          </button>

          <SettingsPopover
            prefs={prefs}
            onThemeChange={(theme) => {
              preferencesStore.setTheme(theme);
            }}
            onToggleCoords={(enabled) => {
              preferencesStore.setShowCoords(enabled);
            }}
            onToggleHoverHints={(enabled) => {
              preferencesStore.setShowHoverHints(enabled);
            }}
            onToggleSound={(enabled) => {
              preferencesStore.setSoundEnabled(enabled);
            }}
          />
        </div>
      </header>

      <main className={styles.main}>
        <div className={styles.stage}>
          <div className={styles.boardColumn}>
            <BoardSvg
              snapshot={session.snapshot}
              interactive={interactive}
              hoverColor={session.snapshot.turn}
              showCoords={prefs.showCoords}
              showHoverHints={prefs.showHoverHints}
              onPlay={(pt) => {
                sessionStore.play(pt);
              }}
            />

            {session.phase === "starting" && (
              <div className={styles.statusPill} role="status">
                {session.mode === "remote"
                  ? "Connecting to room…"
                  : "Initializing Capture Go engine…"}
              </div>
            )}
            {session.phase === "setup" && (
              <div className={styles.previewCaption}>
                Live board preview · {session.draftConfig.boardSize}×
                {session.draftConfig.boardSize}
                {session.draftConfig.opening === "crosscut"
                  ? " · Cross-Cut opening"
                  : " · Empty board"}
              </div>
            )}
          </div>

          <div className={styles.railColumn}>
            {session.mode === "remote" && session.room && (
              <RoomBanner
                phase={session.phase}
                room={session.room}
                onCancel={() => {
                  sessionStore.returnToSetup();
                }}
              />
            )}

            {isInMatch ? (
              <MatchHud
                mode={session.mode}
                phase={session.phase}
                snapshot={session.snapshot}
                playerColor={session.playerColor}
                difficulty={session.difficulty}
                clocks={session.clocks}
                botThinking={session.botThinking}
                room={session.room}
                error={session.error}
                onPass={() => {
                  sessionStore.pass();
                }}
                onResign={() => {
                  sessionStore.resign();
                }}
                onRematch={() => {
                  sessionStore.rematch();
                }}
                onReturnToSetup={() => {
                  sessionStore.returnToSetup();
                }}
                onClearError={() => {
                  sessionStore.clearError();
                }}
              />
            ) : session.phase === "waiting" ? null : (
              <SetupPanel
                selectedPresetId={session.selectedPresetId}
                draftConfig={session.draftConfig}
                difficulty={session.difficulty}
                starting={session.phase === "starting"}
                error={session.error}
                onSelectPreset={(id) => {
                  sessionStore.selectPreset(id);
                }}
                onSelectCustom={() => {
                  sessionStore.selectCustom();
                }}
                onUpdateCustom={(patch) => {
                  sessionStore.updateCustomConfig(patch);
                }}
                onSetDifficulty={(diff) => {
                  sessionStore.setDifficulty(diff);
                }}
                onStartMatch={() => {
                  sessionStore.startMatch();
                }}
                onCreateRoom={() => {
                  sessionStore.createRoom();
                }}
                onClearError={() => {
                  sessionStore.clearError();
                }}
              />
            )}
          </div>
        </div>
      </main>
    </div>
  );
}
