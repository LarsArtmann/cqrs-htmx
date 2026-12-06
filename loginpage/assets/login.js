(function () {
  "use strict";

  var config =
    typeof document !== "undefined"
      ? JSON.parse(document.getElementById("loginpage-config").textContent)
      : null;

  // ── Base64URL helpers ────────────────────────────────────────────
  function b64uToBuf(b64u) {
    var b64 = b64u.replace(/-/g, "+").replace(/_/g, "/");
    var pad = b64.length % 4;
    if (pad) b64 += "=".repeat(4 - pad);
    var bin = atob(b64);
    var bytes = new Uint8Array(bin.length);
    for (var i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    return bytes.buffer;
  }

  function bufToB64u(buf) {
    var bytes = new Uint8Array(buf);
    var bin = "";
    for (var i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
    return btoa(bin).replace(/\+/g, "-").replace(/\//g, "_").replace(/=/g, "");
  }

  // ── CSRF ────────────────────────────────────────────────────────
  function csrfToken() {
    var meta = document.querySelector('meta[name="csrf-token"]');
    return meta ? meta.getAttribute("content") : "";
  }

  function post(url, body) {
    return fetch(url, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-CSRF-Token": csrfToken(),
      },
      body: typeof body === "string" ? body : JSON.stringify(body),
      credentials: "same-origin",
    });
  }

  async function postJSON(url, body) {
    var resp = await post(url, body);
    if (!resp.ok) throw await apiError(resp);
    return resp.json();
  }

  async function postRaw(url, body) {
    var resp = await post(url, body);
    if (!resp.ok) throw await apiError(resp);
    return resp;
  }

  async function apiError(resp) {
    var msg = "Request failed (" + resp.status + ")";
    try {
      var data = await resp.json();
      msg = data.error || data.detail || data.title || data.message || msg;
    } catch (_) {}
    var err = new Error(msg);
    err.status = resp.status;
    return err;
  }

  // ── WebAuthn option preparation ─────────────────────────────────
  // usermgmt's begin endpoints return the browser options wrapped in a
  // {"publicKey": {...}} envelope (the WebAuthn API's own parameter shape,
  // pinned by usermgmt's stub and provider tests). Both preparers unwrap
  // that envelope first, so a bare options object keeps working too.
  function unwrapPublicKeyEnvelope(opts) {
    if (opts && opts.publicKey && typeof opts.publicKey === "object") {
      return opts.publicKey;
    }
    return opts;
  }

  function prepareLoginOptions(opts) {
    var src = unwrapPublicKeyEnvelope(opts);
    var p = Object.assign({}, src);
    p.challenge = b64uToBuf(src.challenge);
    if (src.allowCredentials) {
      p.allowCredentials = src.allowCredentials.map(function (c) {
        return { type: c.type, id: b64uToBuf(c.id), transports: c.transports };
      });
    }
    return p;
  }

  function prepareRegOptions(opts) {
    var src = unwrapPublicKeyEnvelope(opts);
    var p = Object.assign({}, src);
    p.challenge = b64uToBuf(src.challenge);
    if (src.user) {
      p.user = Object.assign({}, src.user, { id: b64uToBuf(src.user.id) });
    }
    if (src.excludeCredentials) {
      p.excludeCredentials = src.excludeCredentials.map(function (c) {
        return { type: c.type, id: b64uToBuf(c.id), transports: c.transports };
      });
    }
    return p;
  }

  // ── Credential serialization ────────────────────────────────────
  function serializeAssertion(cred) {
    var r = cred.response;
    var out = {
      id: cred.id,
      rawId: bufToB64u(cred.rawId),
      type: cred.type,
      response: {
        authenticatorData: bufToB64u(r.authenticatorData),
        clientDataJSON: bufToB64u(r.clientDataJSON),
        signature: bufToB64u(r.signature),
      },
    };
    if (r.userHandle) out.response.userHandle = bufToB64u(r.userHandle);
    if (cred.getClientExtensionResults)
      out.clientExtensionResults = cred.getClientExtensionResults();
    return out;
  }

  function serializeAttestation(cred) {
    var r = cred.response;
    var out = {
      id: cred.id,
      rawId: bufToB64u(cred.rawId),
      type: cred.type,
      response: {
        attestationObject: bufToB64u(r.attestationObject),
        clientDataJSON: bufToB64u(r.clientDataJSON),
      },
    };
    if (cred.getClientExtensionResults)
      out.clientExtensionResults = cred.getClientExtensionResults();
    return out;
  }

  // ── Friendly error messages ─────────────────────────────────────
  function friendlyError(err) {
    if (err.name === "NotAllowedError") return "Passkey prompt was cancelled or timed out.";
    if (err.name === "SecurityError") return "This domain is not authorized for passkeys.";
    if (err.name === "AbortError") return "Operation was aborted.";
    return err.message || "An unexpected error occurred.";
  }

  function isWebAuthnError(err) {
    return (
      err.name === "NotAllowedError" || err.name === "SecurityError" || err.name === "AbortError"
    );
  }

  // ── UI helpers ──────────────────────────────────────────────────
  // The loading spinner is server-rendered inside each submit button (the
  // library's feedback.Spinner behind an lp-spinner hook) and starts
  // hidden — setLoading only toggles visibility, so the JS injects no
  // markup at runtime.

  function showError(msg) {
    var el = document.getElementById("lp-error");
    if (el) {
      el.textContent = msg;
      el.classList.remove("hidden");
    }
  }

  function hideError() {
    var el = document.getElementById("lp-error");
    if (el) el.classList.add("hidden");
  }

  function setLoading(btnId, loading) {
    var btn = document.getElementById(btnId);
    if (!btn) return;
    btn.disabled = loading;
    var spinner = btn.querySelector(".lp-spinner");
    if (spinner) spinner.classList.toggle("hidden", !loading);
  }

  function showSection(id) {
    var sections = document.querySelectorAll(".lp-section");
    for (var i = 0; i < sections.length; i++) {
      sections[i].classList.toggle("hidden", sections[i].id !== id);
    }
  }

  function reveal(id) {
    var el = document.getElementById(id);
    if (el) el.classList.remove("hidden");
  }

  // ── Passkey availability ────────────────────────────────────────
  // Passkeys work in exactly one case: the browser exposes
  // PublicKeyCredential. Every browser withholds that API on an origin it
  // does not trust, so "API missing" has two unrelated causes and the page
  // must name the one it sees instead of blaming the browser:
  //   insecure-origin      plain http on a host other than localhost (a LAN
  //                        IP, a machine name): WebAuthn is a secure-context
  //                        API, so this is an address problem
  //   unsupported-browser  a trusted origin without the API: an engine too
  //                        old for WebAuthn, or the API switched off by policy
  var PASSKEYS_AVAILABLE = "available";
  var PASSKEYS_INSECURE_ORIGIN = "insecure-origin";
  var PASSKEYS_UNSUPPORTED_BROWSER = "unsupported-browser";

  function probePasskeys(win, loc) {
    if (typeof win.PublicKeyCredential !== "undefined") return PASSKEYS_AVAILABLE;
    if (win.isSecureContext === true) return PASSKEYS_UNSUPPORTED_BROWSER;
    // Without an explicit verdict from the browser (engines older than the
    // property, which predate WebAuthn too) the address decides: plain http
    // on anything but a loopback host is never a trustworthy origin.
    if (
      win.isSecureContext === false ||
      (win.isSecureContext !== true && loc.protocol === "http:" && !isLocalHostname(loc.hostname))
    ) {
      return PASSKEYS_INSECURE_ORIGIN;
    }
    return PASSKEYS_UNSUPPORTED_BROWSER;
  }

  // isLocalHostname reports the hosts every browser treats as trustworthy
  // without TLS.
  function isLocalHostname(hostname) {
    return (
      hostname === "localhost" ||
      hostname.endsWith(".localhost") ||
      hostname === "127.0.0.1" ||
      hostname === "[::1]"
    );
  }

  // localhostURL is this page's address on localhost, the one host that
  // enables passkeys over plain http. Empty when the page is not on plain
  // http or already uses a loopback host, where the suggestion is no help.
  function localhostURL(loc) {
    if (loc.protocol !== "http:" || isLocalHostname(loc.hostname)) return "";
    return (
      "http://localhost" +
      (loc.port ? ":" + loc.port : "") +
      loc.pathname +
      loc.search +
      loc.hash
    );
  }

  // showPasskeysUnavailable replaces the passkey forms (neither works
  // without the API) with the notice for the cause the probe named. Text
  // and the link target are set through textContent/href only, so the
  // address can never become markup.
  function showPasskeysUnavailable(state) {
    // The notices live in the login section; a RegisterFirst page starts
    // on the register section, whose form is just as unusable.
    showSection("lp-login-section");
    var form = document.getElementById("lp-login-form");
    if (form) form.classList.add("hidden");
    var prompt = document.getElementById("lp-register-prompt");
    if (prompt) prompt.classList.add("hidden");
    if (state === PASSKEYS_UNSUPPORTED_BROWSER) {
      reveal("lp-no-webauthn");
      return;
    }
    var address = document.getElementById("lp-insecure-address");
    if (address) address.textContent = location.protocol + "//" + location.host;
    var local = localhostURL(location);
    if (local) {
      var link = document.getElementById("lp-localhost-link");
      if (link) {
        link.href = local;
        link.textContent = local;
      }
      reveal("lp-localhost-hint");
    } else {
      reveal("lp-https-hint");
    }
    reveal("lp-insecure-origin");
  }

  // ── Login flow ──────────────────────────────────────────────────
  async function doLogin(email) {
    hideError();
    setLoading("lp-login-btn", true);
    try {
      // 1. Begin login
      var begin = await postJSON(config.endpoints.loginBegin, { email: email });

      // 2. Browser prompt
      var cred = await navigator.credentials.get({
        publicKey: prepareLoginOptions(begin.options),
      });

      // 3. Finish login
      var finishUrl =
        config.endpoints.loginFinish + "?user_id=" + encodeURIComponent(begin.session_key);
      await postRaw(finishUrl, JSON.stringify(serializeAssertion(cred)));

      // 4. Redirect on success
      window.location.href = config.redirect;
    } catch (err) {
      showError(isWebAuthnError(err) ? friendlyError(err) : err.message);
    } finally {
      setLoading("lp-login-btn", false);
    }
  }

  // ── Registration flow ───────────────────────────────────────────
  async function doRegister(email, displayName) {
    hideError();
    setLoading("lp-register-btn", true);
    try {
      // 1. Register user (server auto-generates the ID)
      var regResp = await postJSON(config.endpoints.register, {
        email: email,
        display_name: displayName,
      });

      // 2. Begin WebAuthn registration (using server-assigned user ID)
      var begin = await postJSON(config.endpoints.registerBegin, {
        user_id: regResp.user.id,
      });

      // 3. Browser prompt
      var cred = await navigator.credentials.create({
        publicKey: prepareRegOptions(begin.options),
      });

      // 4. Finish registration
      var finishUrl =
        config.endpoints.registerFinish +
        "?user_id=" +
        encodeURIComponent(regResp.user.id) +
        "&credential_name=" +
        encodeURIComponent(config.credentialName || "Passkey");
      await postRaw(finishUrl, JSON.stringify(serializeAttestation(cred)));

      // 5. Redirect on success
      window.location.href = config.redirect;
    } catch (err) {
      showError(isWebAuthnError(err) ? friendlyError(err) : err.message);
    } finally {
      setLoading("lp-register-btn", false);
    }
  }

  // ── Event wiring ────────────────────────────────────────────────
  // Skipped under the Node test harness (no DOM); the pure helpers above
  // remain exported for tests.
  if (typeof document !== "undefined") {
    document.addEventListener("DOMContentLoaded", function () {
      var passkeys = probePasskeys(window, location);
      if (passkeys !== PASSKEYS_AVAILABLE) showPasskeysUnavailable(passkeys);

      var loginForm = document.getElementById("lp-login-form");
      if (loginForm) {
        loginForm.addEventListener("submit", function (e) {
          e.preventDefault();
          var email = document.getElementById("lp-email").value.trim();
          if (!email) {
            showError("Please enter your email address.");
            return;
          }
          doLogin(email);
        });
      }

      var regForm = document.getElementById("lp-register-form");
      if (regForm) {
        regForm.addEventListener("submit", function (e) {
          e.preventDefault();
          var email = document.getElementById("lp-reg-email").value.trim();
          var name = document.getElementById("lp-reg-name").value.trim();
          if (!email) {
            showError("Please enter your email address.");
            return;
          }
          doRegister(email, name);
        });
      }

      var showReg = document.getElementById("lp-show-register");
      if (showReg) {
        showReg.addEventListener("click", function (e) {
          e.preventDefault();
          showSection("lp-register-section");
          hideError();
        });
      }

      var showLogin = document.getElementById("lp-show-login");
      if (showLogin) {
        showLogin.addEventListener("click", function (e) {
          e.preventDefault();
          showSection("lp-login-section");
          hideError();
        });
      }
    });
  }

  // Node test-harness export (module is undefined in browsers, so this
  // block is inert when the file is served to a page).
  if (typeof module !== "undefined" && module.exports) {
    module.exports = {
      b64uToBuf: b64uToBuf,
      bufToB64u: bufToB64u,
      unwrapPublicKeyEnvelope: unwrapPublicKeyEnvelope,
      prepareLoginOptions: prepareLoginOptions,
      prepareRegOptions: prepareRegOptions,
      serializeAssertion: serializeAssertion,
      serializeAttestation: serializeAttestation,
      friendlyError: friendlyError,
      isWebAuthnError: isWebAuthnError,
      probePasskeys: probePasskeys,
      isLocalHostname: isLocalHostname,
      localhostURL: localhostURL,
    };
  }
})();
