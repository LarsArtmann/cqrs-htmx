package identitymodel

import (
	"errors"
	"slices"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// TestAddPolicy_RejectsUnknownVocabulary keeps junk out of the enforcer: the
// imperative write path refuses an Action or Effect nothing ever checks.
func TestAddPolicy_RejectsUnknownVocabulary(t *testing.T) {
	tests := []struct {
		name string
		p    Policy
		want string
	}{
		{
			name: "unknown action",
			p: Policy{
				Subject: RoleUser,
				Domain:  "tenant1",
				Object:  "resource",
				Action:  Action("exec"),
				Effect:  EffectAllow,
			},
			want: "identitymodel.policy.unknown_action",
		},
		{
			name: "unknown effect",
			p: Policy{
				Subject: RoleUser,
				Domain:  "tenant1",
				Object:  "resource",
				Action:  ActionRead,
				Effect:  Effect("maybe"),
			},
			want: "identitymodel.policy.unknown_effect",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, err := NewAuthz()
			if err != nil {
				t.Fatalf("NewAuthz: %v", err)
			}

			err = a.AddPolicy(tt.p)
			if err == nil {
				t.Fatal("expected a rejection for an unknown vocabulary value")
			}

			if fam := errorfamily.Classify(err); fam != errorfamily.Rejection {
				t.Fatalf("error family = %v, want Rejection", fam)
			}

			if code := errorfamily.Code(err); code != tt.want {
				t.Fatalf("error code = %q, want %q", code, tt.want)
			}
		})
	}
}

// TestAddGroupPolicy_RejectsUnknownRole keeps junk out of the enforcer: the
// imperative write path refuses a role nothing ever checks.
func TestAddGroupPolicy_RejectsUnknownRole(t *testing.T) {
	a, err := NewAuthz()
	if err != nil {
		t.Fatalf("NewAuthz: %v", err)
	}

	err = a.AddGroupPolicy(GroupPolicy{Subject: "user1", Role: Role("admmin"), Domain: "tenant1"})
	if err == nil {
		t.Fatal("expected a rejection for an unknown role")
	}

	if fam := errorfamily.Classify(err); fam != errorfamily.Rejection {
		t.Fatalf("error family = %v, want Rejection", fam)
	}

	if code := errorfamily.Code(err); code != "identitymodel.policy.unknown_role" {
		t.Fatalf("error code = %q, want identitymodel.policy.unknown_role", code)
	}
}

// TestImperativeWrites_AcceptValidVocabulary pins that declared vocabulary
// values still pass the imperative write paths.
func TestImperativeWrites_AcceptValidVocabulary(t *testing.T) {
	a, err := NewAuthz()
	if err != nil {
		t.Fatalf("NewAuthz: %v", err)
	}

	err = a.AddPolicy(
		Policy{Subject: RoleUser, Domain: "tenant1", Object: "resource", Action: ActionRead, Effect: EffectAllow},
	)
	if err != nil {
		t.Fatalf("AddPolicy with valid vocabulary: %v", err)
	}

	err = a.AddGroupPolicy(GroupPolicy{Subject: "user1", Role: RoleUser, Domain: "tenant1"})
	if err != nil {
		t.Fatalf("AddGroupPolicy with a valid role: %v", err)
	}
}

// TestProjectionWritePaths_StayPermissive pins the projection contract on
// purpose: replay accepts whatever the journal carries, so a vocabulary value
// declared after the event was written still replays.
func TestProjectionWritePaths_StayPermissive(t *testing.T) {
	a, err := NewAuthz()
	if err != nil {
		t.Fatalf("NewAuthz: %v", err)
	}

	err = a.ApplyGroupPolicy(GroupPolicy{Subject: "user1", Role: Role("custom_role"), Domain: "tenant1"})
	if err != nil {
		t.Fatalf("ApplyGroupPolicy with a custom role: %v", err)
	}

	err = a.Apply(PolicyUpdate{AddPolicies: []Policy{
		{Subject: RoleUser, Domain: "tenant1", Object: "resource", Action: Action("exec"), Effect: EffectAllow},
	}})
	if err != nil {
		t.Fatalf("Apply with an unknown action: %v", err)
	}
}

// TestRolesInAllDomains_AcrossDomains proves the map covers every domain the
// user holds grants in, including the wildcard domain for a global grant.
func TestRolesInAllDomains_AcrossDomains(t *testing.T) {
	a, err := NewAuthz()
	if err != nil {
		t.Fatalf("NewAuthz: %v", err)
	}

	uid := GenerateUserID()
	subject := uid.Get().String()
	grants := []GroupPolicy{
		{Subject: subject, Role: RoleViewer, Domain: "tenantA"},
		{Subject: subject, Role: RoleAdmin, Domain: "tenantB"},
		{Subject: subject, Role: RoleSuperAdmin, Domain: WildcardDomain},
	}
	for _, g := range grants {
		if err := a.ApplyGroupPolicy(g); err != nil {
			t.Fatalf("ApplyGroupPolicy(%v): %v", g, err)
		}
	}

	got, err := a.RolesInAllDomains(uid)
	if err != nil {
		t.Fatalf("RolesInAllDomains: %v", err)
	}

	want := map[TenantID][]Role{
		NewTenantID("tenantA"):      {RoleViewer},
		NewTenantID("tenantB"):      {RoleAdmin},
		NewTenantID(WildcardDomain): {RoleSuperAdmin},
	}
	if len(got) != len(want) {
		t.Fatalf("domains = %v, want %v", got, want)
	}
	for domain, wantRoles := range want {
		gotRoles := slices.Clone(got[domain])
		slices.Sort(gotRoles)
		if !slices.Equal(gotRoles, wantRoles) {
			t.Fatalf("roles in %s = %v, want %v", domain.Get(), gotRoles, wantRoles)
		}
	}
}

// TestRolesInAllDomains_NoGrants pins that a user without grants yields an
// empty non-nil map, not nil.
func TestRolesInAllDomains_NoGrants(t *testing.T) {
	a, err := NewAuthz()
	if err != nil {
		t.Fatalf("NewAuthz: %v", err)
	}

	got, err := a.RolesInAllDomains(GenerateUserID())
	if err != nil {
		t.Fatalf("RolesInAllDomains: %v", err)
	}

	if got == nil {
		t.Fatal("expected a non-nil empty map for a user without grants")
	}
	if len(got) != 0 {
		t.Fatalf("expected an empty map, got %v", got)
	}
}

// TestRolesInAllDomains_UninitializedEnforcer guards against a nil enforcer
// like the other role readers.
func TestRolesInAllDomains_UninitializedEnforcer(t *testing.T) {
	a := &Authz{}
	_, err := a.RolesInAllDomains(GenerateUserID())
	if !errors.Is(err, ErrEnforcerNotInitialized) {
		t.Fatalf("expected ErrEnforcerNotInitialized, got %v", err)
	}
}
