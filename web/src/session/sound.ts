import type { SoundCue } from "./GameSessionStore.ts";

export interface SoundEngineOptions {
  readonly isEnabled: () => boolean;
  readonly createContext?: () => AudioContext | null;
}

function defaultCreateContext(): AudioContext | null {
  if (typeof AudioContext === "undefined") {
    return null;
  }
  try {
    return new AudioContext();
  } catch {
    return null;
  }
}

export class SoundEngine {
  private readonly isEnabled: () => boolean;
  private readonly createContext: () => AudioContext | null;
  private ctx: AudioContext | null = null;
  private noiseBuffer: AudioBuffer | null = null;

  constructor(options: SoundEngineOptions) {
    this.isEnabled = options.isEnabled;
    this.createContext = options.createContext ?? defaultCreateContext;
  }

  play(cue: SoundCue): void {
    if (!this.isEnabled()) {
      return;
    }
    const ctx = this.ensureContext();
    if (!ctx) {
      return;
    }
    if (ctx.state === "suspended") {
      void ctx.resume();
    }

    const t = ctx.currentTime;
    switch (cue) {
      case "place":
        this.playStoneClack(ctx, t);
        return;
      case "capture":
        this.playStoneClack(ctx, t);
        this.playTone(ctx, 587.33, t + 0.035, 0.24, 0.065);
        this.playTone(ctx, 880.0, t + 0.055, 0.28, 0.05);
        return;
      case "pass":
        this.playPitchDrop(ctx, 240, 175, t, 0.06, 0.06);
        return;
      case "win":
        this.playTone(ctx, 587.33, t, 0.36, 0.075);
        this.playTone(ctx, 659.25, t + 0.095, 0.38, 0.075);
        this.playTone(ctx, 880.0, t + 0.19, 0.5, 0.085);
        return;
      case "lose":
        this.playTone(ctx, 329.63, t, 0.34, 0.07);
        this.playTone(ctx, 246.94, t + 0.13, 0.44, 0.075);
        return;
      case "draw":
        this.playTone(ctx, 293.66, t, 0.4, 0.065);
        this.playTone(ctx, 440.0, t, 0.4, 0.055);
        return;
    }
  }

  dispose(): void {
    if (this.ctx) {
      void this.ctx.close();
      this.ctx = null;
      this.noiseBuffer = null;
    }
  }

  private ensureContext(): AudioContext | null {
    if (!this.ctx) {
      this.ctx = this.createContext();
    }
    return this.ctx;
  }

  private getNoiseBuffer(ctx: AudioContext): AudioBuffer {
    if (this.noiseBuffer) {
      return this.noiseBuffer;
    }
    const sampleCount = Math.max(1, Math.floor(ctx.sampleRate * 0.03));
    const buffer = ctx.createBuffer(1, sampleCount, ctx.sampleRate);
    const data = buffer.getChannelData(0);
    for (let i = 0; i < sampleCount; i++) {
      data[i] = (Math.random() * 2 - 1) * Math.exp(-i / (sampleCount * 0.28));
    }
    this.noiseBuffer = buffer;
    return buffer;
  }

  private playStoneClack(ctx: AudioContext, t: number): void {
    const jitter = 0.95 + Math.random() * 0.1;

    const noise = ctx.createBufferSource();
    noise.buffer = this.getNoiseBuffer(ctx);

    const filter = ctx.createBiquadFilter();
    filter.type = "bandpass";
    filter.frequency.setValueAtTime(2100 * jitter, t);
    filter.Q.setValueAtTime(2.4, t);

    const noiseGain = ctx.createGain();
    noiseGain.gain.setValueAtTime(0.18, t);
    noiseGain.gain.exponentialRampToValueAtTime(0.001, t + 0.024);

    noise.connect(filter);
    filter.connect(noiseGain);
    noiseGain.connect(ctx.destination);
    noise.start(t);
    noise.stop(t + 0.028);

    this.playPitchDrop(ctx, 340 * jitter, 145 * jitter, t, 0.048, 0.11);
  }

  private playPitchDrop(
    ctx: AudioContext,
    startHz: number,
    endHz: number,
    t: number,
    durationSec: number,
    peakGain: number,
  ): void {
    const osc = ctx.createOscillator();
    osc.type = "sine";
    osc.frequency.setValueAtTime(startHz, t);
    osc.frequency.exponentialRampToValueAtTime(endHz, t + durationSec);

    const gain = ctx.createGain();
    gain.gain.setValueAtTime(peakGain, t);
    gain.gain.exponentialRampToValueAtTime(0.001, t + durationSec);

    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start(t);
    osc.stop(t + durationSec + 0.005);
  }

  private playTone(
    ctx: AudioContext,
    freqHz: number,
    t: number,
    durationSec: number,
    peakGain: number,
  ): void {
    const osc = ctx.createOscillator();
    osc.type = "sine";
    osc.frequency.setValueAtTime(freqHz, t);

    const gain = ctx.createGain();
    gain.gain.setValueAtTime(0.0001, t);
    gain.gain.linearRampToValueAtTime(peakGain, t + 0.008);
    gain.gain.exponentialRampToValueAtTime(0.0008, t + durationSec);

    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start(t);
    osc.stop(t + durationSec + 0.01);
  }
}
