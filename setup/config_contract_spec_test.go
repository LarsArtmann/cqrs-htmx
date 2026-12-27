package setup_test

import (
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/larsartmann/cqrs-htmx/setup/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/storage/memory/v4"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specField names a setup.Config field and sets it the way a consumer would.
type specField struct {
	name string
	set  func(*setup.Config)
}

// serviceConstructionFields lists every Config field that says how New
// builds the service on the flattened path. Every table in this file is
// generated from it, so a field cannot reach one spec and miss another.
var serviceConstructionFields = []specField{
	{"EventStore", func(c *setup.Config) { c.EventStore = memory.NewMemoryStore() }},
	{"EventBus", func(c *setup.Config) { c.EventBus = specEventBus() }},
	{"ReadModelDB", func(c *setup.Config) { c.ReadModelDB = openSpecSQLite() }},
	{"UserViewCache", func(c *setup.Config) {
		c.UserViewCache = &usermgmt.ViewCacheConfig{Capacity: 64}
	}},
	{"TOTP", func(c *setup.Config) { c.TOTP = specTOTP{} }},
	{"WebAuthn", func(c *setup.Config) { c.WebAuthn = stubWebAuthn{} }},
	{"OAuth2", func(c *setup.Config) { c.OAuth2 = specOAuthProvider{email: "flattened@example.com"} }},
	{"OAuth2RoleMapper", func(c *setup.Config) { c.OAuth2RoleMapper = (&specRolePolicy{}).mapper }},
	{"SessionTTL", func(c *setup.Config) { c.SessionTTL = time.Hour }},
	{"Logger", func(c *setup.Config) { c.Logger = slog.New(slog.DiscardHandler) }},
	{"OnProjectionFailed", func(c *setup.Config) { c.OnProjectionFailed = func(string, string) {} }},
	{"ProjectionHostOptions", func(c *setup.Config) {
		c.ProjectionHostOptions = []projectionhost.HostOption{projectionhost.WithBatchSize(64)}
	}},
	{"AsyncStartup", func(c *setup.Config) { c.AsyncStartup = true }},
	{"CommandMiddleware", func(c *setup.Config) {
		c.CommandMiddleware = []command.Middleware{(&specCommandSpy{}).middleware}
	}},
	{"Observability", func(c *setup.Config) { c.Observability = specObservabilityBundle() }},
}

// shellOwnedServiceFields are the two service-construction fields that are
// also the identity-external shell's own inputs: the shell consumes them
// instead of rejecting them.
var shellOwnedServiceFields = []string{"EventStore", "EventBus"}

// constructionFieldsWithoutNamesake shape the service without mirroring a
// usermgmt.ServiceConfig field by name. The mirror spec cannot derive them,
// so they are listed here; every other service-construction field is derived.
var constructionFieldsWithoutNamesake = []string{"Observability"}

// configFieldCategories classifies every exported Config field by what it
// shapes. The contract: a field either constructs the service (then it is
// rejected beside an explicit service source) or it shapes the bundle around
// the service (then it applies in every mode). A new field joins a category.
var configFieldCategories = map[string][]string{
	"names the service source":            {"Service", "ServiceConfig"},
	"selects the identity-external shell": {"DisableService"},
	"shapes the event feeds": {
		"SSEPath",
		"SSEHeartbeatInterval",
		"SSEMaxReplay",
		"SSEFilter",
		"SSEScriptPath",
		"DataStarPath",
		"DataStarScriptPath",
	},
	"shapes the frontend sync": {
		"SyncPullPath",
		"SyncPullFilter",
		"SyncBackendID",
		"SyncClientPath",
		"SyncWorkerPath",
	},
	"places the page routes": {"AdminPath", "DashboardPath", "HealthPath", "LivePath"},
	"shapes the machine endpoints": {
		"EventCatalogPath",
		"ProjectionStatusPath",
		"DebugPath",
		"DocsPath",
		"DocsHandler",
	},
	"shapes the chrome":       {"Title", "AccentColor", "CookieName", "LogoutURL", "NonceFunc"},
	"shapes the auth handler": {"AuthHandlerConfig", "CSRF"},
	"shapes the admin panel": {
		"AdminMode",
		"TenantID",
		"AdminAuthorizer",
		"AdminExtraNav",
		"AdminDashboardURL",
		"SSEURL",
		"DisableAdmin",
	},
	"shapes the dashboard": {
		"DashboardAuthorizer",
		"DashboardLayout",
		"DashboardExtraNav",
		"DashboardAdminURL",
		"DashboardReadOnly",
		"DashboardPageSize",
		"CommandStore",
		"QueryStore",
		"DisableDashboard",
	},
	"shapes the login page": {
		"LoginRedirect",
		"LoginNoRegistration",
		"LoginAutoRedirect",
		"LoginCSSPath",
		"DisableLogin",
	},
	"switches the auth routes off": {"DisableAuth"},
	"shapes the serving runtime": {
		"Metrics",
		"Version",
		"AppkitServerTiming",
		"AppkitEndpoints",
		"AppkitStartHooks",
		"AppkitDrainHooks",
		"AppkitShutdownHooks",
		"ExtraMiddleware",
		"DisableSecurityMiddleware",
		"RequestLogging",
		"HealthChecks",
	},
}

// serviceConstructionFix and classificationFix are the remedies the two
// completeness specs hand to whoever adds a Config field and forgets a table.
const (
	serviceConstructionFix = "these Config fields mirror a usermgmt.ServiceConfig field, so the flattened copy reads " +
		"them: add each to serviceConstructionFields here AND to serviceConstructionConflicts in config_validate.go"
	classificationFix = "these setup.Config fields have no category: a field New reads to build the service belongs in " +
		"serviceConstructionFields and serviceConstructionConflicts, any other in the configFieldCategories row it shapes"
)

var _ = Describe("The Config contract: nothing is silently ignored", func() {
	Describe("when a consumer adopts an existing service", func() {
		DescribeTable("New refuses every service-construction field and names it",
			specTableArgs(func(name string) {
				cfg := setup.Config{Service: newSpecAdoptedService()}
				serviceConstructionSetter(name)(&cfg)

				_, err := setup.New(cfg)

				expectSpecConflict(err, name, "unset them: "+name)
			}, serviceConstructionNames())...,
		)
	})

	Describe("when a consumer passes a ServiceConfig override", func() {
		DescribeTable("New refuses every service-construction field and points at ServiceConfig",
			specTableArgs(func(name string) {
				cfg := setup.Config{ServiceConfig: &usermgmt.ServiceConfig{}}
				serviceConstructionSetter(name)(&cfg)

				_, err := setup.New(cfg)

				expectSpecConflict(err, name, "inside ServiceConfig instead: "+name)
			}, serviceConstructionNames())...,
		)
	})

	Describe("when a consumer builds the identity-external shell", func() {
		DescribeTable("NewShell refuses every field that would describe a service it never builds",
			specTableArgs(func(name string) {
				cfg := setup.Config{DisableService: true}
				serviceConstructionSetter(name)(&cfg)

				_, err := setup.NewShell(cfg)

				expectSpecConflict(err, name, "unset them: "+name)
			}, shellRefusedNames())...,
		)
	})

	Describe("when a consumer uses the flattened convenience fields", func() {
		DescribeTable("New accepts each service-construction field on its own",
			specTableArgs(func(name string) {
				var cfg setup.Config
				serviceConstructionSetter(name)(&cfg)

				bundle := newSpecBundle(cfg)

				Expect(bundle.Service).NotTo(BeNil())
			}, serviceConstructionNames())...,
		)
	})

	Describe("the tables that back these examples", func() {
		It("list every Config field that mirrors a ServiceConfig field by name", func() {
			var unlisted []string
			for _, name := range mirroredServiceFields() {
				if serviceConstructionSetter(name) == nil {
					unlisted = append(unlisted, name)
				}
			}

			Expect(unlisted).To(BeEmpty(), serviceConstructionFix)
		})

		It("list no field outside the mirrored ones and the explicit extras", func() {
			derivable := slices.Concat(mirroredServiceFields(), constructionFieldsWithoutNamesake)

			var stray []string
			for _, field := range serviceConstructionFields {
				if !slices.Contains(derivable, field.name) {
					stray = append(stray, field.name)
				}
			}

			Expect(stray).To(BeEmpty(),
				"every serviceConstructionFields entry needs a usermgmt.ServiceConfig namesake or a row in constructionFieldsWithoutNamesake")
		})

		It("classify every exported Config field exactly once", func() {
			classified := map[string]string{}
			register := func(category string, names []string) {
				for _, name := range names {
					_, twice := classified[name]
					Expect(twice).To(BeFalse(), "setup.Config.%s is classified twice", name)
					classified[name] = category
				}
			}
			for _, category := range slices.Sorted(maps.Keys(configFieldCategories)) {
				register(category, configFieldCategories[category])
			}
			register("constructs the service", serviceConstructionNames())

			fields := exportedFieldNames[setup.Config]()
			var unclassified []string
			for _, name := range fields {
				if _, ok := classified[name]; !ok {
					unclassified = append(unclassified, name)
				}
			}

			Expect(unclassified).To(BeEmpty(), classificationFix)
			Expect(classified).To(HaveLen(len(fields)), "a classified name must still be a Config field")
		})
	})
})

// serviceConstructionSetter returns the setter of the named field, or nil
// when the table does not list it.
func serviceConstructionSetter(name string) func(*setup.Config) {
	for _, field := range serviceConstructionFields {
		if field.name == name {
			return field.set
		}
	}

	return nil
}

func serviceConstructionNames() []string {
	names := make([]string, 0, len(serviceConstructionFields))
	for _, field := range serviceConstructionFields {
		names = append(names, field.name)
	}

	return names
}

// shellRefusedNames lists the service-construction fields the shell refuses:
// every one except its own inputs.
func shellRefusedNames() []string {
	var refused []string
	for _, field := range serviceConstructionFields {
		if !slices.Contains(shellOwnedServiceFields, field.name) {
			refused = append(refused, field.name)
		}
	}

	return refused
}

// specTableArgs assembles the arguments DescribeTable takes, the entry body
// first: it is variadic over any, so the body travels inside the slice.
func specTableArgs(body any, names []string) []any {
	return append([]any{body}, entryArgs(names)...)
}

// entryArgs turns field names into table entries whose argument is the name.
func entryArgs(names []string) []any {
	args := make([]any, 0, len(names))
	for _, name := range names {
		args = append(args, Entry(name, name))
	}

	return args
}

// mirroredServiceFields returns the exported Config fields that share a name
// with a usermgmt.ServiceConfig field: the convention resolveServiceConfig
// relies on when it copies a flattened field over.
func mirroredServiceFields() []string {
	serviceConfig := map[string]struct{}{}
	for _, name := range exportedFieldNames[usermgmt.ServiceConfig]() {
		serviceConfig[name] = struct{}{}
	}

	var mirrored []string
	for _, name := range exportedFieldNames[setup.Config]() {
		if _, ok := serviceConfig[name]; ok {
			mirrored = append(mirrored, name)
		}
	}

	return mirrored
}
