package legalparty

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

// TestLegalParty_SurvivesBillingLinkClosure pins issue #45's retention proof:
// closing a tenant's bill-to link emits only bill-to events and never touches
// the named legal party, so the party refolded from its own open events stays
// open with its profile intact while the closed link still names it. A tenant
// deletion lives in aggregates this module never reads; the closed billing
// link is the one trace a deleted tenant leaves here.
func TestLegalParty_SurvivesBillingLinkClosure(t *testing.T) {
	partyID := billToTestParty(1)
	profile := validBillToProfile(t)

	// The legal party is its own aggregate on its own stream.
	openEvents, err := DecideOpenLegalParty(testStream, profile, billToTestActor, testTime)(
		LegalPartyState{}, event.Version(0))
	if err != nil {
		t.Fatalf("open legal party: %v", err)
	}
	party := LegalPartyState{}
	for _, evt := range openEvents {
		party, err = FoldLegalParty(party, evt)
		if err != nil {
			t.Fatalf("FoldLegalParty(%s): %v", evt.Type(), err)
		}
	}
	if !party.IsOpen() {
		t.Fatalf("state after open = %+v", party)
	}

	// The tenant's bill-to link names that party on the tenant-keyed stream.
	aggID := DeriveBillToStreamID("tenant-retained")
	linkEvents, err := DecideOpenBillTo(aggID, partyID, billToTestActor, testTime)(BillToState{}, 0)
	link := foldBillToAll(t, BillToState{}, mustBillToEvents(t, linkEvents, err))

	// Deletion never reaches this module as an event; "tenant deleted" shows
	// up here only as a closed billing link.
	closeEvents, err := DecideCloseBillTo(aggID, "tenant deleted", billToTestActor, testTime)(link, 1)
	closeEvents = mustBillToEvents(t, closeEvents, err)
	link = foldBillToAll(t, link, closeEvents)

	// The party, refolded from only its own open events, is unchanged by the
	// link's closure: still open, same identity, never closed.
	after := LegalPartyState{}
	for _, evt := range openEvents {
		after, err = FoldLegalParty(after, evt)
		if err != nil {
			t.Fatalf("refold legal party (%s): %v", evt.Type(), err)
		}
	}
	if !after.IsOpen() {
		t.Errorf("party after the link closed: IsOpen = false (%+v)", after)
	}
	if after.Closed || after.CloseReason != "" {
		t.Errorf("party after the link closed: Closed = %v, CloseReason = %q", after.Closed, after.CloseReason)
	}
	if after.Profile.LegalName != profile.LegalName {
		t.Errorf("party legal name = %q, want %q", after.Profile.LegalName, profile.LegalName)
	}
	if after.Profile != profile {
		t.Errorf("party profile changed by the link's closure: %+v", after.Profile)
	}

	// The closed link still names the party's ID: the pointer is retained,
	// not erased.
	if !link.Closed || link.CloseReason != "tenant deleted" {
		t.Errorf("closed link state = %+v", link)
	}
	if link.LegalPartyID != partyID {
		t.Errorf("closed link names party %v, want %v", link.LegalPartyID, partyID)
	}

	// Every event the closure produced is the bill-to close event, and none
	// is a legal-party event on the party's stream.
	if len(closeEvents) != 1 {
		t.Fatalf("closure produced %d events (%v)", len(closeEvents), eventTypesOf(closeEvents))
	}
	for _, evt := range closeEvents {
		if evt.Type() != EventBillToClosed {
			t.Errorf("closure produced %s, want only %s", evt.Type(), EventBillToClosed)
		}
		switch evt.Type() {
		case EventLegalPartyOpened, EventLegalPartyProfileUpdated, EventLegalPartyClosed:
			t.Errorf("closure produced a legal-party event: %s", evt.Type())
		}
		if evt.StreamID() == testStream {
			t.Errorf("closure wrote %s to the legal party's stream", evt.Type())
		}
	}
}
