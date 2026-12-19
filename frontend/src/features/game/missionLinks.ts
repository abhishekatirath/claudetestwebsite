import { DEFAULT_SUBJECT } from '@/app/navigation'

/**
 * Day 88: where each mission can be done. Unknown codes (new missions added
 * by an admin) fall back to the world.
 */
export function missionLink(code: string): { to: string; label: string } {
  switch (code) {
    case 'review_3':
      return { to: '/app/revision', label: 'Open revision cards' }
    case 'fix_mistake':
      return { to: '/app/mistakes', label: 'Open Mistake Library' }
    case 'interview_1':
      return { to: '/app/interview', label: 'Open Interview Hall' }
    case 'test_1':
      return { to: '/app/tests', label: 'Choose a test' }
    case 'lesson_1':
    case 'practice_5':
    case 'correct_3':
      return { to: `/app/map/${DEFAULT_SUBJECT}`, label: 'Pick a topic' }
    default:
      return { to: '/app/world', label: 'Go to the world' }
  }
}
