package usermgmt

import (
	"context"
	"fmt"
	"strings"
	"testing"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// mergeExternalAccountConflictCode is the typed conflict MergeUsers answers
// when a loser's external account is held by a live user outside the merge.
const mergeExternalAccountConflictCode = "usermgmt.merge_users.external_account_conflict"

// mergeConflictSeed captures everything the assertions need about the seeded
// genuine conflict: a survivor, a loser whose external account is also linked
// to a third live user (the holder), and the account itself.
type mergeConflictSeed struct {
	survivor   UserID
	loser      UserID
	holder     UserID
	loserEmail string
	provider   string
	subject    string
}

// seedMergeExternalAccountConflict registers the survivor, the loser and the
// holder, then links one external account to the holder FIRST and to the loser
// second: the read model's keep-first index then resolves the account to the
// holder, the loser's own link is allowed (the decider only checks the linking
// user's own accounts), and adopting it for the survivor would steal the
// holder's index entry.
func seedMergeExternalAccountConflict(t *testing.T, svc *Service) mergeConflictSeed {
	t.Helper()
	seed := mergeConflictSeed{
		loserEmail: "conflict.loser@example.com",
		provider:   "google",
		subject:    "shared-with-holder",
	}
	seed.survivor = registerMergeTestUser(t, svc, 0, "conflict.survivor@example.com")
	seed.loser = registerMergeTestUser(t, svc, 1, seed.loserEmail)
	seed.holder = registerMergeTestUser(t, svc, 2, "conflict.holder@example.com")
	linkMergeTestAccount(t, svc, seed.holder, seed.provider, seed.subject)
	linkMergeTestAccount(t, svc, seed.loser, seed.provider, seed.subject)
	return seed
}

// TestService_MergeUsers_ExternalAccountConflictNamesBothRows pins issue
// #46's external-account clause for [Service.MergeUsers]: a loser's external
// account (provider + subject) that another live user — neither the survivor
// nor the loser — already holds is a genuine conflict. The merge answers a
// typed conflict that names BOTH rows, the external account and the user
// holding it (next to the loser whose adoption would move it), and nothing is
// merged: the loser is still a live user afterwards.
func TestService_MergeUsers_ExternalAccountConflictNamesBothRows(t *testing.T) {
	svc := setupTestService(t)
	ctx := context.Background()
	seed := seedMergeExternalAccountConflict(t, svc)

	err := svc.MergeUsers(ctx, seed.survivor, []UserID{seed.loser}, "external account held by a third user")
	if err == nil {
		t.Fatalf("MergeUsers error = nil, want a %v with code %q naming the account %s/%s and its holder %s",
			errorfamily.Conflict, mergeExternalAccountConflictCode, seed.provider, seed.subject, seed.holder.Get())
	}
	conflict := requireDomainError(t, err, errorfamily.Conflict, mergeExternalAccountConflictCode)

	assertMergeConflictNamesBothRows(t, conflict, seed)
	assertRefusedMergeLeftEveryoneLive(t, svc, seed)
	assertRefusedMergeLeftFoldsUntouched(t, svc, ctx, seed)
	assertRefusedMergeWroteNoMergeEvents(t, svc, ctx)
}

// assertMergeConflictNamesBothRows checks that the typed conflict names the
// external account (provider + subject) and the user already holding it, next
// to the loser — both as structured context and in the error's rendered text,
// which carries the context.
func assertMergeConflictNamesBothRows(t *testing.T, conflict *errorfamily.Error, seed mergeConflictSeed) {
	t.Helper()
	loserID, holderID := seed.loser.Get().String(), seed.holder.Get().String()
	ctxMap := conflict.ErrorContext()
	for _, want := range []struct{ key, value string }{
		{"provider", seed.provider},
		{"subject", seed.subject},
		{"holder_id", holderID},
		{"loser_id", loserID},
	} {
		if got := ctxMap[want.key]; got != want.value {
			t.Errorf("error context %q = %q, want %q; error: %+v", want.key, got, want.value, conflict)
		}
	}
	text := fmt.Sprintf("%+v", conflict)
	for _, want := range []string{seed.provider, seed.subject, holderID, loserID} {
		if !strings.Contains(text, want) {
			t.Errorf("error text does not name %q; want the account %s/%s, its holder %s and the loser %s named; "+
				"error text:\n%s", want, seed.provider, seed.subject, holderID, loserID, text)
		}
	}
}

// assertRefusedMergeLeftEveryoneLive checks the read model: all three users are
// still live, the loser is neither retired nor pointing at a survivor, and the
// account's index entry still resolves to its holder.
func assertRefusedMergeLeftEveryoneLive(t *testing.T, svc *Service, seed mergeConflictSeed) {
	t.Helper()
	loserID, holderID := seed.loser.Get().String(), seed.holder.Get().String()
	if got := svc.readModel.Count(); got != 3 {
		t.Errorf("live user count = %d, want 3 (survivor, loser and holder) after the refused merge", got)
	}
	liveLoser, ok := svc.readModel.FindByEmail(seed.loserEmail)
	if !ok || liveLoser.ID.Get().String() != loserID {
		t.Errorf("FindByEmail(%q) = %v, %v; want the live loser %s", seed.loserEmail, liveLoser, ok, loserID)
	}
	loserAgg, err := aggIDFromUser(seed.loser)
	if err != nil {
		t.Fatalf("aggIDFromUser(loser %s): %v", loserID, err)
	}
	if svc.readModel.Retired(loserAgg) {
		t.Errorf("loser %s is retired; want it still live after the refused merge", loserID)
	}
	if target, merged := svc.readModel.MergeTarget(loserAgg); merged {
		t.Errorf("loser %s has merge target %s; want no merge target after the refused merge", loserID, target.Get())
	}
	indexed, ok := svc.readModel.FindByExternalAccount(seed.provider, seed.subject)
	if !ok || indexed.ID.Get().String() != holderID {
		t.Errorf("FindByExternalAccount(%s, %s) = %v, %v; want the holder %s",
			seed.provider, seed.subject, indexed, ok, holderID)
	}
}

// assertRefusedMergeLeftFoldsUntouched checks the fold, the authoritative
// projection of the streams: the survivor adopted neither the loser nor the
// account, and the loser still holds its link, unmerged.
func assertRefusedMergeLeftFoldsUntouched(
	t *testing.T, svc *Service, ctx context.Context, seed mergeConflictSeed,
) {
	t.Helper()
	loserID, holderID := seed.loser.Get().String(), seed.holder.Get().String()
	survivorAgg, err := aggIDFromUser(seed.survivor)
	if err != nil {
		t.Fatalf("aggIDFromUser(survivor %s): %v", seed.survivor.Get(), err)
	}
	survivorState, _, err := svc.repository.LoadRef(ctx, id.NewStreamRef(aggregateTypeUser, survivorAgg))
	if err != nil {
		t.Fatalf("LoadRef survivor: %v", err)
	}
	loserAgg, err := aggIDFromUser(seed.loser)
	if err != nil {
		t.Fatalf("aggIDFromUser(loser %s): %v", loserID, err)
	}
	loserState, _, err := svc.repository.LoadRef(ctx, id.NewStreamRef(aggregateTypeUser, loserAgg))
	if err != nil {
		t.Fatalf("LoadRef loser: %v", err)
	}

	if got := len(survivorState.MergedUserIDs); got != 0 {
		t.Errorf("survivor merged %d user(s) (%v); want 0 after the refused merge", got, survivorState.MergedUserIDs)
	}
	if hasMergeConflictAccount(survivorState.ExternalAccounts, seed.provider, seed.subject) {
		t.Errorf("survivor adopted the external account %s/%s; want it untouched (holder %s, loser link intact)",
			seed.provider, seed.subject, holderID)
	}
	if loserState.IsMerged() {
		t.Errorf("loser %s is merged into %s; want it unmerged after the refused merge",
			loserID, loserState.MergedInto.Get())
	}
	if !hasMergeConflictAccount(loserState.ExternalAccounts, seed.provider, seed.subject) {
		t.Errorf("loser %s no longer holds the external account %s/%s; want its link untouched",
			loserID, seed.provider, seed.subject)
	}
}

// hasMergeConflictAccount reports whether the list holds the external account.
func hasMergeConflictAccount(accounts []identitymodel.ExternalAccount, provider, subject string) bool {
	for _, account := range accounts {
		if account.Provider == provider && account.Subject == subject {
			return true
		}
	}
	return false
}

// assertRefusedMergeWroteNoMergeEvents checks the journal: the refusal precedes
// every dispatch, so there is no UserMerged event and no UserMergedInto
// tombstone.
func assertRefusedMergeWroteNoMergeEvents(t *testing.T, svc *Service, ctx context.Context) {
	t.Helper()
	journal, ok := svc.Journal().(event.Journal)
	if !ok {
		t.Fatalf("svc.Journal() %T does not expose a journal", svc.Journal())
	}
	all, err := journal.ReadAll(ctx)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	merged, tombstones := 0, 0
	for _, evt := range all {
		switch evt.Type() {
		case eventUserMerged:
			merged++
		case eventUserMergedInto:
			tombstones++
		}
	}
	if merged != 0 || tombstones != 0 {
		t.Errorf("journal holds %d UserMerged and %d UserMergedInto event(s); want 0 and 0 after the refused merge",
			merged, tombstones)
	}
}
