Fixed on master. `sanitizeRedirectURL` now applies the go-htmx `SafeRedirectPath` rule instead of its own: a leading `/` that is not `//`, no backslash anywhere, no scheme, host or opaque part, no root escape. `/\evil.example` and `/foo\bar` answer `("", false)`, `/items/42` still passes.

Pinned by `TestSanitizeRedirectURLRejectsBackslash` and `TestSanitizeRedirectURLMatchesGoHtmx` (23 inputs against the real go-htmx function).

Unreleased until the next root tag.
