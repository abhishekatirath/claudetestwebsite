import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { Mission } from '@/lib/api/types'
import { fakeApi } from '@/test/fakeApi'
import { jsonResponse, renderRoute } from '@/test/render'
import { missionLink } from './missionLinks'

const mission = (m: Partial<Mission>): Mission => ({
  code: 'review_3', title: 'Review 3 revision cards', target: 3, progress: 0, xpReward: 15, completed: false, ...m,
})

describe('Daily missions (Day 88)', () => {
  it('links each unfinished mission to where it can be done', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /me/missions': () =>
          jsonResponse(200, {
            items: [
              mission({}),
              mission({ code: 'fix_mistake', title: 'Defeat a mistake', target: 1, xpReward: 20 }),
              mission({ code: 'interview_1', title: 'Practise an interview question', target: 1, progress: 1, completed: true }),
            ],
          }),
      },
    })
    renderRoute('/app/missions')
    expect(await screen.findByRole('link', { name: /Open revision cards for: Review 3 revision cards/ })).toHaveAttribute(
      'href',
      '/app/revision',
    )
    expect(screen.getByRole('link', { name: /Open Mistake Library for: Defeat a mistake/ })).toHaveAttribute('href', '/app/mistakes')
    // Finished missions show "Done" and no link.
    expect(screen.queryByRole('link', { name: /Interview Hall for/ })).not.toBeInTheDocument()
    expect(screen.getByText('Done')).toBeInTheDocument()
  })

  it('sends unknown missions to the world', () => {
    expect(missionLink('something_new').to).toBe('/app/world')
    expect(missionLink('test_1').to).toBe('/app/tests')
  })
})
