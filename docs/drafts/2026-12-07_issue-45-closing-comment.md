Fixed on master, in the sibling module the issue preferred: `legalparty-model/v4` (not `billing-model`, that name is reserved by the Stripe plan). `LegalParty` aggregate with `LegalPartyOpened`, `LegalPartyProfileUpdated`, `LegalPartyClosed` (closure is terminal and there is no delete event), `LegalFormClass` with the five values as peers, `VATID` and `TaxNumber` as separate types, `LEI` and `RegisterRef`, the bot-actor guard (`ErrBotActorForbidden`), and the `Tenant --bill_to--> LegalParty` link (`BillTo` with `OpenBillTo`, `RedirectBillTo`, `CloseBillTo`).

Retention: `TestLegalParty_SurvivesBillingLinkClosure`.

```
go test ./legalparty-model/... -count=1
ok  	github.com/larsartmann/cqrs-htmx/legalparty-model/v4	0.026s
ok  	github.com/larsartmann/cqrs-htmx/legalparty-model/v4/gleif	0.012s
ok  	github.com/larsartmann/cqrs-htmx/legalparty-model/v4/opencorporates	0.010s
```

The module has no tag yet.
