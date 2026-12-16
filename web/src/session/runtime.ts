import { GameSessionStore } from "./GameSessionStore.ts";
import { LocalWasmTransport } from "./LocalWasmTransport.ts";
import { preferencesStore } from "./PreferencesStore.ts";
import {
  parseRoomCodeFromPath,
  RemoteWsTransport,
} from "./RemoteWsTransport.ts";
import { SoundEngine } from "./sound.ts";

const localTransport = new LocalWasmTransport();
const remoteTransport = new RemoteWsTransport();

export const sessionStore = new GameSessionStore({
  transport: localTransport,
  remote: remoteTransport,
});

const soundEngine = new SoundEngine({
  isEnabled: () => preferencesStore.getSnapshot().soundEnabled,
});

sessionStore.subscribeSound((cue) => {
  soundEngine.play(cue);
});

if (typeof window !== "undefined") {
  const unlockAudio = (): void => {
    soundEngine.unlock();
  };
  window.addEventListener("pointerdown", unlockAudio, { capture: true, passive: true });
  window.addEventListener("touchstart", unlockAudio, { capture: true, passive: true });
  window.addEventListener("touchend", unlockAudio, { capture: true, passive: true });
  window.addEventListener("click", unlockAudio, { capture: true, passive: true });
  window.addEventListener("keydown", unlockAudio, { capture: true, passive: true });

  const initialRoomCode = parseRoomCodeFromPath(window.location.pathname);
  if (initialRoomCode) {
    sessionStore.joinRoom(initialRoomCode);
  } else {
    const warm = (): void => {
      localTransport.preload();
    };
    if (typeof window.requestIdleCallback === "function") {
      window.requestIdleCallback(warm, { timeout: 2000 });
    } else {
      window.setTimeout(warm, 800);
    }
  }
}
