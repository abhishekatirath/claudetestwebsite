/**
 * Emotions and facial expressions for Oscar and the other characters in the
 * 3D world (requested Dec 18: make the game feel real). Pure data and rules,
 * so they are easy to test; WorldScene draws them.
 */
export type Emotion =
  | 'neutral'
  | 'happy'
  | 'excited'
  | 'curious'
  | 'proud'
  | 'determined'
  | 'worried'
  | 'sad'
  | 'surprised'
  | 'sleepy'
  | 'angry'
  | 'defeated'

/** How a face and body look for one emotion. Numbers are in model units. */
export type Expression = {
  /** Mouth curve: + smile, - frown, 0 straight. */
  mouthCurve: number
  /** Round open mouth (surprise, yawn). */
  mouthOpen: boolean
  mouthWidth: number
  /** Eye height scale: 1 open, 0.25 squint/sleepy, 1.3 wide. */
  eyeScale: number
  /** Eyebrow tilt in radians: + inner ends up (worried/sad), - inner ends down (angry/determined). */
  browTilt: number
  /** Eyebrow height offset. */
  browLift: number
  blush: boolean
  sweat: boolean
  tear: boolean
  sparkle: boolean
  /** Dizzy swirl stars over the head. */
  dizzy: boolean
  /** Arm pose. */
  arms: 'down' | 'wave' | 'cheer' | 'hips' | 'droop' | 'think'
  /** Head tilt in radians (curious). */
  headTilt: number
  /** Little jumps (off with reduced motion). */
  bounce: number
  /** Body slump forward in radians. */
  slump: number
  emoji: string
  label: string
}

const base: Expression = {
  mouthCurve: 0.04, mouthOpen: false, mouthWidth: 0.16, eyeScale: 1, browTilt: 0, browLift: 0,
  blush: false, sweat: false, tear: false, sparkle: false, dizzy: false,
  arms: 'down', headTilt: 0, bounce: 0, slump: 0, emoji: '🙂', label: 'Calm',
}

const table: Record<Emotion, Partial<Expression>> = {
  neutral: {},
  happy: { mouthCurve: 0.1, blush: true, browLift: 0.02, emoji: '😊', label: 'Happy' },
  excited: { mouthCurve: 0.12, mouthWidth: 0.2, eyeScale: 1.25, browLift: 0.05, sparkle: true, arms: 'cheer', bounce: 0.35, blush: true, emoji: '🤩', label: 'Excited' },
  curious: { mouthCurve: 0.02, mouthWidth: 0.1, eyeScale: 1.15, browTilt: 0.15, browLift: 0.04, arms: 'think', headTilt: 0.25, emoji: '🤔', label: 'Curious' },
  proud: { mouthCurve: 0.1, eyeScale: 0.7, browLift: 0.03, arms: 'hips', blush: true, sparkle: true, emoji: '😎', label: 'Proud' },
  determined: { mouthCurve: -0.02, mouthWidth: 0.14, eyeScale: 0.85, browTilt: -0.3, arms: 'hips', emoji: '😤', label: 'Determined' },
  worried: { mouthCurve: -0.06, mouthWidth: 0.12, eyeScale: 1.1, browTilt: 0.35, browLift: 0.03, sweat: true, emoji: '😟', label: 'Worried' },
  sad: { mouthCurve: -0.09, eyeScale: 0.8, browTilt: 0.4, tear: true, arms: 'droop', slump: 0.18, emoji: '😢', label: 'Sad' },
  surprised: { mouthOpen: true, eyeScale: 1.35, browLift: 0.08, emoji: '😮', label: 'Surprised' },
  sleepy: { mouthOpen: true, mouthWidth: 0.1, eyeScale: 0.22, browLift: -0.02, arms: 'droop', slump: 0.1, emoji: '🥱', label: 'Sleepy' },
  angry: { mouthCurve: -0.08, eyeScale: 0.8, browTilt: -0.45, browLift: -0.02, arms: 'hips', emoji: '😠', label: 'Fierce' },
  defeated: { mouthCurve: -0.05, mouthOpen: true, eyeScale: 0.3, browTilt: 0.3, dizzy: true, arms: 'droop', slump: 0.3, emoji: '😵', label: 'Defeated' },
}

export function expressionFor(e: Emotion): Expression {
  return { ...base, ...table[e] }
}

export const allEmotions = Object.keys(table) as Emotion[]

/** Things that happen in the world and change Oscar's mood. */
export type WorldEvent =
  | { kind: 'enterRegion'; name: string; mastery: number }
  | { kind: 'nearPlace'; name: string; mastery: number }
  | { kind: 'nearBoss'; beaten: boolean }
  | { kind: 'leaveSpot' }
  | { kind: 'blocked' }
  | { kind: 'testResult'; passed: boolean }
  | { kind: 'levelUp' }

export type Mood = { emotion: Emotion; line: string | null; until: number }

const pick = <T,>(xs: T[], seed: number) => xs[Math.abs(Math.floor(seed)) % xs.length]!

/** Oscar's reaction and line of speech. Lines are short and never technical. */
export function reactionTo(ev: WorldEvent, seed = 0): { emotion: Emotion; line: string | null; ms: number } {
  switch (ev.kind) {
    case 'enterRegion':
      return ev.mastery >= 0.8
        ? { emotion: 'proud', line: `${ev.name}: I know this place well!`, ms: 3000 }
        : { emotion: 'excited', line: pick([`Welcome to ${ev.name}!`, `New region: ${ev.name}!`, `Let's explore ${ev.name}!`], seed), ms: 3000 }
    case 'nearPlace':
      return ev.mastery >= 0.8
        ? { emotion: 'proud', line: `${ev.name}: mastered!`, ms: 2500 }
        : ev.mastery === 0
          ? { emotion: 'curious', line: pick(['Ooh, what is in here?', 'Something new to learn!', 'Let me take a look.'], seed), ms: 2500 }
          : { emotion: 'happy', line: pick(['Back for more practice!', 'Getting better here.'], seed), ms: 2500 }
    case 'nearBoss':
      return ev.beaten
        ? { emotion: 'proud', line: 'We beat this boss already!', ms: 2500 }
        : { emotion: 'determined', line: pick(['The region boss! Ready when you are.', 'Time to show what we learned.'], seed), ms: 3000 }
    case 'blocked':
      return { emotion: 'worried', line: 'This gate is still locked…', ms: 2500 }
    case 'testResult':
      return ev.passed
        ? { emotion: 'excited', line: 'We did it! Great work!', ms: 4000 }
        : { emotion: 'sad', line: 'Not this time. Let’s practise and try again.', ms: 4000 }
    case 'levelUp':
      return { emotion: 'excited', line: 'Level up!', ms: 3500 }
    case 'leaveSpot':
      return { emotion: 'neutral', line: null, ms: 0 }
  }
}

/** Mood when nothing special is happening. */
export function restingEmotion(opts: { idleMs: number; streak: number }): Emotion {
  if (opts.idleMs > 20_000) return 'sleepy'
  if (opts.streak >= 3) return 'happy'
  return 'neutral'
}

/**
 * Keeps Oscar's current mood: a reaction lasts a few seconds, then Oscar goes
 * back to resting (happy on a streak, sleepy when left alone).
 */
export class EmotionDirector {
  mood: Mood = { emotion: 'neutral', line: null, until: 0 }
  lastActive = 0
  private n = 0

  react(ev: WorldEvent, now: number): Mood {
    const r = reactionTo(ev, this.n++)
    this.lastActive = now
    if (ev.kind === 'leaveSpot') {
      if (this.mood.line && this.mood.until > now) return this.mood
      this.mood = { emotion: 'neutral', line: null, until: 0 }
      return this.mood
    }
    this.mood = { emotion: r.emotion, line: r.line, until: now + r.ms }
    return this.mood
  }

  /** Call regularly; returns the mood to show now. */
  tick(now: number, streak: number, movedAt: number): Mood {
    this.lastActive = Math.max(this.lastActive, movedAt)
    if (this.mood.until > now) return this.mood
    const emotion = restingEmotion({ idleMs: now - this.lastActive, streak })
    if (emotion !== this.mood.emotion || this.mood.line) this.mood = { emotion, line: emotion === 'sleepy' ? 'Zzz… shall we keep going?' : null, until: 0 }
    return this.mood
  }
}

/** Mood of a region mentor: waves when Oscar is in the region. */
export function mentorEmotion(oscarHere: boolean, mastery: number): Emotion {
  if (oscarHere) return mastery >= 0.8 ? 'proud' : 'happy'
  return 'neutral'
}

/** Mood of a boss guardian. */
export function bossEmotion(beaten: boolean, oscarNear: boolean): Emotion {
  if (beaten) return 'defeated'
  return oscarNear ? 'angry' : 'determined'
}

// Carries a test result from the result page back to the world.
const KEY = 'eq-world-event'

export function rememberTestResult(passed: boolean) {
  try {
    sessionStorage.setItem(KEY, passed ? 'pass' : 'fail')
  } catch {
    // ignore
  }
}

export function takeTestResult(): boolean | null {
  try {
    const v = sessionStorage.getItem(KEY)
    sessionStorage.removeItem(KEY)
    return v === 'pass' ? true : v === 'fail' ? false : null
  } catch {
    return null
  }
}
