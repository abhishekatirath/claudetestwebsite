import { expect, test } from '@playwright/test'

/**
 * Day 88: daily missions point to where they can be done, and finishing the
 * action completes the mission. Uses only the [DEMO] content from cmd/devseed
 * (including its demo Interview Hall questions).
 */
test('daily mission: practise an interview question', async ({ page }, info) => {
  const errors: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error' && !/401|Unauthorized/.test(m.text())) errors.push(`${m.text()} @ ${m.location().url}`)
  })
  const email = `e2e-missions-${info.project.name}-${Date.now()}@example.com`

  await page.goto('/register')
  await page.getByLabel('Your name').fill('Meera')
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Password', { exact: true }).fill('e2e-password-123')
  await page.getByRole('button', { name: 'Create account' }).click()
  await page.getByText('GATE Civil Engineering').first().click()
  await page.getByRole('button', { name: 'Continue' }).click()
  await page.getByText('B.Tech / B.E.').click()
  await page.getByRole('button', { name: 'Start learning' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Hi, Meera' })).toBeVisible()

  await page.goto('/app/missions')
  await expect(page.getByText('Practise an interview question')).toBeVisible()
  // A brand-new student has no open mistakes, so that mission is not offered.
  await expect(page.getByText('Defeat a mistake')).toHaveCount(0)
  await page.getByRole('link', { name: /Open Interview Hall for: Practise an interview question/ }).click()

  await expect(page.getByRole('heading', { level: 1, name: /Interview Hall/ })).toBeVisible()
  await page.getByRole('button', { name: 'Practise this' }).first().click()
  await page.getByRole('button', { name: 'Partly' }).click()
  await page.getByRole('button', { name: 'Show model answer' }).click()
  await expect(page.getByRole('heading', { name: 'Model answer' })).toBeVisible()
  await expect(page.getByText(/DEMO model answer/)).toBeVisible()

  await page.goto('/app/missions')
  const card = page.getByRole('listitem').filter({ hasText: 'Practise an interview question' })
  await expect(card.getByText('Done')).toBeVisible()
  await expect(card.getByRole('link')).toHaveCount(0)

  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1)
  expect(overflow).toBe(false)
  expect(errors).toEqual([])
})
