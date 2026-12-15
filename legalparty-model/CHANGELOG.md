# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [v4.20.0] - 2026-12-15

_First tag. The module is new: the billing legal-party domain, with its registry adapters `gleif` and `opencorporates._

### Added

- **The `LegalParty` aggregate, the entity an invoice is addressed to, with its three events.** `LegalPartyOpened` / `LegalPartyProfileUpdated` / `LegalPartyClosed` fold through `FoldLegalParty` into `LegalPartyState`; closure is terminal and never destructive (no delete event exists; the profile survives for GoBD tax retention), and payloads are nested (`Profile LegalPartyProfile`, whole-profile replace).
- **A five-value `LegalFormClass`, never a bool.** `LegalFormNaturalPerson`, `LegalFormLegalEntity`, `LegalFormPartnership`, `LegalFormPublicBody`, `LegalFormNonProfit` carry per-class rules: entity and partnership openers require a registry anchor (a `LEI` or a `RegisterRef`).
- **Typed tax identifiers.** `VATID` is the EU-prefixed form with the full ISO 7064 Mod 11,10 checksum for DE (AT/PL/NL and generic formats are format-checked); `TaxNumber` covers the prefix-less national forms and rejects VAT-shaped values.
- **`LEI` (ISO 17442, mod-97 checksum) and the opt-in registry enrichment ports.** `LEIResolver` / `RegisterResolver` are implemented by the `gleif` (api.gleif.org, no key, 60 req/min, CC BY 4.0; attribute "Source: GLEIF" via `RegistryFacts.SourceURL`) and `opencorporates` (X-API-TOKEN required, 403 = rate limit, **ODbL attribution is mandatory**) packages; fetched facts reach an aggregate only through `DecideUpdateLegalPartyProfile` with the provenance riding the event.
- **Deciders that refuse bots.** Every command rejects `ActorBot` and unattributed actors with `ErrBotActorForbidden`; user, system, and service actors may maintain parties.
- **The `BillTo` aggregate: one billing link per tenant.** `DeriveBillToStreamID` keys the stream by the tenant ID, so there is exactly one link per tenant by construction; events `BillToOpened` / `BillToRedirected` / `BillToClosed` (terminal, retained) behind `DecideOpenBillTo` / `DecideRedirectBillTo` / `DecideCloseBillTo` under the same bot-actor guard.

### Fixed

- **Both identifier paths of the registry adapters answer the same rejection family.** `gleif.Client.ResolveByLEI` returned the `ParseLEI` error unwrapped, while `ResolveByRegister` (gleif and opencorporates) wrapped its reference failures as `legalparty.registry.reference_invalid`; the LEI path now wraps the same way (same family, `errorfamily.Rejection`; same code; message naming the LEI path), so both identifier-validation failures answer one rule.
