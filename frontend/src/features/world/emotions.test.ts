import { describe, expect, it } from 'vitest'
import { allEmotions, bossEmotion, EmotionDirector, expressionFor, mentorEmotion, reactionTo, restingEmotion } from './emotions'
import { hapticPatterns } from '@/lib/haptics'

describe('expressions', () => {
  it('gives every emotion a distinct face', () => {
    const faces = allEmotions.map((e) => JSON.stringify({ ...expressionFor(e), emoji: '', label: '' }))
    expect(new Set(faces).size).toBe(allEmotions.length)
    for (const e of allEmotions) expect(expressionFor(e).label).not.toBe('')
  })

  it('smiles when happy, frowns when sad, raises inner brows when worried', () => {
    expect(expressionFor('happy').mouthCurve).toBeGreaterThan(0)
    expect(expressionFor('sad').mouthCurve).toBeLessThan(0)
    expect(expressionFor('sad').tear).toBe(true)
    expect(expressionFor('worried').browTilt).toBeGreaterThan(0)
    expect(expressionFor('angry').browTilt).toBeLessThan(0)
    expect(expressionFor('surprised').mouthOpen).toBe(true)
    expect(expressionFor('excited').arms).toBe('cheer')
  })
})

describe('reactions', () => {
  it('reacts to places by mastery', () => {
    expect(reactionTo({ kind: 'nearPlace', name: 'X', mastery: 0 }).emotion).toBe('curious')
    expect(reactionTo({ kind: 'nearPlace', name: 'X', mastery: 0.5 }).emotion).toBe('happy')
    expect(reactionTo({ kind: 'nearPlace', name: 'X', mastery: 0.9 }).emotion).toBe('proud')
    expect(reactionTo({ kind: 'nearBoss', beaten: false }).emotion).toBe('determined')
    expect(reactionTo({ kind: 'blocked' }).emotion).toBe('worried')
    expect(reactionTo({ kind: 'testResult', passed: true }).emotion).toBe('excited')
    expect(reactionTo({ kind: 'testResult', passed: false }).emotion).toBe('sad')
  })

  it('wears off, then rests happy on a streak or sleepy when idle', () => {
    const d = new EmotionDirector()
    d.react({ kind: 'blocked' }, 1000)
    expect(d.tick(2000, 0, 1000).emotion).toBe('worried')
    expect(d.tick(4000, 5, 4000).emotion).toBe('happy')
    expect(d.tick(4000 + 25_000, 0, 4000).emotion).toBe('sleepy')
    expect(d.mood.line).toMatch(/Zzz/)
    expect(restingEmotion({ idleMs: 0, streak: 0 })).toBe('neutral')
  })

  it('keeps a speech line when Oscar walks away from a spot mid-sentence', () => {
    const d = new EmotionDirector()
    d.react({ kind: 'enterRegion', name: 'R', mastery: 0 }, 0)
    expect(d.react({ kind: 'leaveSpot' }, 500).emotion).toBe('excited')
    expect(d.react({ kind: 'leaveSpot' }, 10_000).emotion).toBe('neutral')
  })

  it('moves the other characters', () => {
    expect(mentorEmotion(true, 0.2)).toBe('happy')
    expect(mentorEmotion(true, 0.9)).toBe('proud')
    expect(mentorEmotion(false, 0.9)).toBe('neutral')
    expect(bossEmotion(false, true)).toBe('angry')
    expect(bossEmotion(true, true)).toBe('defeated')
  })

  it('has a vibration pattern for every game event', () => {
    for (const k of ['tap', 'bump', 'success', 'error', 'victory', 'levelUp', 'enter'] as const) expect(hapticPatterns[k]).toBeTruthy()
  })
})
