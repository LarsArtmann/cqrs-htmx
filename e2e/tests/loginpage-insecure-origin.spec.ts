import { expect, test, type BrowserContext } from "@playwright/test";

/**
 * loginpage on an origin the browser does not trust (2026-12-06).
 *
 * WebAuthn is a secure-context API: on a plain-http origin that is not
 * localhost every browser withholds PublicKeyCredential. The page used to
 * report that as "Your browser does not support passkeys", sending the
 * visitor after a browser problem that did not exist (reported twice from a
 * LAN-addressed dev server). The notice must name the address instead and
 * point at the same page on localhost.
 *
 * The browser state is real, not simulated. Chromium decides whether an
 * origin is trusted from the address alone: a plain-http host that is
 * neither "localhost" nor an IP literal is untrusted whatever the network
 * path. INSECURE_HOST needs no DNS and no launch options — the bytes are
 * served from the e2e server through request routing, and the precondition
 * is asserted, so the spec fails loudly if the browser ever starts trusting
 * that origin.
 */

// Not resolvable by design: every request for it is routed to the server.
const INSECURE_HOST = "loginpage-insecure.test";

function baseURL(): string {
  return test.info().project.use.baseURL ?? "http://localhost:18923";
}

// serveFrom makes origin answer with the e2e server's pages.
async function serveFrom(context: BrowserContext): Promise<string> {
  const base = baseURL();
  const origin = `http://${INSECURE_HOST}:${new URL(base).port || "80"}`;
  await context.route(`${origin}/**`, async (route) => {
    const response = await route.fetch({ url: route.request().url().replace(origin, base) });
    await route.fulfill({ response });
  });
  return origin;
}

test("untrusted origin: passkey forms give way to the address notice", async ({ page, context }) => {
  const origin = await serveFrom(context);
  await page.goto(`${origin}/login`);

  // The precondition this spec exists for.
  expect(await page.evaluate(() => window.isSecureContext)).toBe(false);
  expect(await page.evaluate(() => typeof window.PublicKeyCredential)).toBe("undefined");

  await expect(page.locator("#lp-login-form")).toBeHidden();
  await expect(page.locator("#lp-register-section")).toBeHidden();
  // Not "Don't have an account?" without its link.
  await expect(page.locator("#lp-register-prompt")).toBeHidden();
  // This browser supports passkeys (the control below proves it); the page
  // must not blame it.
  await expect(page.locator("#lp-no-webauthn")).toBeHidden();

  await expect(page.locator("#lp-insecure-origin")).toBeVisible();
  await expect(page.locator("#lp-insecure-address")).toHaveText(origin);
  const local = `http://localhost:${new URL(baseURL()).port}/login`;
  await expect(page.locator("#lp-localhost-link")).toHaveText(local);
  await expect(page.locator("#lp-localhost-link")).toHaveAttribute("href", local);
  await expect(page.locator("#lp-https-hint")).toBeHidden();
});

test("control: the same page on localhost keeps the passkey form", async ({ page }) => {
  await page.goto("/login");

  expect(await page.evaluate(() => window.isSecureContext)).toBe(true);
  expect(await page.evaluate(() => typeof window.PublicKeyCredential)).toBe("function");

  await expect(page.locator("#lp-login-form")).toBeVisible();
  await expect(page.locator("#lp-register-prompt")).toBeVisible();
  await expect(page.locator("#lp-insecure-origin")).toBeHidden();
  await expect(page.locator("#lp-no-webauthn")).toBeHidden();
});
