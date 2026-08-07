import { test, expect } from '@playwright/test';

test('EPAM navigation: Services -> Client Work', async ({ page }) => {
  await page.goto('https://www.epam.com/', { waitUntil: 'domcontentloaded' });

  // Handle a common cookie banner if it appears.
  const acceptCookies = page.getByRole('button', { name: /accept/i });
  if (await acceptCookies.isVisible().catch(() => false)) {
    await acceptCookies.click();
  }

  // Open the Services menu from the header.
  const servicesMenu = page.locator('header').getByText('Services', { exact: true });
  await expect(servicesMenu).toBeVisible();
  await servicesMenu.hover();
  await servicesMenu.click();

  // Navigate to Client Work.
  const clientWorkLink = page.getByRole('link', { name: /explore our client work/i });
  await expect(clientWorkLink).toBeVisible();
  await clientWorkLink.click();

  // Verify the destination page.
  await expect(page.getByText('Client Work', { exact: true })).toBeVisible();

  // Optional evidence for visual regression.
  await page.screenshot({ path: 'client-work-page.png', fullPage: true });
});
