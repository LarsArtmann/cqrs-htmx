Fixed on master. `htmx.LoadScopeFor` is in, a verbatim port of go-htmx's (parity-pinned by `TestLoadScopeForMatchesGoHtmx`): `ScopePage` for a boosted navigation and a history restore, `ScopeFragment` otherwise. `RenderPartialOrFull`, `RenderPartialOrFullFunc`, `RenderTemplComponent` and the `Views` seam decide by it; `htmx.RenderPartial` is unchanged, so no caller breaks.

A boosted case per helper is in `partial_test.go`. The admin panel's page handlers follow the same rule locally (`adminui/render.go`, `wantsFragment`), because the panel pins root v4.19.1. `dashboardui` needs no change: it answers a boosted navigation with the `#main-content` fragment on purpose, its wrapper pins `hx-select` to that id.

```
go test . ./htmx/ -count=1
ok  	github.com/larsartmann/cqrs-htmx/v4	24.847s
ok  	github.com/larsartmann/cqrs-htmx/v4/htmx	0.011s
```

Unreleased until the next root tag.
