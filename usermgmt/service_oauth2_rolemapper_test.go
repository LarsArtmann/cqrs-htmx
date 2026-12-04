package usermgmt

import (
	"context"
	"slices"
	"testing"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// claimsOAuth2Stub is an OAuth2Provider stub whose user-info JSON carries a
// full claim map, the shape the bundled oauth2 provider returns.
type claimsOAuth2Stub struct{}

func (claimsOAuth2Stub) BeginLogin(_ context.Context, _, state string) (string, string, error) {
	return "https://provider.example.com/auth?state=" + state, "pkce", nil
}

func (claimsOAuth2Stub) FinishLogin(context.Context, string, string, string) ([]byte, error) {
	return []byte(`{"subject":"sub-1","email":"admin@oauth.test","email_verified":true,` +
		`"display_name":"Admin","claims":{"groups":["admins"],"email":"admin@oauth.test"}}`), nil
}

// groupRoleMapper maps the Pocket ID style "groups" claim onto roles.
func groupRoleMapper(_ context.Context, claims map[string]any) ([]Role, error) {
	groups, _ := claims["groups"].([]any)
	for _, group := range groups {
		if group == "admins" {
			return []Role{RoleAdmin}, nil
		}
	}
	return nil, nil
}

// globalRoles returns the user's directly assigned roles in the "*" domain,
// the state the admin panel's default authorizer reads.
func globalRoles(t *testing.T, svc *Service, userID UserID) []Role {
	t.Helper()
	roles, err := svc.Authz().RolesForUser(userID, identitymodel.NewTenantID(identitymodel.WildcardDomain))
	if err != nil {
		t.Fatalf("RolesForUser: %v", err)
	}
	slices.Sort(roles)
	return roles
}

func sortedRoles(roles ...Role) []Role {
	out := slices.Clone(roles)
	slices.Sort(out)
	return out
}

func loginAndRoles(t *testing.T, ctx context.Context, svc *Service) (UserID, []Role) {
	t.Helper()
	resp, err := runTestOAuth2Login(ctx, svc, "idp")
	if err != nil {
		t.Fatalf("FinishOAuthLogin: %v", err)
	}
	return resp.User.ID, globalRoles(t, svc, resp.User.ID)
}

func TestOAuth2RoleMapper_GroupsGrantAdmin(t *testing.T) {
	svc, err := NewService(ServiceConfig{OAuth2: claimsOAuth2Stub{}, OAuth2RoleMapper: groupRoleMapper})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()

	_, roles := loginAndRoles(t, context.Background(), svc)
	want := sortedRoles(RoleViewer, RoleUser, RoleAdmin)
	if !slices.Equal(roles, want) {
		t.Fatalf("roles = %v, want %v", roles, want)
	}
	if has, err := svc.HasAdminGrant(identitymodel.NewTenantID(identitymodel.WildcardDomain)); err != nil || !has {
		t.Fatalf("HasAdminGrant = %v, %v; want true", has, err)
	}
}

func TestOAuth2RoleMapper_WithoutMapperKeepsFirstLoginRoles(t *testing.T) {
	svc, err := NewService(ServiceConfig{OAuth2: claimsOAuth2Stub{}})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()

	_, roles := loginAndRoles(t, context.Background(), svc)
	if want := sortedRoles(RoleViewer, RoleUser); !slices.Equal(roles, want) {
		t.Fatalf("roles = %v, want %v", roles, want)
	}
}

func TestOAuth2RoleMapper_DemotesWhenGroupDisappears(t *testing.T) {
	svc, err := NewService(ServiceConfig{OAuth2: claimsOAuth2Stub{}, OAuth2RoleMapper: groupRoleMapper})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()
	ctx := context.Background()

	userID, roles := loginAndRoles(t, ctx, svc)
	if !slices.Contains(roles, RoleAdmin) {
		t.Fatalf("first login roles = %v, want admin", roles)
	}

	// The IdP drops the user from the group: the mapper now yields nothing.
	svc.oauth2Svc.roleMapper = func(context.Context, map[string]any) ([]Role, error) {
		return nil, nil
	}
	if _, roles = loginAndRoles(t, ctx, svc); !slices.Equal(roles, sortedRoles(RoleViewer, RoleUser)) {
		t.Fatalf("roles after demotion = %v, want plain user", roles)
	}
}

func TestOAuth2RoleMapper_MapperErrorLeavesRolesUnchanged(t *testing.T) {
	svc, err := NewService(ServiceConfig{OAuth2: claimsOAuth2Stub{}, OAuth2RoleMapper: groupRoleMapper})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()
	ctx := context.Background()

	_, _ = loginAndRoles(t, ctx, svc)

	svc.oauth2Svc.roleMapper = func(context.Context, map[string]any) ([]Role, error) {
		return nil, errorfamily.NewTransient("test.mapper", "mapper down")
	}
	resp, err := runTestOAuth2Login(ctx, svc, "idp")
	if err != nil {
		t.Fatalf("login with failing mapper: %v", err)
	}
	if resp.Session == nil {
		t.Fatal("login with failing mapper issued no session")
	}
	if roles := globalRoles(t, svc, resp.User.ID); !slices.Equal(roles, sortedRoles(RoleViewer, RoleUser, RoleAdmin)) {
		t.Fatalf("roles = %v, want unchanged admin grant", roles)
	}
}

func TestOAuth2RoleMapper_UnknownRoleLeavesRolesUnchanged(t *testing.T) {
	svc, err := NewService(ServiceConfig{
		OAuth2: claimsOAuth2Stub{},
		OAuth2RoleMapper: func(context.Context, map[string]any) ([]Role, error) {
			return []Role{"wizard"}, nil
		},
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()

	_, roles := loginAndRoles(t, context.Background(), svc)
	if want := sortedRoles(RoleViewer, RoleUser); !slices.Equal(roles, want) {
		t.Fatalf("roles = %v, want %v", roles, want)
	}
}

func TestOAuth2RoleMapper_UnchangedMappingWritesNoEvent(t *testing.T) {
	svc, err := NewService(ServiceConfig{OAuth2: claimsOAuth2Stub{}, OAuth2RoleMapper: groupRoleMapper})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()
	ctx := context.Background()

	userID, _ := loginAndRoles(t, ctx, svc)
	before := countGlobalMembershipEvents(t, ctx, svc, userID)
	if before != 1 {
		t.Fatalf("global membership events after first login = %d, want 1", before)
	}
	if _, err := runTestOAuth2Login(ctx, svc, "idp"); err != nil {
		t.Fatalf("second login: %v", err)
	}
	if after := countGlobalMembershipEvents(t, ctx, svc, userID); after != before {
		t.Fatalf("membership events grew from %d to %d on an unchanged mapping", before, after)
	}
}

func TestOAuth2RoleMapper_NeverTouchesTenantMemberships(t *testing.T) {
	svc, err := NewService(ServiceConfig{OAuth2: claimsOAuth2Stub{}, OAuth2RoleMapper: groupRoleMapper})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()
	ctx := context.Background()

	userID, _ := loginAndRoles(t, ctx, svc)
	tenant := identitymodel.NewTenantID("acme")
	if err := svc.GrantRoles(ctx, ActorIDFromUser(userID), tenant, []Role{RoleOwner}); err != nil {
		t.Fatalf("GrantRoles: %v", err)
	}
	if _, err := runTestOAuth2Login(ctx, svc, "idp"); err != nil {
		t.Fatalf("second login: %v", err)
	}
	roles, err := svc.Authz().RolesForUser(userID, tenant)
	if err != nil || !slices.Equal(roles, []Role{RoleOwner}) {
		t.Fatalf("tenant roles = %v, %v; want [owner]", roles, err)
	}
}

func TestOAuth2RoleMapper_MapperReceivesProviderClaims(t *testing.T) {
	var got map[string]any
	svc, err := NewService(ServiceConfig{
		OAuth2: claimsOAuth2Stub{},
		OAuth2RoleMapper: func(_ context.Context, claims map[string]any) ([]Role, error) {
			got = claims
			return nil, nil
		},
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	defer svc.Close()

	if _, err := runTestOAuth2Login(context.Background(), svc, "idp"); err != nil {
		t.Fatalf("login: %v", err)
	}
	groups, ok := got["groups"].([]any)
	if !ok || len(groups) != 1 || groups[0] != "admins" {
		t.Fatalf("mapper claims = %#v, want groups [admins]", got)
	}
}

// countGlobalMembershipEvents counts the events on the user's global ("*")
// membership stream: the honest signal for "did this login write a grant?".
func countGlobalMembershipEvents(t *testing.T, ctx context.Context, svc *Service, userID UserID) int {
	t.Helper()
	journal, ok := svc.store.(interface {
		ReadAll(context.Context) ([]event.Event, error)
	})
	if !ok {
		t.Fatal("event store cannot enumerate its journal")
	}
	events, err := journal.ReadAll(ctx)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	stream := identitymodel.DeriveMembershipID(ActorIDFromUser(userID), identitymodel.NewTenantID(identitymodel.WildcardDomain))
	count := 0
	for _, evt := range events {
		if evt.StreamID().Get() == stream.Get() {
			count++
		}
	}
	return count
}
