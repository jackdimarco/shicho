import { GameSessionStore } from "./GameSessionStore.ts";
import { LocalWasmTransport } from "./LocalWasmTransport.ts";
import { preferencesStore } from "./PreferencesStore.ts";
import { SoundEngine } from "./sound.ts";

const localTransport = new LocalWasmTransport();

export const sessionStore = new GameSessionStore({
  transport: localTransport,
});

const soundEngine = new SoundEngine({
  isEnabled: () => preferencesStore.getSnapshot().soundEnabled,
});

sessionStore.subscribeSound((cue) => {
  soundEngine.play(cue);
});
