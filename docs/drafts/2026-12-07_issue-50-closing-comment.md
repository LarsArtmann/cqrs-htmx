Fixed on master. `adminui.Config.Layout` is a `LayoutFunc func(meta PageMeta, content templ.Component) templ.Component`, the shape `dashboardui` ships. `PageMeta` carries `Nav []NavLink`, the absolute `CSSURLs` and `ScriptURLs`, and `Head`/`Foot` with the payloads the panel needs in the document. Nil keeps the panel document, so the zero value changes nothing.

`layout.templ` dispatches to the hook itself, so all 14 `@Layout` call sites are routed and none was touched. HTMX partials never reach the hook, a boosted navigation gets the full page. Tests: `TestLayoutHook_*` in `adminui/layoutfunc_test.go`. README: "Rendering inside your own page".

```
go test ./adminui/ -count=1
ok  	github.com/larsartmann/cqrs-htmx/adminui/v4	10.483s
```

Unreleased until the next adminui tag.
