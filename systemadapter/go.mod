//cqrs-lint:ignore(A018) adapter module: it wires usermgmt deciders/projections into system.New(); dispatch happens in the system, not here
module github.com/larsartmann/cqrs-htmx/systemadapter/v4

go 1.27

require (
	github.com/larsartmann/cqrs-htmx/identity-model/v4 v4.19.0
	github.com/larsartmann/cqrs-htmx/usermgmt/v4 v4.22.0
	github.com/larsartmann/go-cqrs-lite/catalog/v4 v4.16.1
	github.com/larsartmann/go-cqrs-lite/command/v4 v4.14.2
	github.com/larsartmann/go-cqrs-lite/deriver/v4 v4.5.0
	github.com/larsartmann/go-cqrs-lite/event/v4 v4.15.3
	github.com/larsartmann/go-cqrs-lite/id/v4 v4.7.6
	github.com/larsartmann/go-cqrs-lite/metaengine/bboltengine/v4 v4.3.3
	github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4 v4.6.3
	//cqrs-lint:ignore(V003) v4.0.1 IS the latest published tag; detector compares against the core module version — false positive
	github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4 v4.10.0
	github.com/larsartmann/go-cqrs-lite/metaengine/v4 v4.27.0
	github.com/larsartmann/go-cqrs-lite/projection/v4 v4.4.2
	github.com/larsartmann/go-cqrs-lite/projectionhost/v4 v4.7.2
	github.com/larsartmann/go-cqrs-lite/query/v4 v4.11.0
	github.com/larsartmann/go-cqrs-lite/record/v4 v4.6.2
	github.com/larsartmann/go-cqrs-lite/schema/v4 v4.7.2
	github.com/larsartmann/go-cqrs-lite/snapshot/v4 v4.7.0
	github.com/larsartmann/go-cqrs-lite/storage/memory/v4 v4.6.2
	github.com/larsartmann/go-cqrs-lite/system/v4 v4.20.0
	github.com/larsartmann/go-cqrs-lite/systemcatalog/v4 v4.1.0
	github.com/larsartmann/go-cqrs-lite/systemscenario/v4 v4.3.1
	github.com/larsartmann/go-error-family v0.12.0
)

require (
	github.com/ThreeDotsLabs/watermill v1.5.3 // indirect
	github.com/bits-and-blooms/bitset v1.29.0 // indirect
	github.com/bmatcuk/doublestar/v4 v4.10.4 // indirect
	github.com/casbin/casbin/v3 v3.11.0 // indirect
	github.com/casbin/govaluate v1.10.0 // indirect
	github.com/cenkalti/backoff/v5 v5.0.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/failsafe-go/failsafe-go v0.9.8 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/gkampitakis/ciinfo v0.3.4 // indirect
	github.com/gkampitakis/go-snaps v0.5.25 // indirect
	github.com/go-faster/errors v0.8.0 // indirect
	github.com/go-faster/jx v1.2.0 // indirect
	github.com/go-faster/yaml v0.4.6 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-playground/form/v4 v4.5.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/gofrs/flock v0.13.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/justinas/nosurf v1.2.0 // indirect
	github.com/knadh/koanf/maps v0.1.3 // indirect
	github.com/knadh/koanf/parsers/yaml v1.1.1 // indirect
	github.com/knadh/koanf/providers/env v1.1.0 // indirect
	github.com/knadh/koanf/providers/file v1.2.1 // indirect
	github.com/knadh/koanf/v2 v2.4.1 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/larsartmann/cqrs-htmx/v4 v4.20.0 // indirect
	github.com/larsartmann/go-atomic-write v0.7.0 // indirect
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	github.com/larsartmann/go-codec v0.3.4 // indirect
	//cqrs-lint:ignore(V006) go-cqrs-lite releases per-module version trains, not lockstep tags (indirect pin resolved by MVS; root go.mod carries the same suppression)
	github.com/larsartmann/go-cqrs-lite/claiming/v4 v4.0.2 // indirect
	//cqrs-lint:ignore(V006) v4.0.0 IS the latest published tag for commandlifecycle/projections; per-module release cadences differ
	github.com/larsartmann/go-cqrs-lite/commandlifecycle/projections/v4 v4.2.3 // indirect
	github.com/larsartmann/go-cqrs-lite/commandlifecycle/v4 v4.3.2 // indirect
	github.com/larsartmann/go-cqrs-lite/decider/v4 v4.8.1 // indirect
	github.com/larsartmann/go-cqrs-lite/dedup/v4 v4.3.0 // indirect
	github.com/larsartmann/go-cqrs-lite/dispatcher/v4 v4.5.2 // indirect
	github.com/larsartmann/go-cqrs-lite/kv/v4 v4.4.1 // indirect
	github.com/larsartmann/go-cqrs-lite/listing/v4 v4.4.4 // indirect
	github.com/larsartmann/go-cqrs-lite/metadata/v4 v4.7.3 // indirect
	github.com/larsartmann/go-cqrs-lite/middleware/v4 v4.7.2 // indirect
	github.com/larsartmann/go-cqrs-lite/otel/v4 v4.5.5 // indirect
	github.com/larsartmann/go-cqrs-lite/scheduling/v4 v4.7.0 // indirect
	github.com/larsartmann/go-cqrs-lite/search/v4 v4.0.0 // indirect
	github.com/larsartmann/go-cqrs-lite/stack/v4 v4.5.2 // indirect
	github.com/larsartmann/go-cqrs-lite/storage/v4 v4.11.2 // indirect
	github.com/larsartmann/go-cqrs-lite/watermill/v4 v4.7.0 // indirect
	github.com/larsartmann/go-etag/entitytag v0.7.0 // indirect
	github.com/larsartmann/go-etag/server v0.7.0 // indirect
	github.com/larsartmann/go-flightrecorder v0.2.2 // indirect
	github.com/larsartmann/go-idempotency v0.6.0 // indirect
	github.com/larsartmann/go-retry v0.9.0 // indirect
	github.com/larsartmann/go-sqlitestore v0.1.2 // indirect
	github.com/larsartmann/go-sse v0.7.0 // indirect
	github.com/larsartmann/go-sse/sseparse v0.2.1 // indirect
	github.com/larsartmann/httputil v1.9.1 // indirect
	github.com/larsartmann/httputil/server_timing v1.0.3 // indirect
	github.com/lithammer/shortuuid/v3 v3.0.7 // indirect
	github.com/maruel/natural v1.3.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/maypok86/otter/v2 v2.4.0 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/oklog/ulid v1.3.1 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/sergi/go-diff v1.4.0 // indirect
	github.com/sony/gobreaker v1.0.0 // indirect
	github.com/tidwall/gjson v1.20.0 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.2.2 // indirect
	github.com/tidwall/sjson v1.2.6 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.etcd.io/bbolt v1.5.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/exporters/stdout/stdouttrace v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
)
