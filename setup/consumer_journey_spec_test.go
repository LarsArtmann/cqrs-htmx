package setup_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/cqrs-htmx/setup/v4"
	"github.com/larsartmann/cqrs-htmx/usermgmt/v4"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/storage/v4"
	errorfamily "github.com/larsartmann/go-error-family"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specInstance is one running composition: the bundle, the SQLite database
// that holds its journal and its read model, and the server that serves it.
type specInstance struct {
	bundle *setup.Bundle
	server *httptest.Server
	db     *sql.DB
	closed bool
}

// stop closes the instance the way a process shutdown would, once: the
// server first, then the bundle, then the database.
func (in *specInstance) stop() {
	GinkgoHelper()

	if in.closed {
		return
	}
	in.closed = true

	in.server.Close()
	Expect(in.bundle.Close()).To(Succeed())
	Expect(in.db.Close()).To(Succeed())
}

// userRows is how many rows the user read model holds in the database.
func (in *specInstance) userRows() int {
	GinkgoHelper()

	var rows int
	Expect(in.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM users_view").Scan(&rows)).To(Succeed())

	return rows
}

// startCachedInstance boots a bundle on the persistence config the README
// documents (a SQLite journal and a SQLite read model) with the user view
// cache enabled. Later instances on the same file stand in for a restart.
func startCachedInstance(dbFile string) *specInstance {
	GinkgoHelper()

	db, err := sql.Open("sqlite", "file:"+dbFile)
	Expect(err).NotTo(HaveOccurred())
	db.SetMaxOpenConns(1)
	Expect(storage.SQLiteInitSchema(context.Background(), db)).To(Succeed())

	backend, err := storage.NewSQLiteBackend(db)
	Expect(err).NotTo(HaveOccurred())

	bundle, err := setup.New(setup.Config{
		EventStore:    backend.EventStore(),
		ReadModelDB:   db,
		UserViewCache: &usermgmt.ViewCacheConfig{Capacity: 64},
	})
	Expect(err).NotTo(HaveOccurred())

	mux := http.NewServeMux()
	bundle.Mount(mux)
	server := httptest.NewServer(mux)

	instance := &specInstance{bundle: bundle, server: server, db: db}
	DeferCleanup(instance.stop)

	return instance
}

var _ = Describe("A consumer composing an application with setup.New", func() {
	Describe("who configures nothing", func() {
		var server *httptest.Server

		BeforeEach(func() {
			server = mountSpecBundle(newSpecBundle(setup.Config{}))
		})

		It("gets a login page at the site root and a ready health endpoint", func() {
			login := specGet(server, "/", nil)
			Expect(login.status).To(Equal(http.StatusOK))
			Expect(login.body).To(ContainSubstring("</html>"))

			Expect(specGet(server, "/health", nil).status).To(Equal(http.StatusOK))
		})

		It("is kept out of the admin panel and the dashboard until signed in", func() {
			for _, path := range []string{"/admin/", "/dashboard/"} {
				Expect(specGet(server, path, nil).status).To(Equal(http.StatusUnauthorized), path)
			}
		})

		It("registers, is signed in, and reaches the dashboard", func() {
			cookie := specRegister(server, "first-five-minutes@example.com")

			me := specGet(server, "/auth/me", cookie)
			Expect(me.status).To(Equal(http.StatusOK))
			Expect(me.body).To(ContainSubstring("first-five-minutes@example.com"))

			Expect(specGet(server, "/dashboard/", cookie).status).To(Equal(http.StatusOK))
		})
	})

	Describe("who hardens the write path with command middleware", func() {
		var (
			spy    *specCommandSpy
			bundle *setup.Bundle
		)

		BeforeEach(func() {
			spy = &specCommandSpy{}
			bundle = newSpecBundle(setup.Config{CommandMiddleware: []command.Middleware{spy.middleware}})
		})

		register := func() error {
			_, err := bundle.Service.Register(context.Background(), usermgmt.RegisterRequest{
				Email: "middleware@example.com", DisplayName: "Middleware",
			})

			return err
		}

		It("has the middleware see every command the service dispatches", func() {
			Expect(register()).To(Succeed())

			Expect(spy.types()).To(Equal([]command.Type{identitymodel.CmdRegisterUser}))
		})

		It("can stop a write before it reaches the decider", func() {
			spy.refuseWith(errorfamily.NewRejection("spec.writes_paused", "writes are paused"))
			Expect(register()).To(MatchError(ContainSubstring("writes are paused")))

			spy.refuseWith(nil)
			Expect(register()).To(Succeed(), "the refused write must have left no user behind")
			Expect(spy.types()).To(HaveLen(2))
		})
	})

	Describe("who brands the login page with their own stylesheet", func() {
		It("sees the login page link the stylesheet it configured", func() {
			server := mountSpecBundle(newSpecBundle(setup.Config{LoginCSSPath: "/css/brand.css"}))

			Expect(specGet(server, "/", nil).body).To(ContainSubstring(`href="/css/brand.css"`))
		})

		It("is linked the documented default when the field is left unset", func() {
			server := mountSpecBundle(newSpecBundle(setup.Config{}))

			Expect(specGet(server, "/", nil).body).To(ContainSubstring(`href="/app.css"`))
		})

		It("is refused a stylesheet URL the browser would execute", func() {
			_, err := setup.New(setup.Config{LoginCSSPath: "javascript:alert(1)"})

			Expect(err).To(MatchError(ContainSubstring("root-relative path")))
		})
	})

	Describe("who serves the offline-sync scripts from their own URLs", func() {
		newSyncBundle := func(clientPath string) *setup.Bundle {
			GinkgoHelper()

			return newSpecBundle(setup.Config{
				SyncPullPath:   "/sync/pull",
				SyncPullFilter: func(*http.Request, event.Event) bool { return true },
				SyncClientPath: clientPath,
				SyncWorkerPath: "/assets/js/offline-worker.js",
			})
		}

		It("gets both scripts, public, at the paths it configured", func() {
			server := mountSpecBundle(newSyncBundle("/assets/js/offline.js"))

			client := specGet(server, "/assets/js/offline.js", nil)
			Expect(client.status).To(Equal(http.StatusOK))
			Expect(client.body).To(ContainSubstring("SharedWorker"))
			worker := specGet(server, "/assets/js/offline-worker.js", nil)
			Expect(worker.status).To(Equal(http.StatusOK))
			Expect(worker.body).To(ContainSubstring("IndexedDB"))
		})

		It("gets a script tag that follows the client path", func() {
			Expect(newSyncBundle("/assets/js/offline.js").SyncClientScriptTag()).
				To(ContainSubstring(`src="/assets/js/offline.js"`))
		})

		It("can opt the client script out with a dash without losing the worker", func() {
			bundle := newSyncBundle("-")
			server := mountSpecBundle(bundle)

			// The login page sits at "/", so an unmounted path answers with
			// that page, not with 404: the assertion is what is NOT served.
			client := specGet(server, "/assets/js/offline.js", nil)
			Expect(client.body).NotTo(ContainSubstring("SharedWorker"))
			Expect(bundle.SyncClientScriptTag()).To(BeEmpty())

			worker := specGet(server, "/assets/js/offline-worker.js", nil)
			Expect(worker.status).To(Equal(http.StatusOK))
			Expect(worker.body).To(ContainSubstring("IndexedDB"))
		})
	})

	Describe("who instruments the projection host", func() {
		It("has every processed event reported to the recorder it passes", func() {
			recorder := &specMetricsRecorder{}
			bundle := newSpecBundle(setup.Config{
				ProjectionHostOptions: []projectionhost.HostOption{projectionhost.WithMetrics(recorder)},
			})
			server := mountSpecBundle(bundle)

			specRegister(server, "metrics@example.com")

			registered := string(identitymodel.EventUserRegistered)
			Eventually(func() int { return recorder.processed(registered) }).Should(BeNumerically(">", 0))
		})
	})

	Describe("who lets the identity provider decide who is an admin", func() {
		const provider = "acme"

		var (
			policy *specRolePolicy
			server *httptest.Server
		)

		BeforeEach(func() {
			policy = &specRolePolicy{}
			server = mountSpecBundle(newSpecBundle(setup.Config{
				OAuth2: specOAuthProvider{
					email:  "provider@example.com",
					claims: map[string]any{"groups": []any{"staff", "admins"}},
				},
				OAuth2RoleMapper: policy.mapper,
			}))
		})

		adminStatus := func(cookie *http.Cookie) int {
			GinkgoHelper()

			return specGet(server, "/admin/", cookie).status
		}

		It("is signed in through the begin redirect and the provider callback", func() {
			me := specGet(server, "/auth/me", specOAuthLogin(server, provider))

			Expect(me.status).To(Equal(http.StatusOK))
			Expect(me.body).To(ContainSubstring("provider@example.com"))
		})

		It("has the mapper see exactly the claims the provider made", func() {
			specOAuthLogin(server, provider)

			logins := policy.logins()
			Expect(logins).To(HaveLen(1))
			Expect(logins[0]).To(HaveKeyWithValue("groups", []any{"staff", "admins"}))
		})

		It("gets the admin panel once the provider marks the user admin", func() {
			policy.grant(identitymodel.RoleAdmin)

			Expect(adminStatus(specOAuthLogin(server, provider))).To(Equal(http.StatusOK))
		})

		It("loses the admin panel at the next login once the provider stops marking it", func() {
			policy.grant(identitymodel.RoleAdmin)
			Expect(adminStatus(specOAuthLogin(server, provider))).To(Equal(http.StatusOK))

			policy.grant()
			Expect(adminStatus(specOAuthLogin(server, provider))).To(Equal(http.StatusForbidden))
		})
	})

	Describe("who signs in through a provider but maps no roles", func() {
		It("is signed in and kept out of the admin panel", func() {
			server := mountSpecBundle(newSpecBundle(setup.Config{
				OAuth2: specOAuthProvider{email: "plain-provider@example.com"},
			}))

			cookie := specOAuthLogin(server, "acme")
			Expect(specGet(server, "/auth/me", cookie).status).To(Equal(http.StatusOK))
			Expect(specGet(server, "/admin/", cookie).status).To(Equal(http.StatusForbidden))
		})
	})

	Describe("who keeps by-ID reads off SQL with the user view cache", func() {
		It("still lands every write in SQL, so the data survives a restart", func() {
			dbFile := filepath.Join(GinkgoT().TempDir(), "cached.sqlite")

			first := startCachedInstance(dbFile)
			specRegister(first.server, "cache@example.com")
			Expect(
				first.userRows(),
			).To(Equal(1), "a registration must be in the database as soon as it returns, not held back")
			first.stop()

			second := startCachedInstance(dbFile)
			again := specTryRegister(second.server, "cache@example.com")
			Expect(again.status).To(Equal(http.StatusConflict),
				"a user written through the cache must still exist after a restart")
		})

		It("is refused a cache that cannot hold an entry", func() {
			_, err := setup.New(setup.Config{
				ReadModelDB:   openSpecSQLite(),
				UserViewCache: &usermgmt.ViewCacheConfig{Capacity: 0},
			})

			Expect(err).To(MatchError(ContainSubstring("capacity must be positive")))
		})
	})
})
