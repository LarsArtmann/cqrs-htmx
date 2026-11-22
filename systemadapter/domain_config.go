// Package systemadapter bridges cqrs-htmx's identity-model domain types with
// go-cqrs-lite's system.New() composition root and metaengine projection planner.
//
// This module lets consumers use system.New() as their infrastructure backbone
// while still getting all 20 identity-model commands and 21 event types wired
// automatically: DomainConfig supplies the domain, a Recommended* preset
// supplies the infrastructure shape, and system.New composes them.
//
// Example:
//
//	domain := systemadapter.DomainConfig()          // 4 deciders, 27 commands,
//	deployment := systemadapter.RecommendedSQLiteDeployment("file:app.db") // 33 events, projections
//	sys, err := system.New(ctx, domain, deployment)
//
// Projection-side knobs ride the same call: WithCheckpointStore supplies the
// durable checkpoint store, WithDeadLetterStore replaces the in-memory DLQ
// default, and WithHostOptions appends projectionhost options after
// systemadapter's curated defaults.
//
// Runnable proof: examples/system-demo/. Declarative projections are the
// canonical path (NewProjectionLayer is the deprecated pre-declarative
// equivalent); see docs/guides/declarative-projections.md.
package systemadapter

import (
	"context"
	"fmt"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// DomainConfig returns a system.DomainConfig pre-wired with all four identity-model
// deciders (User, Membership, Tenant, Bot), all 27 commands, and a TypeDecoder
// that maps all 33 event types to their payload structs.
//
// The consumer passes this to system.New() alongside a DeploymentConfig that
// specifies engines and buses. The system handles repository creation, event
// store wiring, bus fan-out, and projection host lifecycle automatically.
//
// Options customize the projection side: [WithCheckpointStore] supplies the
// durable checkpoint store and [WithHostOptions] appends projectionhost
// options (dead-letter store, batch size, restart policy, logger, ...). With
// no options, the projection host runs on systemadapter's curated defaults —
// the same tuning the legacy ProjectionLayer ships (in-memory dead-letter
// store with a threshold of 10, 3 restarts with capped backoff, batch size
// 256).
//
// Additional projections (read models, Casbin authz) can be registered via
// NewProjectionLayer(sys) between system.New() and sys.Start():
//
//	sys, _ := system.New(ctx, systemadapter.DomainConfig(), deployment)
//	pl, _ := systemadapter.NewProjectionLayer(sys)
//	pl.Start(ctx)
//	sys.Start(ctx)
func DomainConfig(opts ...DomainOption) system.DomainConfig {
	var cfg adapterOptions
	for _, opt := range opts {
		opt(&cfg)
	}

	return system.DomainConfig{
		Commands:              registerAllCommands,
		Schema:                EventSchemas(),
		ProjectionTypeDecoder: EventTypeDecoder(),
		Projections:           DeclarativeProjections(),
		CheckpointStore:       cfg.checkpointStore,
		ProjectionHostOptions: append(
			defaultProjectionHostOptions(cfg.deadLetterStore),
			cfg.hostOptions...,
		),
	}
}

// defaultProjectionHostOptions mirrors the curated host tuning the legacy
// ProjectionLayer applies, so the declarative path inherits the same
// dead-letter and restart behavior by default. A consumer-provided dead-letter
// store (WithDeadLetterStore) replaces the in-memory default; consumer
// options passed via [WithHostOptions] land after these and override
// per-field.
func defaultProjectionHostOptions(dlqStore projectionhost.DeadLetterStore) []projectionhost.HostOption {
	if dlqStore == nil {
		dlqStore = projectionhost.NewMemoryDeadLetterStore() //cqrs-lint:ignore(C017) deliberate zero-config default for a library: the consumer's persistence shape is unknown at this layer, the DLQ is an operator-visibility aid (the event store stays the source of truth and replay rebuilds state), and WithDeadLetterStore is the documented persistent escape hatch — mirrors the legacy ProjectionLayer default
	}

	return []projectionhost.HostOption{
		projectionhost.WithDeadLetterStore(dlqStore, dlqThreshold),
		projectionhost.WithMaxRestarts(maxRestarts),
		projectionhost.WithBackoff(backoffMin, backoffMax),
		projectionhost.WithBatchSize(projectionBatchSize),
	}
}

// registerAllCommands is the Commands closure passed to system.DomainConfig.
// It registers all four deciders and all 27 commands on the system.
func registerAllCommands(sys *system.System) {
	registerUserDecider(sys)
	registerMembershipDecider(sys)
	registerTenantDecider(sys)
	registerBotDecider(sys)

	registerUserCommands(sys)
	registerMembershipCommands(sys)
	registerTenantCommands(sys)
	registerBotCommands(sys)

	subscribeTenantDeletionDeriver(sys)
	subscribeUserDeletionDeriver(sys)
}

func must(err error) {
	if err != nil {
		panic(fmt.Sprintf("systemadapter: registration failed: %v", err))
	}
}

func registerUserDecider(sys *system.System) {
	must(system.RegisterDecider[usermgmt.UserState](
		sys,
		string(identitymodel.AggregateTypeUser),
		usermgmt.UserDecider(),
	))
}

func registerMembershipDecider(sys *system.System) {
	must(system.RegisterDecider[usermgmt.MembershipState](
		sys,
		string(identitymodel.AggregateTypeMembership),
		usermgmt.MembershipDecider(),
	))
}

func registerTenantDecider(sys *system.System) {
	must(system.RegisterDecider[usermgmt.TenantState](
		sys,
		string(identitymodel.AggregateTypeTenant),
		usermgmt.TenantDecider(),
	))
}

func registerBotDecider(sys *system.System) {
	must(system.RegisterDecider[usermgmt.BotState](
		sys,
		string(identitymodel.AggregateTypeBot),
		usermgmt.BotDecider(),
	))
}

// --- User Commands ---

func registerUserCommands(sys *system.System) {
	must(system.RegisterCommand[*identitymodel.RegisterUserCmd, usermgmt.UserState](
		sys, identitymodel.CmdRegisterUser,
		func(ctx context.Context, c *identitymodel.RegisterUserCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideRegisterUser(c.StreamID(), c.Email(), c.DisplayName(), c.Roles()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.ChangeEmailCmd, usermgmt.UserState](
		sys, identitymodel.CmdChangeEmail,
		func(ctx context.Context, c *identitymodel.ChangeEmailCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideChangeEmail(c.StreamID(), c.Email()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.ChangeDisplayNameCmd, usermgmt.UserState](
		sys, identitymodel.CmdChangeDisplayName,
		func(ctx context.Context, c *identitymodel.ChangeDisplayNameCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideChangeDisplayName(c.StreamID(), c.DisplayName()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.DeleteUserCmd, usermgmt.UserState](
		sys, identitymodel.CmdDeleteUser,
		func(ctx context.Context, c *identitymodel.DeleteUserCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideDeleteUser(c.StreamID(), c.Reason()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.AddCredentialCmd, usermgmt.UserState](
		sys, identitymodel.CmdAddCredential,
		func(ctx context.Context, c *identitymodel.AddCredentialCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideAddCredential(c.StreamID(), c.Credential()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.RemoveCredentialCmd, usermgmt.UserState](
		sys, identitymodel.CmdRemoveCredential,
		func(ctx context.Context, c *identitymodel.RemoveCredentialCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideRemoveCredential(c.StreamID(), c.CredentialID()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.RecordCredentialUseCmd, usermgmt.UserState](
		sys, identitymodel.CmdRecordCredentialUse,
		func(ctx context.Context, c *identitymodel.RecordCredentialUseCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideRecordCredentialUse(c.StreamID(), c.Use()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.VerifyEmailCmd, usermgmt.UserState](
		sys, identitymodel.CmdVerifyEmail,
		func(ctx context.Context, c *identitymodel.VerifyEmailCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideVerifyEmail(c.StreamID()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.EnableTOTPCmd, usermgmt.UserState](
		sys, identitymodel.CmdEnableTOTP,
		func(ctx context.Context, c *identitymodel.EnableTOTPCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideEnableTOTP(c.StreamID(), c.Secret()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.DisableTOTPCmd, usermgmt.UserState](
		sys, identitymodel.CmdDisableTOTP,
		func(ctx context.Context, c *identitymodel.DisableTOTPCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideDisableTOTP(c.StreamID()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.LinkExternalAccountCmd, usermgmt.UserState](
		sys, identitymodel.CmdLinkExternalAccount,
		func(ctx context.Context, c *identitymodel.LinkExternalAccountCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideLinkExternalAccount(
					c.StreamID(), c.Provider(), c.Subject(), c.Email(), c.DisplayName(),
				),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.UnlinkExternalAccountCmd, usermgmt.UserState](
		sys, identitymodel.CmdUnlinkExternalAccount,
		func(ctx context.Context, c *identitymodel.UnlinkExternalAccountCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideUnlinkExternalAccount(c.StreamID(), c.Provider(), c.Subject()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.MergeUsersCmd, usermgmt.UserState](
		sys, identitymodel.CmdMergeUsers,
		func(ctx context.Context, c *identitymodel.MergeUsersCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideMergeUsers(c.StreamID(), c.Contributions(), c.Reason()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.MergeUserIntoCmd, usermgmt.UserState](
		sys, identitymodel.CmdMergeUserInto,
		func(ctx context.Context, c *identitymodel.MergeUserIntoCmd) system.Op[usermgmt.UserState] {
			return system.Execute[usermgmt.UserState](
				ctx, c.StreamID(), identitymodel.AggregateTypeUser,
				usermgmt.DecideMergeUserInto(c.StreamID(), c.SurvivorID(), c.Reason()),
			)
		},
	))
}

// --- Membership Commands ---

func registerMembershipCommands(sys *system.System) {
	must(system.RegisterCommand[*identitymodel.AddMemberCmd, usermgmt.MembershipState](
		sys, identitymodel.CmdAddMember,
		func(ctx context.Context, c *identitymodel.AddMemberCmd) system.Op[usermgmt.MembershipState] {
			return system.Execute[usermgmt.MembershipState](
				ctx, c.StreamID(), identitymodel.AggregateTypeMembership,
				usermgmt.DecideAddMember(c.StreamID(), c.ActorID(), c.TenantID(), c.Roles()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.UpdateMemberRolesCmd, usermgmt.MembershipState](
		sys, identitymodel.CmdUpdateMemberRoles,
		func(ctx context.Context, c *identitymodel.UpdateMemberRolesCmd) system.Op[usermgmt.MembershipState] {
			return system.Execute[usermgmt.MembershipState](
				ctx, c.StreamID(), identitymodel.AggregateTypeMembership,
				usermgmt.DecideUpdateMemberRoles(c.StreamID(), c.Roles()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.RemoveMemberCmd, usermgmt.MembershipState](
		sys, identitymodel.CmdRemoveMember,
		func(ctx context.Context, c *identitymodel.RemoveMemberCmd) system.Op[usermgmt.MembershipState] {
			return system.Execute[usermgmt.MembershipState](
				ctx, c.StreamID(), identitymodel.AggregateTypeMembership,
				usermgmt.DecideRemoveMember(c.StreamID()),
			)
		},
	))
}

// --- Tenant Commands ---

func registerTenantCommands(sys *system.System) {
	must(system.RegisterCommand[*identitymodel.CreateTenantCmd, usermgmt.TenantState](
		sys, identitymodel.CmdCreateTenant,
		func(ctx context.Context, c *identitymodel.CreateTenantCmd) system.Op[usermgmt.TenantState] {
			return system.Execute[usermgmt.TenantState](
				ctx, c.StreamID(), identitymodel.AggregateTypeTenant,
				usermgmt.DecideCreateTenant(c.StreamID(), c.Name(), c.DisplayName()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.SuspendTenantCmd, usermgmt.TenantState](
		sys, identitymodel.CmdSuspendTenant,
		func(ctx context.Context, c *identitymodel.SuspendTenantCmd) system.Op[usermgmt.TenantState] {
			return system.Execute[usermgmt.TenantState](
				ctx, c.StreamID(), identitymodel.AggregateTypeTenant,
				usermgmt.DecideSuspendTenant(c.StreamID(), c.Reason()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.ReactivateTenantCmd, usermgmt.TenantState](
		sys, identitymodel.CmdReactivateTenant,
		func(ctx context.Context, c *identitymodel.ReactivateTenantCmd) system.Op[usermgmt.TenantState] {
			return system.Execute[usermgmt.TenantState](
				ctx, c.StreamID(), identitymodel.AggregateTypeTenant,
				usermgmt.DecideReactivateTenant(c.StreamID()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.DeleteTenantCmd, usermgmt.TenantState](
		sys, identitymodel.CmdDeleteTenant,
		func(ctx context.Context, c *identitymodel.DeleteTenantCmd) system.Op[usermgmt.TenantState] {
			return system.Execute[usermgmt.TenantState](
				ctx, c.StreamID(), identitymodel.AggregateTypeTenant,
				usermgmt.DecideDeleteTenant(c.StreamID(), c.Reason()),
			)
		},
	))
	must(system.RegisterCommand[*identitymodel.RenameTenantCmd, usermgmt.TenantState](
		sys, identitymodel.CmdRenameTenant,
		func(ctx context.Context, c *identitymodel.RenameTenantCmd) system.Op[usermgmt.TenantState] {
			return system.Execute[usermgmt.TenantState](
				ctx, c.StreamID(), identitymodel.AggregateTypeTenant,
				usermgmt.DecideRenameTenant(c.StreamID(), c.DisplayName()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.MergeTenantsCmd, usermgmt.TenantState](
		sys, identitymodel.CmdMergeTenants,
		func(ctx context.Context, c *identitymodel.MergeTenantsCmd) system.Op[usermgmt.TenantState] {
			return system.Execute[usermgmt.TenantState](
				ctx, c.StreamID(), identitymodel.AggregateTypeTenant,
				usermgmt.DecideMergeTenants(c.StreamID(), c.LoserIDs(), c.Reason()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.MergeTenantIntoCmd, usermgmt.TenantState](
		sys, identitymodel.CmdMergeTenantInto,
		func(ctx context.Context, c *identitymodel.MergeTenantIntoCmd) system.Op[usermgmt.TenantState] {
			return system.Execute[usermgmt.TenantState](
				ctx, c.StreamID(), identitymodel.AggregateTypeTenant,
				usermgmt.DecideMergeTenantInto(c.StreamID(), c.SurvivorID(), c.Reason()),
			)
		},
	))
}

// --- Bot Commands ---

func registerBotCommands(sys *system.System) {
	must(system.RegisterCommand[*identitymodel.RegisterBotCmd, usermgmt.BotState](
		sys, identitymodel.CmdRegisterBot,
		func(ctx context.Context, c *identitymodel.RegisterBotCmd) system.Op[usermgmt.BotState] {
			return system.Execute[usermgmt.BotState](
				ctx, c.StreamID(), identitymodel.AggregateTypeBot,
				usermgmt.DecideRegisterBot(
					c.StreamID(), c.Name(), c.OwnerID(), c.TokenHash(), c.Scopes(),
				),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.DeleteBotCmd, usermgmt.BotState](
		sys, identitymodel.CmdDeleteBot,
		func(ctx context.Context, c *identitymodel.DeleteBotCmd) system.Op[usermgmt.BotState] {
			return system.Execute[usermgmt.BotState](
				ctx, c.StreamID(), identitymodel.AggregateTypeBot,
				usermgmt.DecideDeleteBot(c.StreamID(), c.Reason()),
			)
		},
	))

	must(system.RegisterCommand[*identitymodel.TransferBotCmd, usermgmt.BotState](
		sys, identitymodel.CmdTransferBot,
		func(ctx context.Context, c *identitymodel.TransferBotCmd) system.Op[usermgmt.BotState] {
			return system.Execute[usermgmt.BotState](
				ctx, c.StreamID(), identitymodel.AggregateTypeBot,
				usermgmt.DecideTransferBot(c.StreamID(), c.OwnerID(), c.Reason()),
			)
		},
	))
}
