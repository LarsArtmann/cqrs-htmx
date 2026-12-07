package usermgmt

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// TestService_MergeUsers_ExternalAccountConflictNamesBothRows pins issue
// #46's external-account clause for [Service.MergeUsers]: a loser's external
// account (provider + subject) that another live user — neither the survivor
// nor the loser — already holds is a genuine conflict. The merge answers a
// typed conflict that names BOTH rows, the external account and the user
// holding it (next to the loser whose adoption would steal it), and nothing
// is merged: the loser is still a live user afterwards.
func TestService_MergeUsers_ExternalAccountConflictNamesBothRows(t *testing.T) {
	svc := setupTestService(t)
	ctx := context.Background()

	const (
		provider      = "google"
		subject       = "shared-with-holder"
		survivorEmail = "conflict.survivor@example.com"
		loserEmail    = "conflict.loser@example.com"
		holderEmail   = "conflict.holder@example.com"
	)
	survivor := registerMergeTestUser(t, svc, 0, survivorEmail)
	loser := registerMergeTestUser(t, svc, 1, loserEmail)
	holder := registerMergeTestUser(t, svc, 2, holderEmail)
	loserID, holderID := loser.Get().String(), holder.Get().String()

	// The holder links FIRST so the read model's keep-first index resolves the
	// account to the holder. The loser's own link is allowed (the decider only
	// checks the linking user's own accounts), so adopting it for the survivor
	// would steal the holder's index entry — the genuine conflict.
	linkMergeTestAccount(t, svc, holder, provider, subject)
	linkMergeTestAccount(t, svc, loser, provider, subject)

	const code = "usermgmt.merge_users.external_account_conflict"
	err := svc.MergeUsers(ctx, survivor, []UserID{loser}, "external account held by a third user")
	if err == nil {
		t.Fatalf("MergeUsers error = nil, want a %v with code %q naming the account %s/%s and its holder %s",
			errorfamily.Conflict, code, provider, subject, holderID)
	}
	ef := requireDomainError(t, err, errorfamily.Conflict, code)

	// Both rows are named on the typed error: the external account
	// (provider + subject) and the user that already holds it, next to the
	// loser whose adoption would move it.
	ctxMap := ef.ErrorContext()
	for _, want := range []struct{ key, value string }{
		{"provider", provider},
		{"subject", subject},
		{"holder_id", holderID},
		{"loser_id", loserID},
	} {
		if got := ctxMap[want.key]; got != want.value {
			t.Errorf("error context %q = %q, want %q; error: %+v", want.key, got, want.value, ef)
		}
	}

	// The error text names both rows too: the typed error's rendered form
	// carries its context, so the account and its holder are readable in the
	// text an operator sees, not only queryable on the struct.
	text := fmt.Sprintf("%+v", ef)
	for _, want := range []string{provider, subject, holderID, loserID} {
		if !strings.Contains(text, want) {
			t.Errorf("error text does not name %q; want the account %s/%s, its holder %s and the loser %s named; error text:\n%s",
				want, provider, subject, holderID, loserID, text)
		}
	}

	// Nothing was merged: the loser is still a live user.
	if got := svc.readModel.Count(); got != 3 {
		t.Errorf("live user count = %d, want 3 (survivor, loser, holder) after the refused merge", got)
	}
	liveLoser, ok := svc.readModel.FindByEmail(loserEmail)
	if !ok || liveLoser.ID.Get().String() != loserID {
		t.Errorf("FindByEmail(%q) = %v, %v; want the live loser %s", loserEmail, liveLoser, ok, loserID)
	}
	loserAgg, err := aggIDFromUser(loser)
	if err != nil {
		t.Fatalf("aggIDFromUser(loser %s): %v", loserID, err)
	}
	if svc.readModel.Retired(loserAgg) {
		t.Errorf("loser %s is retired; want it still live after the refused merge (error: %+v)", loserID, ef)
	}
	if target, merged := svc.readModel.MergeTarget(loserAgg); merged {
		t.Errorf("loser %s has merge target %s; want no merge target after the refused merge", loserID, target.Get())
	}

	// The read-model index entry was not stolen: the account still resolves
	// to its holder.
	if got, ok := svc.readModel.FindByExternalAccount(provider, subject); !ok || got.ID.Get().String() != holderID {
		t.Errorf("FindByExternalAccount(%s, %s) = %v, %v; want the holder %s", provider, subject, got, ok, holderID)
	}

	// The fold (the authoritative projection of the streams) agrees: the
	// survivor adopted neither the account nor the loser, and the loser still
	// holds its link unmerged.
	survivorAgg, err := aggIDFromUser(survivor)
	if err != nil {
		t.Fatalf("aggIDFromUser(survivor %s): %v", survivor.Get(), err)
	}
	survivorState, _, err := svc.repository.LoadRef(ctx, id.NewStreamRef(aggregateTypeUser, survivorAgg))
	if err != nil {
		t.Fatalf("LoadRef survivor: %v", err)
	}
	if got := len(survivorState.MergedUserIDs); got != 0 {
		t.Errorf("survivor merged %d user(s) (%v); want 0 after the refused merge", got, survivorState.MergedUserIDs)
	}
	for _, account := range survivorState.ExternalAccounts {
		if account.Provider == provider && account.Subject == subject {
			t.Errorf("survivor adopted the external account %s/%s; want it untouched, held by %s and linked to loser %s",
				provider, subject, holderID, loserID)
		}
	}
	loserState, _, err := svc.repository.LoadRef(ctx, id.NewStreamRef(aggregateTypeUser, loserAgg))
	if err != nil {
		t.Fatalf("LoadRef loser: %v", err)
	}
	if loserState.IsMerged() {
		t.Errorf("loser %s is merged into %s; want it unmerged after the refused merge", loserID, loserState.MergedInto.Get())
	}
	loserHoldsAccount := false
	for _, account := range loserState.ExternalAccounts {
		if account.Provider == provider && account.Subject == subject {
			loserHoldsAccount = true
		}
	}
	if !loserHoldsAccount {
		t.Errorf("loser %s no longer holds the external account %s/%s; want its link untouched", loserID, provider, subject)
	}

	// Nothing reached the journal: the refusal precedes every dispatch, so
	// there is no UserMerged event and no UserMergedInto tombstone.
	journal, ok := svc.Journal().(event.Journal)
	if !ok {
		t.Fatalf("svc.Journal() %T does not expose a journal", svc.Journal())
	}
	all, err := journal.ReadAll(ctx)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	mergedEvents, tombstones := 0, 0
	for _, evt := range all {
		switch evt.Type() {
		case eventUserMerged:
			mergedEvents++
		case eventUserMergedInto:
			tombstones++
		}
	}
	if mergedEvents != 0 || tombstones != 0 {
		t.Errorf("journal holds %d UserMerged and %d UserMergedInto event(s); want 0 and 0 after the refused merge",
			mergedEvents, tombstones)
	}
}
