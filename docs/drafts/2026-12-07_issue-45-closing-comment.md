Fixed on master, in the sibling module the issue preferred: `legalparty-model/v4` (not `billing-model`, that name is reserved by the Stripe plan). `LegalParty` aggregate with `LegalPartyOpened`, `ProfileUpdated`, `Closed` (closure is terminal and there is no delete event), `LegalFormClass` with the five values as peers, `VATID` and `TaxNumber` as separate types, `LEI` and `RegisterRef`, the bot-actor guard (`ErrBotActorForbidden`), and the `Tenant --bill_to--> LegalParty` link (`BillTo` with `OpenBillTo`, `RedirectBillTo`, `CloseBillTo`).

Retention: `TestLegalParty_SurvivesBillingLinkClosure`.

The module has no tag yet.
