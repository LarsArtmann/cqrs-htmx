Fixed on master. The guard returns its input unchanged once the checks pass, so `/login?next=%2Fitems&page=2` and `/items#top` survive whole (`TestSanitizeRedirectURLKeepsQueryString`, `TestResponseRedirectKeepsQueryString`). `Response.Location` goes through the same guard now.

One behaviour change on purpose, the go-htmx rule: a target without a leading `/` is refused (`Redirect("login")` sets no redirect header, `SafeRedirectPath("items")` answers `/`). Pass `/login`.

Unreleased until the next root tag.
