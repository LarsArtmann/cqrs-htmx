package identitymodel

// Action represents an authorization action verb (e.g. "read", "execute").
type Action string

const (
	ActionExecute Action = "execute"
	ActionRead    Action = "read"
	ActionAll     Action = "*"
)

// Valid reports whether a is one of the declared Action constants. The
// imperative write path ([Authz.AddPolicy]) refuses an action that is not
// valid; the projection write path ([Authz.Apply]) accepts whatever the
// journal carries.
func (a Action) Valid() bool {
	switch a {
	case ActionExecute, ActionRead, ActionAll:
		return true
	}

	return false
}

// Effect represents the outcome of a policy rule: allow or deny.
type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

// Valid reports whether e is one of the declared Effect constants. The
// imperative write path ([Authz.AddPolicy]) refuses an effect that is not
// valid; the projection write path ([Authz.Apply]) accepts whatever the
// journal carries.
func (e Effect) Valid() bool {
	switch e {
	case EffectAllow, EffectDeny:
		return true
	}

	return false
}

// Role is a named role used in RBAC group policies.
//
// Roles live in one of two namespaces: global roles granted in
// [WildcardDomain] — super_admin and the admin panel's bootstrap admin (see
// [AdminRoles]) — and tenant roles granted in a single tenant domain (see
// [AssignableRoles]; super_admin is global-only).
type Role string

const (
	RoleSuperAdmin Role = "super_admin"
	RoleAdmin      Role = "admin"
	RoleUser       Role = "user"
	RoleViewer     Role = "viewer"
	RoleOwner      Role = "owner"
)

// Valid reports whether r is one of the declared Role constants. The
// imperative write path ([Authz.AddGroupPolicy]) refuses a role that is not
// valid; the projection write paths ([Authz.Apply], [Authz.ApplyGroupPolicy])
// accept whatever the journal carries.
func (r Role) Valid() bool {
	switch r {
	case RoleSuperAdmin, RoleAdmin, RoleUser, RoleViewer, RoleOwner:
		return true
	}

	return false
}

// AssignableRoles returns the roles that can be granted to a member within a
// tenant — i.e. every role except super_admin, which is global-only.
func AssignableRoles() []Role {
	return []Role{RoleViewer, RoleUser, RoleAdmin, RoleOwner}
}

// WildcardDomain is the authorization domain that matches every tenant. Global
// grants — super_admin, the admin panel's bootstrap admin — live here rather
// than in a tenant domain, so one grant covers the whole installation.
const WildcardDomain = "*"

// AdminRoles returns the roles that confer administrative access, most
// privileged first. It is the single vocabulary the admin panel and the
// bootstrap diagnostic agree on.
func AdminRoles() []Role {
	return []Role{RoleSuperAdmin, RoleAdmin}
}

// Policy defines a single RBAC rule: who can do what, with an allow/deny effect.
type Policy struct {
	Subject Role
	Domain  string
	Object  string
	Action  Action
	Effect  Effect
}

// GroupPolicy assigns a Role to a Subject (typically a user ID) within a Domain.
type GroupPolicy struct {
	Subject string
	Role    Role
	Domain  string
}

// EnforceResult contains the outcome of an EnforceEx call, including matched rules.
type EnforceResult struct {
	Allowed      bool
	MatchedRules []string
	Subject      string
	Domain       string
	Object       string
	Action       Action
}

// PolicyUpdate is a batch of policy and group changes applied atomically:
// if one operation fails, every already-applied operation is rolled back.
type PolicyUpdate struct {
	AddGroups      []GroupPolicy
	RemoveGroups   []GroupPolicy
	AddPolicies    []Policy
	RemovePolicies []Policy
}

// EnforcerConfig controls the initial model, policies, and groups for NewAuthz.
type EnforcerConfig struct {
	ModelString string
	Policies    []Policy
	Groups      []GroupPolicy
}
