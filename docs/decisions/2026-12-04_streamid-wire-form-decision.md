# N5 streamId form — decision record (2026-12-04)

**Adjudication: (b) the forms DIFFER — the SSE envelope was on the display form while sync-pull was on the identity form; fixed.**

## The two forms (pinned id v4.7.6, local replace `/home/lars/projects/go-cqrs-lite/id/v4`)

`StreamID = cbid.ID[StreamMarker, string]`; `StreamMarker` implements `BrandNamer` (`Name() = "StreamMarker"`),
so branded-id's `String()` returns `"Brand:value"` while `Get()` returns the bare value (go-branded-id/id.go:61,181).
Evidence program `/tmp/cqrs-plan/n5/` (`GOWORK=off GOEXPERIMENT=jsonv2 go run .`):

```
NewStreamID:        String()="StreamMarker:01M8ZAPCZNFN7MY3RAHC000001" len=39
NewStreamID:        Get()="01M8ZAPCZNFN7MY3RAHC000001" len=26
NewStreamID:        equal=false
ParseStreamID:      String()="StreamMarker:01JDYQ7Z8M3WJ4VKD3T3Y9XQZC" len=39
ParseStreamID:      Get()="01JDYQ7Z8M3WJ4VKD3T3Y9XQZC" len=26
ParseStreamID:      equal=false
round-trip:         ParseStreamID(sParsed.String()) == sParsed: true
```

(`ParseStreamID` strips a leading `StreamMarker:` prefix, so the display form round-trips — which is why clients
echoing cursors back never noticed. `EventID` has no `Name()`, so `evt.ID().String()` is bare and unaffected.)

## What a client can rely on

Every wire `streamId` is the IDENTITY form: the bare value `.Get()` — bare ULID, bare SHA-256, or any bare
ParseStreamID string, prefix never present. Red-proof: the program prints `equal=false` for both constructors,
so an envelope emitting `.String()` fails a `.Get()` assertion (the pin would have caught the drift had it existed).

## Changed (root)

- `transport/event_sse.go:41` envelope `StreamID: evt.StreamID().Get()` (was `.String()`; stale C044 suppression removed — no `.String()` remains on the line).
- `dashboardui/export.go` events/commands CSV+JSON exports (117, 134, 161, 182): `.Get()`.
- `transport/event_sse_test.go` golden + payload pins `aggID.Get()`; new pin `TestDomainEventToSSE_StreamIDIdentityForm` builds via `id.NewStreamID()` and asserts envelope `StreamID == evt.StreamID().Get()`.
- `transport/journalsse_test.go`: NO change — it pins no streamId wire value (its `.String()` sites are EventID/cursors, which are bare).

## Classification of remaining non-test `StreamID().String()`

- `systemadapter/tenant_deletion_deriver.go:75` — slog.Warn kv → LOG, stays String.
- `examples/catalog-demo/ordersaga/ordersaga.go:203` — slog.Warn kv → LOG, stays String.
- `datastar/event_bridge.go:25` — doc comment, not code.
- `examples/basic/main.go:182` — demo broadcast payload (`itemCreated` SSE) → WIRE in an example; out of edit scope, follow-up.
- `e2e/server/dashboard.go:114` — DLQ seed `StreamID` (display surface in the e2e demo) → display/seed; out of edit scope, follow-up.

## Follow-up rule

Every wire carrying `streamId` (SSE envelope, sync-pull, exports) carries the identity form `.Get()`;
`.String()` is for logs and display only. If the id module ever changes the identity form, root switches all
wires in one change with an ADR. The `check-streamid-identity.sh` guard now reads 5 display sites (all pinned
log/display); guard + self-test green after this change.
