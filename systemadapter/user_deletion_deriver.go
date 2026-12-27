package systemadapter

import (
	"context"
	"log/slog"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/deriver/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// subscribeUserDeletionDeriver wires the UserDeleted → RemoveMember
// cascade as a bus deriver (ADR-0154): when a user is deleted, one
// RemoveMember command is derived per membership the actor holds so
// membership read models retire alongside the user — the same cleanup the
// legacy usermgmt.Service performs best-effort in
// removeMembershipsForUserBestEffort, promoted into the event flow so
// journal-asserting specs can pin it (ThenCommands + Await).
//
// Same shape and same wiring contract as the tenant-deletion cascade: a
// synchronous deriver on sys.Bus() deadlocks, so derived dispatches leave
// the handler goroutine via WithAsyncDispatch; per-membership failures
// log and continue (the user is already deleted, best-effort parity with
// the legacy loop).
func subscribeUserDeletionDeriver(sys *system.System) {
	dispatcher := sys.CommandDispatcher()

	cascade := deriver.Deriver(func(ctx context.Context, evt event.Event) ([]command.Command, error) {
		awaitProjectionsCaughtUp(ctx, sys, evt)

		userID := evt.StreamID().Get()

		memberships, err := FindMembershipsByActor(ctx, sys, userID)
		if err != nil {
			return nil, errorfamily.Wrapf(err, errorfamily.Infrastructure,
				"systemadapter.cascade.list_memberships_by_actor",
				"user-deletion cascade: list memberships for user %s", userID)
		}

		commands := make([]command.Command, 0, len(memberships))

		for _, membership := range memberships {
			kind, err := identitymodel.ActorKindFromString(membership.ActorKind)
			if err != nil {
				return nil, errorfamily.Wrapf(err, errorfamily.Corruption,
					"systemadapter.cascade.actor_kind",
					"user-deletion cascade: membership %q: unknown actor kind", membership.ID)
			}

			commands = append(commands, identitymodel.NewRemoveMemberCmd(
				identitymodel.NewActorID(kind, membership.ActorID),
				identitymodel.NewTenantID(membership.TenantID)))
		}

		return commands, nil
	})

	handler := cascade.AsHandler(dispatcher,
		deriver.WithAsyncDispatch(func(evt event.Event, cmd command.Command, err error) {
			slog.Default().Warn("systemadapter: derived RemoveMember dispatch failed on user deletion",
				"user_id", evt.StreamID().String(),
				"command", cmd.Type(),
				"error", err)
		}))

	//cqrs-lint:ignore(C027) deliberate bus.Subscribe cascade bridge (ADR-0051 declarative path) — the deriver dispatches commands; projectionhost runs projections: disjoint consumers, no double-processing
	if err := sys.Bus().Subscribe(identitymodel.EventUserDeleted, handler); err != nil {
		//cqrs-lint:ignore(C009) init-time subscription failure is a fatal config error (must-style)
		panic("systemadapter: subscribe UserDeleted cascade: " + err.Error())
	}
}
