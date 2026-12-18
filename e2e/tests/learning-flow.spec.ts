import { expect, test, type Page } from '@playwright/test'

/**
 * Day 30: a new student registers, sets up, opens the world, reads a lesson,
 * practises, takes a timed topic test and sees the result and badges.
 * Uses only the clearly labelled [DEMO] placeholder content.
 */
test('learning flow from sign-up to test result', async ({ page }, info) => {
  const errors: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error' && !/401|Unauthorized/.test(m.text())) errors.push(`${m.text()} @ ${m.location().url}`)
  })
  page.on('response', (r) => {
    if (r.status() === 404) errors.push(`404 ${new URL(r.url()).pathname}`)
  })
  const email = `e2e-${info.project.name}-${Date.now()}@example.com`

  await page.goto('/register')
  await page.getByLabel('Your name').fill('Ravi')
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Password', { exact: true }).fill('e2e-password-123')
  await page.getByRole('button', { name: 'Create account' }).click()

  await expect(page.getByRole('heading', { name: 'Which exam are you preparing for?' })).toBeVisible()
  await page.getByText('GATE Civil Engineering').first().click()
  await page.getByRole('button', { name: 'Continue' }).click()
  await page.getByText('B.Tech / B.E.').click()
  await page.getByRole('button', { name: 'Start learning' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Hi, Ravi' })).toBeVisible()

  // The world (3D in a real browser) shows the HUD and the view switch.
  await page.goto('/app/world')
  await expect(page.getByRole('group', { name: 'World view' })).toBeVisible()
  await page.getByRole('button', { name: /List/ }).click()
  await expect(page.getByText('Region 1: Soil properties and classification')).toBeVisible()
  await page.getByRole('link', { name: /Three-phase system/ }).click()

  // Lesson (Day 22).
  await expect(page.getByRole('heading', { level: 1, name: /Three-phase system/ })).toBeVisible()
  await page.getByRole('link', { name: /\[DEMO\]/ }).first().click()
  await expect(page.getByText('Placeholder lesson — not real content.')).toBeVisible()
  const complete = page.getByRole('button', { name: 'Mark complete' })
  await expect(complete).toBeEnabled({ timeout: 15_000 })
  await complete.click()
  await expect(page.getByText('Lesson complete')).toBeVisible()
  await expect(page.getByText('Badge earned: Bookworm')).toBeVisible()

  // Practice (Days 23-26).
  await page.getByRole('link', { name: 'Practise this topic' }).click()
  for (let i = 0; i < 3; i++) {
    await answerShown(page)
    await page.getByRole('button', { name: 'Check answer' }).click()
    await expect(page.getByText(/Correct!|Not quite\./)).toBeVisible()
    await page.getByRole('button', { name: 'Next question' }).click()
  }

  // Timed topic test (Days 27-29).
  await page.getByRole('link', { name: /Three-phase system/ }).click()
  await page.getByRole('button', { name: /Take a timed topic test/ }).click()
  await expect(page.getByRole('timer')).toBeVisible()
  for (let i = 0; i < 3; i++) {
    await answerShown(page)
    await page.getByRole('button', { name: 'Save & next' }).click()
    await expect(page.getByText('Answer not saved yet')).toHaveCount(0)
  }
  await page.getByRole('button', { name: 'Submit', exact: true }).click()
  const dialog = page.getByRole('dialog', { name: 'Submit the test?' })
  await expect(dialog).toContainText('Answered: 3 of 8')
  await dialog.getByRole('button', { name: 'Submit test' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Test result' })).toBeVisible()
  await expect(page.getByText('Explanation').first()).toBeVisible()
  if (info.project.name === 'desktop') await page.screenshot({ path: test.info().outputPath('result.png'), fullPage: false })

  // Achievements (Days 31-32).
  await page.goto('/app/achievements')
  await expect(page.getByText('Test Taker')).toBeVisible()
  await expect(page.getByText('Earned', { exact: false }).first()).toBeVisible()

  // No layout overflow on any screen size, and nothing stored in localStorage.
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1)
  expect(overflow).toBe(false)
  expect(await page.evaluate(() => localStorage.length)).toBe(0)
  expect(errors).toEqual([])
})

/** Answers whatever question is on screen with its first option (or 1 for numbers). */
async function answerShown(page: Page) {
  const number = page.getByLabel(/Your answer/)
  const first = page.locator('fieldset input[type=radio], fieldset input[type=checkbox]').first()
  await expect(number.or(first)).toBeVisible()
  if (await number.isVisible()) await number.fill('1')
  else await first.check()
}
