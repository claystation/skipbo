export type SoundKind = 'card' | 'clear' | 'turn' | 'warning' | 'wood' | 'draw'

/** What a game wants to be heard for one snapshot. */
export interface SoundCue {
  kind: SoundKind
  /** Play it this many times in quick succession; once when left out. */
  times?: number
  /** A second sound after the first, such as your turn after someone's move. */
  then?: SoundKind
}

/** Seconds between the starts of a repeated sound. */
const REPEAT_S = 0.09

interface Note {
  /** Hz */
  freq: number
  /** seconds after the start of the sound */
  at: number
  dur: number
  gain: number
  type: OscillatorType
}

// Tiny synthesised cues: no audio assets to ship, load or license.
const recipes: Record<SoundKind, Note[]> = {
  card: [{ freq: 330, at: 0, dur: 0.07, gain: 0.5, type: 'triangle' }],
  clear: [
    { freq: 523, at: 0, dur: 0.14, gain: 0.5, type: 'sine' },
    { freq: 659, at: 0.09, dur: 0.14, gain: 0.5, type: 'sine' },
    { freq: 784, at: 0.18, dur: 0.28, gain: 0.5, type: 'sine' },
  ],
  // A tile set down on wood: a low knock with a short bright tick on top.
  wood: [
    { freq: 210, at: 0, dur: 0.06, gain: 0.6, type: 'triangle' },
    { freq: 1250, at: 0, dur: 0.025, gain: 0.15, type: 'square' },
  ],
  // Softer: a tile slid out of the pool.
  draw: [{ freq: 180, at: 0, dur: 0.09, gain: 0.3, type: 'sine' }],
  // Three urgent beeps: ten seconds left on your turn.
  warning: [
    { freq: 988, at: 0, dur: 0.1, gain: 0.5, type: 'square' },
    { freq: 988, at: 0.18, dur: 0.1, gain: 0.5, type: 'square' },
    { freq: 988, at: 0.36, dur: 0.1, gain: 0.5, type: 'square' },
  ],
  turn: [
    { freq: 587, at: 0, dur: 0.12, gain: 0.4, type: 'sine' },
    { freq: 880, at: 0.1, dur: 0.18, gain: 0.4, type: 'sine' },
  ],
}

let ctx: AudioContext | null = null

function context(): AudioContext | null {
  if (ctx) return ctx
  const Ctor = typeof AudioContext === 'undefined' ? undefined : AudioContext
  if (!Ctor) return null
  try {
    ctx = new Ctor()
  } catch {
    return null
  }
  return ctx
}

/**
 * Creates and resumes the audio context. Call it from a user gesture: Safari/iOS only
 * unlock audio there, and cues fire from network events, which are not gestures.
 */
export function unlockAudio(): void {
  const ac = context()
  if (ac?.state === 'suspended') void ac.resume().catch(() => {})
}

/** Plays a cue at `volume` (0..1). Silent where audio is unavailable or still locked. */
export function playSound(
  kind: SoundKind,
  volume: number,
  times = 1,
  delay = 0,
): void {
  if (volume <= 0) return
  const ac = context()
  if (!ac) return
  if (ac.state === 'suspended') void ac.resume().catch(() => {})
  const t0 = ac.currentTime + delay
  const notes = Array.from({ length: times }, (_, i) =>
    recipes[kind].map((n) => ({ ...n, at: n.at + i * REPEAT_S })),
  ).flat()
  for (const n of notes) {
    const osc = ac.createOscillator()
    const amp = ac.createGain()
    osc.type = n.type
    osc.frequency.value = n.freq
    const peak = n.gain * volume
    amp.gain.setValueAtTime(0.0001, t0 + n.at)
    amp.gain.exponentialRampToValueAtTime(peak, t0 + n.at + 0.01)
    amp.gain.exponentialRampToValueAtTime(0.0001, t0 + n.at + n.dur)
    osc.connect(amp).connect(ac.destination)
    osc.start(t0 + n.at)
    osc.stop(t0 + n.at + n.dur + 0.02)
  }
}

/** Plays a game's cue: the sound, repeated as asked, then the follow-up. */
export function playCue(cue: SoundCue, volume: number): void {
  const times = cue.times ?? 1
  playSound(cue.kind, volume, times)
  if (cue.then) playSound(cue.then, volume, 1, times * REPEAT_S + 0.08)
}
