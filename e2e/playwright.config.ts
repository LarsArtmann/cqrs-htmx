import { execFileSync } from "node:child_process";
import { defineConfig, devices } from "@playwright/test";
import fs from "node:fs";
import path from "node:path";

// Absolute path to the repo's go.work. The webServers must resolve Go code
// against the WORKSPACE (local unreleased adminui/cqrs-htmx), but `go` only
// accepts an absolute GOWORK — and inside `nix develop` the devShell exports
// GOWORK=off, which would silently compile the servers against PUBLISHED
// module tags (observed 2026-09-21: the adminui pagination gate failed with
// 65 rows because the published adminui predates pagination).
const GOWORK = path.resolve(__dirname, "../go.work");

// WebKit zip-cache wrapper bypass (T28, hit live 2026-11-24). BOTH launch
// wrappers on a cached webkit tree REBUILD LD_LIBRARY_PATH for the browser
// child: the cache's pw_run.sh joins bundle-internal dirs ONLY (it never
// appends when exec'ing the zip bundle), and the zip's own top-level
// MiniBrowser is a shell wrapper that hard-overwrites
// (`export LD_LIBRARY_PATH="${MYDIR}/lib:${MYDIR}/sys/lib"`). Either way an
// E2E_WEBKIT_LIBS injection via launchOptions.env is clobbered before the
// real ELF (minibrowser-wpe/bin/MiniBrowser) loads — first launch died on
// libatk-1.0.so.0 with the lib forest already in LD_LIBRARY_PATH. Fix:
// detect the recognizable cache layout, exec the real ELF directly, and
// inject the bundle's own lib dirs alongside E2E_WEBKIT_LIBS plus the two
// WEBKIT_* vars the wrapper would have set (WEBKIT_EXEC_PATH for the
// WPEWebProcess/WPEGPUProcess/WPENetworkProcess helpers,
// WEBKIT_INJECTED_BUNDLE_PATH for the injected bundle).
const wkRaw = process.env.E2E_WEBKIT_PATH || "";
const wkBundle = (() => {
  if (!wkRaw) return "";
  for (const p of [path.dirname(wkRaw), wkRaw.replace(/\/pw_run\.sh$/, "")]) {
    const cand = path.join(p, "minibrowser-wpe");
    if (fs.existsSync(path.join(cand, "bin", "MiniBrowser"))) return cand;
  }
  return "";
})();
const wkExec = wkBundle ? path.join(wkBundle, "bin", "MiniBrowser") : wkRaw;

// The workspace toolchain floor (go.work's `go` directive), derived from the
// single source of truth so a floor bump (e.g. a stdlib security release)
// never leaves a stale literal here — the 2026-10-11 1.27.2 bump broke the
// suite exactly this way (pinned go1.27.1 < floor).
// A major.minor floor ("1.27") names no toolchain: go rejects "go1.27" as a
// language version, so only a full X.Y.Z is pinned (2026-11-28 red).
const goFloor = /^go (\S+)$/m.exec(fs.readFileSync(GOWORK, "utf8"))?.[1] ?? "";
const GOTOOLCHAIN = /^\d+\.\d+\.\d+$/.test(goFloor) ? `go${goFloor}` : undefined;

// Stale-port guard (plan T16 step 97; gotchas 59 and 72 — the stale-webServer
// trap): outside CI, `reuseExistingServer` silently reuses whatever already
// listens on a battery port — including a leaked server from an earlier run,
// so a local run can test YESTERDAY'S binary. At config load, run the kill
// ritual once (scripts/tools/e2e-kill-strays.sh) before any webServer starts
// or is reused: free ports → no-op; strays → killed by port; rc 1 (a port
// survives the sweep) and rc 3 (the live-battery etiquette refusal) fail the
// run LOUD instead of silently reusing. The rc-3 refusal gets a second look:
// this config loads INSIDE a running `playwright test` process, which is
// exactly what the script's `pgrep -f 'playwright test'` finds, so exit 3 is
// only fatal when a battery port is STILL occupied after the refusal (a
// foreign session's live battery, or a stray the etiquette stop declined to
// touch). CI is untouched: no script call there, and `reuseExistingServer`
// is already false so every server starts fresh or fails on its URL.
//
// Runner process ONLY (2026-12-06): Playwright loads this config once in the
// RUNNER and then AGAIN in every WORKER process, after the runner has
// already started the battery's own webServers. In a worker the ports are
// held by our own servers and the script's self-detection (its `pgrep -f
// 'playwright test'` finds the battery itself) always fires, so exit 3 plus
// occupied ports made the guard throw in every worker: the local chromium
// battery failed every test on its own servers (`26 failed, 128 did not run`).
// Playwright sets TEST_WORKER_INDEX in workers and leaves it unset in the
// runner, so the guard runs in the runner only.
const KILL_STRAYS = path.resolve(__dirname, "..", "scripts", "tools", "e2e-kill-strays.sh");
const BATTERY_PORTS = [18923, 18930, 18931, 18932, 18933, 18940, 18941];

// Battery ports holding a listener right now, via the same probe (ss) the
// kill script uses; null when ss is unavailable (nothing can be proven).
function occupiedBatteryPorts(): string[] | null {
  try {
    const listing = execFileSync("ss", ["-tlnH"], { encoding: "utf8" });
    return BATTERY_PORTS.filter((p) => new RegExp(`:${p}\\b`).test(listing)).map(String);
  } catch {
    return null;
  }
}

if (!process.env.CI && process.env.TEST_WORKER_INDEX === undefined) {
  const ritual =
    'the e2e/README.md ritual ("Sanctioned runs and the stale-server trap"): bash scripts/tools/e2e-kill-strays.sh';
  try {
    execFileSync("bash", [KILL_STRAYS], { stdio: "inherit" });
  } catch (err) {
    const status = (err as { status?: number | null }).status;
    if (status === 3) {
      const held = occupiedBatteryPorts();
      if (held === null || held.length > 0) {
        throw new Error(
          `stale-port guard: e2e-kill-strays.sh refused (exit 3) — a playwright battery appears LIVE${
            held && held.length > 0
              ? ` and battery port(s) ${held.join(", ")} still occupied`
              : " and the port probe failed (cannot prove the battery ports clear)"
          }; killing the servers under another session's battery corrupts its run. Coordinate with the other session first, then re-run with --force — see ${ritual}.`,
        );
      }
      console.error(
        "e2e stale-port guard: kill-strays refused (exit 3, self-detected battery) but all battery ports are clear — continuing.",
      );
    } else {
      throw new Error(
        `stale-port guard: e2e-kill-strays.sh exited ${status ?? "non-zero"} and battery port(s) may still be held — refusing to start against a possibly-stale server (battery ports: ${BATTERY_PORTS.join(
          " ",
        )}). Clear them by hand — see ${ritual}.`,
      );
    }
  }
}

/**
 * Playwright config for cqrs-htmx offline sync E2E tests.
 *
 * The webServer option auto-starts the Go test server (e2e/server/main.go)
 * before tests and stops it after. GOEXPERIMENT=jsonv2 is mandatory for
 * the cqrs-htmx module to build.
 *
 * Run: pnpm test — the LOCAL @playwright/test runner (node_modules/.bin).
 * NEVER `pnpm dlx playwright test`: the dlx'd standalone runner instance
 * skews against the locally installed @playwright/test and dies with
 * "Playwright Test did not expect test() to be called here" (2026-10-13).
 * One-command path with browser/toolchain handling: nix run .#e2e
 * Debug session (browser visible): pnpm run test:headed
 */
export default defineConfig({
  testDir: "./tests",
  fullyParallel: false, // SharedWorker + IndexedDB state is shared per origin
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: 1, // single-worker: offline/online toggles affect the whole context
  reporter: [["list"], ["html", { open: "never" }]],
  timeout: 60_000,
  expect: { timeout: 15_000 },

  use: {
    baseURL: "http://localhost:18923",
    // On NixOS, Playwright's downloaded Chromium cannot run (no FHS linker).
    // Use the system/Nix Chromium via E2E_BROWSER_PATH when set — scoped to
    // the chromium project below (a firefox executable would be ignored in
    // any case; keeping it here misled the 2026-11-08 M4 split).
    trace: "on-first-retry",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
  },

  projects: [
    {
      name: "chromium",
      use: {
        ...devices["Desktop Chrome"],
        launchOptions: {
          executablePath: process.env.E2E_BROWSER_PATH || undefined,
          // The Playwright-managed chromium (protocol-matched to this
          // driver) needs a nixpkgs lib forest on NixOS, scoped to THIS
          // engine's launches exactly like the firefox forest below.
          ...(process.env.E2E_BROWSER_LIBS
            ? {
                env: {
                  ...process.env,
                  LD_LIBRARY_PATH: [process.env.E2E_BROWSER_LIBS, process.env.LD_LIBRARY_PATH]
                    .filter(Boolean)
                    .join(":"),
                },
              }
            : {}),
        },
      },
    },
    // Cross-engine project (plan M4, 2026-11-08): present ONLY when a
    // firefox executable is provided (E2E_FIREFOX_PATH — the `nix run
    // .#e2e-firefox` wrapper supplies the Playwright build from the browser
    // cache plus its LD_LIBRARY_PATH forest; CI supplies the
    // registry-installed build). Absent env → absent project, so the
    // chromium-only entry points stay unchanged.
    ...(process.env.E2E_FIREFOX_PATH || process.env.E2E_FIREFOX
      ? [
          {
            name: "firefox",
            // Playwright WebAuthn needs the Chromium CDP virtual
            // authenticator — there is no Firefox equivalent.
            //
            // sync.spec.ts is scoped off firefox (2026-11-08, plan F18):
            // DETERMINISTICALLY divergent on BOTH firefox-1543 and -1555
            // (2 runs, same tests) — the SharedWorker's cache reset never
            // wipes (count stays 8 where chromium reaches 0) and the
            // interception-based offline tests fail per-build. Real
            // cross-engine divergence, not flake: tracked as its own
            // investigation row; re-include when the sync worker's firefox
            // semantics are understood and fixed.
            testIgnore: /loginpage-webauthn\.spec\.ts|sync\.spec\.ts/,
            use: {
              ...devices["Desktop Firefox"],
              launchOptions: {
                executablePath: process.env.E2E_FIREFOX_PATH || undefined,
                // The prebuilt firefox needs a nixpkgs lib forest on NixOS
                // (FHS expectations). Scoped to THIS engine's launches: a
                // runner-wide LD_LIBRARY_PATH poisons the chromium children
                // (their bundled nspr/nss resolution changes — hit live
                // 2026-11-08, chromium launch died on libnspr4.so).
                ...(process.env.E2E_FIREFOX_LIBS
                  ? {
                      env: {
                        ...process.env,
                        LD_LIBRARY_PATH: [process.env.E2E_FIREFOX_LIBS, process.env.LD_LIBRARY_PATH]
                          .filter(Boolean)
                          .join(":"),
                      },
                    }
                  : {}),
              },
            },
          },
        ]
      : []),
    // Cross-engine project (T28/F203+F204, 2026-11-24): present ONLY when a
    // webkit executable is provided (E2E_WEBKIT_PATH — locally the pinned-
    // driver webkit build from the browser cache plus its LD_LIBRARY_PATH
    // forest, provisioned ONLY via the repo's own installer, gotcha 66;
    // CI supplies the registry-installed build via E2E_WEBKIT=1). Absent
    // env → absent project, so the chromium-only entry points stay
    // unchanged. ADVISORY per kill point K-T28: this leg must never block —
    // the CI step runs with continue-on-error, and the per-project
    // testMatch scopes webkit to the admin smoke subset (the two most
    // stable admin specs + the CSRF refusal proof), not the full battery.
    ...(process.env.E2E_WEBKIT_PATH || process.env.E2E_WEBKIT
      ? [
          {
            name: "webkit",
            // WebKit has no CDP virtual authenticator (loginpage-webauthn
            // is chromium-only) and the SharedWorker offline-sync suite is
            // already firefox-scoped for real engine divergence — the
            // smoke subset is the stable admin files only. Per-project
            // testMatch keeps every other spec chromium/firefox-scoped.
            testMatch: [
              /admin-a11y\.spec\.ts/,
              /admin-tenant-access\.spec\.ts/,
              /admin-csrf\.spec\.ts/,
            ],
            use: {
              ...devices["Desktop Safari"],
              // Headed webkit on this dev X stack (xwayland-satellite)
              // cannot satisfy Emulation.setDeviceMetricsOverride ("Failed
              // to resize window" — hit live 2026-11-24), so viewport
              // emulation is OFF: the window renders at its own size. The
              // admin specs assert DOM facts, never pixels, so the viewport
              // is irrelevant to every assertion in the smoke subset.
              viewport: null,
              // null viewport forbids a deviceScaleFactor (Playwright
              // rejects the combination outright).
              deviceScaleFactor: undefined,
              launchOptions: {
                executablePath: wkExec || undefined,
                ...(wkBundle
                  ? {
                      // Zip-cache layout detected: exec the real ELF with
                      // the bundle env the wrappers would have set, and
                      // PREPEND E2E_WEBKIT_LIBS (the nixpkgs lib forest) so
                      // it wins over the bundle's own copies of the same
                      // sonames (see the wrapper-bypass note at the top).
                      env: {
                        ...process.env,
                        WEBKIT_EXEC_PATH: path.join(wkBundle, "bin"),
                        WEBKIT_INJECTED_BUNDLE_PATH: path.join(wkBundle, "lib"),
                        LD_LIBRARY_PATH: [
                          process.env.E2E_WEBKIT_LIBS,
                          path.join(wkBundle, "lib"),
                          path.join(wkBundle, "sys", "lib"),
                          process.env.LD_LIBRARY_PATH,
                        ]
                          .filter(Boolean)
                          .join(":"),
                      },
                    }
                  : {
                      // No recognizable cache layout (a bare ELF path, or
                      // CI's registry-resolved build): the plain per-launch
                      // lib-forest injection, scoped to THIS engine exactly
                      // like the firefox forest (a runner-wide
                      // LD_LIBRARY_PATH would poison the chromium children
                      // — gotcha: the 2026-11-08 libnspr4 poisoning).
                      ...(process.env.E2E_WEBKIT_LIBS
                        ? {
                            env: {
                              ...process.env,
                              LD_LIBRARY_PATH: [
                                process.env.E2E_WEBKIT_LIBS,
                                process.env.LD_LIBRARY_PATH,
                              ]
                                .filter(Boolean)
                                .join(":"),
                            },
                          }
                        : {}),
                    }),
              },
            },
          },
        ]
      : []),
  ],

  webServer: [
    {
      command: "go run .",
      cwd: "./server",
      url: "http://localhost:18923/health",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000, // first `go run` compiles; subsequent runs are fast
      env: {
        GOEXPERIMENT: "jsonv2",
        // e2e/server is a workspace member on the go.work floor; pin the
        // toolchain so the suite also runs outside the nix devShell.
        ...(GOTOOLCHAIN ? { GOTOOLCHAIN } : {}),
        // Pin workspace resolution explicitly; see the GOWORK note at the
        // top of this file.
        GOWORK,
      },
    },
    {
      // admin-demo for tests/admin-behavior.spec.ts (adminui behavior gate).
      // Needs the workspace toolchain pin: the demo rides the go.work floor
      // while the ambient go may be older with GOTOOLCHAIN=local.
      command: "go run .",
      cwd: "../examples/admin-demo",
      url: "http://localhost:18930/",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: {
        GOEXPERIMENT: "jsonv2",
        ...(GOTOOLCHAIN ? { GOTOOLCHAIN } : {}),
        // See the GOWORK note at the top of this file.
        GOWORK,
      },
    },
    {
      // datastar-demo for tests/datastar.spec.ts (DataStar adapter behavior
      // gate — added 2026-11-07 after the demo shipped dead-in-browser
      // through every gate). The SHIPPED demo is the artifact under test;
      // DATASTAR_DEMO_ADDR pins the e2e port (admin-demo pattern).
      command: "go run .",
      cwd: "../examples/datastar-demo",
      url: "http://localhost:18931/",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: {
        GOEXPERIMENT: "jsonv2",
        ...(GOTOOLCHAIN ? { GOTOOLCHAIN } : {}),
        // See the GOWORK note at the top of this file.
        GOWORK,
        DATASTAR_DEMO_ADDR: ":18931",
      },
    },
    {
      // examples/basic for tests/root-htmx.spec.ts (root HTMX helpers gate:
      // RenderPartialOrFull, OOBHTML, RenderIf, SSE-triggered refresh).
      // The SHIPPED example is the artifact under test; BASIC_DEMO_ADDR pins
      // the e2e port (admin-demo pattern).
      command: "go run .",
      cwd: "../examples/basic",
      url: "http://localhost:18932/",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: {
        GOEXPERIMENT: "jsonv2",
        ...(GOTOOLCHAIN ? { GOTOOLCHAIN } : {}),
        // See the GOWORK note at the top of this file.
        GOWORK,
        BASIC_DEMO_ADDR: ":18932",
      },
    },
    {
      // examples/setup-demo for tests/setup-bundle.spec.ts (the one-call
      // composition root's gate: session 401s, /health readiness, panels,
      // dual-transport broadcast hub). SETUP_DEMO_ADDR pins the e2e port
      // (admin-demo pattern).
      command: "go run .",
      cwd: "../examples/setup-demo",
      url: "http://localhost:18933/health",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: {
        GOEXPERIMENT: "jsonv2",
        ...(GOTOOLCHAIN ? { GOTOOLCHAIN } : {}),
        // See the GOWORK note at the top of this file.
        GOWORK,
        SETUP_DEMO_ADDR: ":18933",
      },
    },
  ],
});
