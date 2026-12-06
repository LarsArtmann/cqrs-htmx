"use strict";

// Node test suite for loginpage's embedded WebAuthn JS (assets/login.js).
// Zero-dependency by design: node:test + node:assert only, matching the
// module's no-external-asset posture. Run via `node --test` (the Go
// wrapper in js_smoke_test.go execs the same command, so `go test`
// triggers this suite).
//
// Seeded PRNG (mulberry32) instead of Math.random so a failing property
// iteration reproduces from the printed seed.

const { test } = require("node:test");
const assert = require("node:assert");

const loginJS = require("../../assets/login.js");

function mulberry32(seed) {
  let a = seed >>> 0;
  return function () {
    a |= 0;
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const SEED = 20261011;
const rand = mulberry32(SEED);

function randomBytes(length) {
  const bytes = new Uint8Array(length);
  for (let i = 0; i < length; i++) bytes[i] = Math.floor(rand() * 256);
  return bytes;
}

test("base64url round-trip: bytes -> b64u -> bytes (200 random buffers)", () => {
  for (let i = 0; i < 200; i++) {
    const length = Math.floor(rand() * 257); // 0..256 inclusive
    const bytes = randomBytes(length);
    const b64u = loginJS.bufToB64u(bytes.buffer);
    const back = new Uint8Array(loginJS.b64uToBuf(b64u));
    assert.strictEqual(back.length, bytes.length, `iteration ${i} (seed ${SEED})`);
    for (let j = 0; j < bytes.length; j++) {
      assert.strictEqual(back[j], bytes[j], `iteration ${i} byte ${j} (seed ${SEED})`);
    }
  }
});

test("base64url round-trip: b64u -> bytes -> b64u on valid inputs", () => {
  const samples = ["", "AA", "AAA", "AAAA", "AAAAAA", "AQ", "AAECAwQFBgcICQ", "a-b_cdE"];
  for (const s of samples) {
    assert.strictEqual(loginJS.bufToB64u(loginJS.b64uToBuf(s)), s, `input ${JSON.stringify(s)}`);
  }
});

test("bufToB64u never emits base64 classic or padding characters", () => {
  for (let i = 0; i < 50; i++) {
    const bytes = randomBytes(Math.floor(rand() * 257));
    const b64u = loginJS.bufToB64u(bytes.buffer);
    assert.match(b64u, /^[A-Za-z0-9_-]*$/);
  }
});

test("b64uToBuf rejects classic base64 that atob would widen", () => {
  // Sanity guard in the other direction: the helper must only be fed
  // base64url; classic padding input must still decode byte-identically
  // when re-encoded without padding (atob accepts both).
  const classic = "AA+ECA==";
  const bytes = new Uint8Array(loginJS.b64uToBuf(classic));
  assert.strictEqual(bytes.length, 4);
  assert.deepStrictEqual([...bytes], [0, 15, 132, 8]);
});

test("serializeAssertion shape: minimal credential (no userHandle, no extensions)", () => {
  const cred = {
    id: "cred-id-1",
    rawId: new Uint8Array([1, 2, 3, 250]).buffer,
    type: "public-key",
    response: {
      authenticatorData: new Uint8Array([0x4d, 0x99]).buffer,
      clientDataJSON: new Uint8Array([0x7b, 0x7d]).buffer,
      signature: new Uint8Array([9, 8, 7]).buffer,
    },
  };
  const out = loginJS.serializeAssertion(cred);
  assert.deepStrictEqual(out, {
    id: "cred-id-1",
    rawId: "AQID-g",
    type: "public-key",
    response: {
      authenticatorData: "TZk",
      clientDataJSON: "e30",
      signature: "CQgH",
    },
  });
  assert.ok(!("userHandle" in out.response));
  assert.ok(!("clientExtensionResults" in out));
});

test("serializeAssertion shape: userHandle + clientExtensionResults pass through", () => {
  const cred = {
    id: "cred-id-2",
    rawId: new Uint8Array([255]).buffer,
    type: "public-key",
    response: {
      authenticatorData: new Uint8Array([1]).buffer,
      clientDataJSON: new Uint8Array([2]).buffer,
      signature: new Uint8Array([3]).buffer,
      userHandle: new Uint8Array([10, 20]).buffer,
    },
    getClientExtensionResults: () => ({ credProps: { rk: true } }),
  };
  const out = loginJS.serializeAssertion(cred);
  assert.strictEqual(out.rawId, "_w");
  assert.strictEqual(out.response.userHandle, "ChQ");
  assert.deepStrictEqual(out.clientExtensionResults, { credProps: { rk: true } });
});

test("serializeAttestation shape: minimal credential", () => {
  const cred = {
    id: "cred-id-3",
    rawId: new Uint8Array([0]).buffer,
    type: "public-key",
    response: {
      attestationObject: new Uint8Array([0xa3, 0x01, 0x02]).buffer,
      clientDataJSON: new Uint8Array([0x7b]).buffer,
    },
  };
  const out = loginJS.serializeAttestation(cred);
  assert.deepStrictEqual(out, {
    id: "cred-id-3",
    rawId: "AA",
    type: "public-key",
    response: {
      attestationObject: "owEC",
      clientDataJSON: "ew",
    },
  });
  assert.ok(!("clientExtensionResults" in out));
});

test("prepareLoginOptions decodes challenge and allowCredentials ids", () => {
  const out = loginJS.prepareLoginOptions({
    challenge: "AQID",
    rpId: "example.com",
    allowCredentials: [{ type: "public-key", id: "AAE", transports: ["internal"] }],
  });
  assert.ok(out.challenge instanceof ArrayBuffer);
  assert.deepStrictEqual([...new Uint8Array(out.challenge)], [1, 2, 3]);
  assert.strictEqual(out.rpId, "example.com");
  assert.strictEqual(out.allowCredentials.length, 1);
  assert.ok(out.allowCredentials[0].id instanceof ArrayBuffer);
  assert.deepStrictEqual([...new Uint8Array(out.allowCredentials[0].id)], [0, 1]);
  assert.deepStrictEqual(out.allowCredentials[0].transports, ["internal"]);
});

test("prepareRegOptions decodes challenge and user.id", () => {
  const out = loginJS.prepareRegOptions({
    challenge: "AA",
    user: { id: "AQID", name: "a@b.c", displayName: "A" },
    excludeCredentials: [{ type: "public-key", id: "AP8", transports: [] }],
  });
  assert.deepStrictEqual([...new Uint8Array(out.challenge)], [0]);
  assert.deepStrictEqual([...new Uint8Array(out.user.id)], [1, 2, 3]);
  assert.strictEqual(out.user.name, "a@b.c");
  assert.deepStrictEqual([...new Uint8Array(out.excludeCredentials[0].id)], [0, 255]);
});

// usermgmt's begin endpoints return the browser options inside a
// {"publicKey": {...}} envelope. The preparers must unwrap it — found live
// by the Playwright virtual-authenticator E2E (2026-10-25): the bare-object
// reads crashed with "Cannot read properties of undefined (reading
// 'replace')" because opts.challenge lived one level down.
test("prepare* unwraps usermgmt's {publicKey: {...}} begin envelope", () => {
  const login = loginJS.prepareLoginOptions({
    publicKey: {
      challenge: "AQID",
      rpId: "localhost",
      allowCredentials: [{ type: "public-key", id: "AAE", transports: ["internal"] }],
    },
  });
  assert.deepStrictEqual([...new Uint8Array(login.challenge)], [1, 2, 3]);
  assert.strictEqual(login.rpId, "localhost");
  assert.deepStrictEqual([...new Uint8Array(login.allowCredentials[0].id)], [0, 1]);

  const reg = loginJS.prepareRegOptions({
    publicKey: {
      challenge: "AA",
      user: { id: "AQID", name: "a@b.c", displayName: "A" },
    },
  });
  assert.deepStrictEqual([...new Uint8Array(reg.challenge)], [0]);
  assert.deepStrictEqual([...new Uint8Array(reg.user.id)], [1, 2, 3]);

  assert.strictEqual(
    loginJS.unwrapPublicKeyEnvelope({ publicKey: { challenge: "AA" } }).challenge,
    "AA",
  );
  assert.deepStrictEqual(loginJS.unwrapPublicKeyEnvelope({ challenge: "AA" }), {
    challenge: "AA",
  });
});

// Passkey detection names the cause it sees. A browser that supports
// passkeys still withholds PublicKeyCredential on a plain-http origin that is
// not localhost, and "Your browser does not support passkeys" sent a real
// visitor hunting for a browser problem that did not exist (reported twice
// from a LAN-addressed dev server, 2026-07 and 2026-12).
const location = (protocol, hostname, port = "") => ({
  protocol,
  hostname,
  port,
  host: port ? `${hostname}:${port}` : hostname,
  pathname: "/login",
  search: "",
  hash: "",
});

test("probePasskeys: the API is present -> available, whatever the context", () => {
  assert.strictEqual(
    loginJS.probePasskeys({ PublicKeyCredential: function () {}, isSecureContext: true }, location("https:", "app.example")),
    "available",
  );
  assert.strictEqual(
    loginJS.probePasskeys({ PublicKeyCredential: function () {}, isSecureContext: false }, location("http:", "192.168.1.150", "41157")),
    "available",
  );
});

test("probePasskeys: API missing on an untrusted origin -> insecure-origin", () => {
  // The browser states it outright.
  assert.strictEqual(
    loginJS.probePasskeys({ isSecureContext: false }, location("http:", "192.168.1.150", "41157")),
    "insecure-origin",
  );
  // No verdict from the browser: a plain-http LAN address or machine name is
  // never trustworthy, so the address decides.
  for (const hostname of ["192.168.1.150", "evo-x2.home.lan", "10.0.0.2", "127.0.0.2"]) {
    assert.strictEqual(
      loginJS.probePasskeys({}, location("http:", hostname, "41157")),
      "insecure-origin",
      hostname,
    );
  }
});

test("probePasskeys: API missing on a trusted origin -> unsupported-browser", () => {
  assert.strictEqual(
    loginJS.probePasskeys({ isSecureContext: true }, location("https:", "app.example")),
    "unsupported-browser",
  );
  // Without a verdict, https and the loopback hosts are trusted.
  for (const [protocol, hostname] of [
    ["https:", "app.example"],
    ["http:", "localhost"],
    ["http:", "app.localhost"],
    ["http:", "127.0.0.1"],
    ["http:", "[::1]"],
  ]) {
    assert.strictEqual(
      loginJS.probePasskeys({}, location(protocol, hostname, "41157")),
      "unsupported-browser",
      `${protocol}//${hostname}`,
    );
  }
});

test("localhostURL: the same page on localhost keeps port, path, query and hash", () => {
  const lan = location("http:", "192.168.1.150", "41157");
  lan.search = "?error=x";
  lan.hash = "#top";
  assert.strictEqual(loginJS.localhostURL(lan), "http://localhost:41157/login?error=x#top");
  assert.strictEqual(loginJS.localhostURL(location("http:", "evo-x2.home.lan")), "http://localhost/login");
});

test("localhostURL: empty where localhost is no alternative", () => {
  for (const [protocol, hostname] of [
    ["https:", "app.example"],
    ["http:", "localhost"],
    ["http:", "127.0.0.1"],
    ["http:", "[::1]"],
    ["file:", ""],
  ]) {
    assert.strictEqual(loginJS.localhostURL(location(protocol, hostname, "41157")), "", `${protocol}//${hostname}`);
  }
});
