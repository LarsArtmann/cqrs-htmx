import { expect, test } from "@playwright/test";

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
 * The state is real, not simulated: Chromium resolves INSECURE_HOST to the
 * e2e server through its host-resolver rules, and a name that is neither
 * "localhost" nor an IP literal is an untrusted origin, exactly like
 * http://<LAN-IP>:<port>. The precondition is asserted, so the spec fails
 * loudly if the browser ever starts trusting that origin.
 */

// Resolved to loopback by the launch argument below; nothing else changes.
const INSECURE_HOST = "loginpage-insecure.test";

// Scoped to this file: every other spec keeps the project's launch options.
test.use({
  launchOptions: { args: [`--host-resolver-rules=MAP ${INSECURE_HOST} 127.0.0.1`] },
});

function port(): string {
  const base = new URL(test.info().project.use.baseURL ?? "http://localhost:18923");
  return base.port || "80";
}

test("untrusted origin: passkey forms give way to the address notice", async ({ page }) => {
  await page.goto(`http://${INSECURE_HOST}:${port()}/login`);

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
  await expect(page.locator("#lp-insecure-address")).toHaveText(
    `http://${INSECURE_HOST}:${port()}`,
  );
  const local = `http://localhost:${port()}/login`;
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
