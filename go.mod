//cqrs-lint:ignore(E003) identity-model is intentionally a cohesive pure-domain package (IDs, events, commands, fold); splitting would break usermgmt's alias/re-export architecture
module github.com/larsartmann/cqrs-htmx/v4

go 1.27

require (
	github.com/a-h/templ v0.3.1100
	github.com/casbin/casbin/v3 v3.11.0
	github.com/go-playground/form/v4 v4.5.1
	github.com/larsartmann/go-codec v0.3.4
	//cqrs-lint:ignore(V006) go-cqrs-lite releases per-module version trains, not lockstep tags (record/v4 trails event/command; detector compares one module's max — cqrs-lint 4.8.1 anchors the finding on the block's first family require)
	github.com/larsartmann/go-cqrs-lite/command/v4 v4.14.2
	github.com/larsartmann/go-cqrs-lite/dedup/v4 v4.3.0
	github.com/larsartmann/go-cqrs-lite/event/v4 v4.15.3
	github.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6
	github.com/larsartmann/go-cqrs-lite/query/v4 v4.11.0
	github.com/larsartmann/go-cqrs-lite/search/v4 v4.0.0
	github.com/larsartmann/go-cqrs-lite/storage/memory/v4 v4.6.2
	github.com/larsartmann/go-error-family v0.12.0
	github.com/larsartmann/go-etag/server v0.6.2
	github.com/larsartmann/go-htmx v0.1.0
	github.com/larsartmann/go-idempotency v0.6.0
	github.com/larsartmann/go-sse v0.7.0
	github.com/larsartmann/go-sse/ssetest v0.5.0
	github.com/larsartmann/httputil v1.9.1
	github.com/larsartmann/httputil/server_timing v1.0.3
	github.com/oklog/ulid/v2 v2.1.2
	github.com/onsi/ginkgo/v2 v2.34.0
	github.com/onsi/gomega v1.44.0
)

require (
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/bmatcuk/doublestar/v4 v4.10.4 // indirect
	github.com/casbin/govaluate v1.10.0 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261105003125-4bf881d7fb0b // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/justinas/nosurf v1.2.0 // indirect
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	//cqrs-lint:ignore(V006) go-cqrs-lite releases per-module version trains, not lockstep tags (dispatcher/v4 trails; cqrs-lint >=4.11 anchors the finding here, 4.8.x anchored at the block head — both suppressions kept)
	github.com/larsartmann/go-cqrs-lite/dispatcher/v4 v4.5.2 // indirect
	github.com/larsartmann/go-cqrs-lite/metadata/v4 v4.7.3 // indirect
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2 // indirect
	github.com/larsartmann/go-cqrs-lite/snapshot/v4 v4.7.0 // indirect
	github.com/larsartmann/go-etag/entitytag v0.6.2 // indirect
	github.com/larsartmann/go-htmx/static v0.1.0 // indirect
	github.com/larsartmann/go-sse/sseparse v0.2.1 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.52.0 // indirect
)
