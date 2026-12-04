package identitymodel

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// RolesForUser returns the directly assigned roles for a user in the given domain.
func (a *Authz) RolesForUser(userID UserID, domain TenantID) ([]Role, error) {
	return a.rolesForUser(userID, domain, a.enforcer.GetRolesForUser)
}

// ImplicitRolesForUser returns all roles inherited (transitively) by the user in the domain.
func (a *Authz) ImplicitRolesForUser(userID UserID, domain TenantID) ([]Role, error) {
	return a.rolesForUser(userID, domain, a.enforcer.GetImplicitRolesForUser)
}

// rolesForUser delegates to the given casbin role getter (GetRolesForUser
// or GetImplicitRolesForUser), wraps any error as a Transient failure tagged
// with the domain, and converts the raw role strings to Role values.
func (a *Authz) rolesForUser(
	userID UserID, domain TenantID,
	getRoles func(string, ...string) ([]string, error),
) ([]Role, error) {
	if a.enforcer == nil {
		return nil, ErrEnforcerNotInitialized
	}

	roles, err := getRoles(userID.Get().String(), domain.Get())
	if err != nil {
		return nil, errorfamily.WrapTransient(err, "casbin_error", "domain="+domain.Get()).
			WithContextAny("user_id", userID)
	}

	return convertRoles(roles), nil
}

// ImplicitPermissionsForUser returns all permissions the user has in the domain,
// including those inherited through role hierarchy.
func (a *Authz) ImplicitPermissionsForUser(userID UserID, domain TenantID) ([][]string, error) {
	if a.enforcer == nil {
		return nil, ErrEnforcerNotInitialized
	}

	p, err := a.enforcer.GetImplicitPermissionsForUser(userID.Get().String(), domain.Get())
	if err != nil {
		return nil, errorfamily.WrapTransient(
			err, "casbin_error",
			"implicit permissions domain="+domain.Get(),
		).WithContextAny("user_id", userID)
	}

	return p, nil
}

// DomainsForUser returns all domains the user has roles in.
func (a *Authz) DomainsForUser(userID UserID) ([]TenantID, error) {
	if a.enforcer == nil {
		return nil, ErrEnforcerNotInitialized
	}

	d, err := a.enforcer.GetDomainsForUser(userID.Get().String())
	if err != nil {
		return nil, errorfamily.WrapTransient(err, "casbin_error", "domains for user").
			WithContextAny("user_id", userID)
	}

	filtered := make([]TenantID, 0, len(d))
	for _, dom := range d {
		if dom != "" {
			filtered = append(filtered, NewTenantID(dom))
		}
	}

	return filtered, nil
}

// RolesInAllDomains returns the directly assigned roles for a user in every
// domain [Authz.DomainsForUser] reports, keyed by domain. The wildcard domain
// ([WildcardDomain]) appears as a key when the user holds a global grant, and
// a user without grants yields a non-nil empty map.
func (a *Authz) RolesInAllDomains(userID UserID) (map[TenantID][]Role, error) {
	if a.enforcer == nil {
		return nil, ErrEnforcerNotInitialized
	}

	domains, err := a.DomainsForUser(userID)
	if err != nil {
		return nil, err
	}

	rolesByDomain := make(map[TenantID][]Role, len(domains))
	for _, domain := range domains {
		roles, err := a.RolesForUser(userID, domain)
		if err != nil {
			return nil, err
		}
		rolesByDomain[domain] = roles
	}

	return rolesByDomain, nil
}

// UsersForRole returns all user IDs that have the given role in the domain.
func (a *Authz) UsersForRole(role Role, domain TenantID) ([]string, error) {
	if a.enforcer == nil {
		return nil, ErrEnforcerNotInitialized
	}

	u, err := a.enforcer.GetUsersForRole(string(role), domain.Get())
	if err != nil {
		return nil, errorfamily.Wrapf(
			err, event.Transient, "casbin_error",
			"users for role %s domain=%s", role, domain.Get(),
		)
	}

	// The domain-scoped role manager also carries the role-to-role hierarchy
	// edges, so Casbin can report a role name as if it were a subject. Users
	// are the only valid subjects here.
	users := make([]string, 0, len(u))
	for _, subject := range u {
		if Role(subject).Valid() {
			continue
		}
		users = append(users, subject)
	}

	return users, nil
}

// RolesForActor returns the direct roles assigned to an actor in a tenant.
// Only user actors can have tenant-scoped roles in the Casbin model.
// Non-user actors (bot, system, service) return nil roles — deny by default.
func (a *Authz) RolesForActor(actorID ActorID, tenantID TenantID) ([]Role, error) {
	if actorID.Kind() != ActorUser {
		return nil, nil
	}

	uid, err := ParseUserID(actorID.Raw())
	if err != nil {
		return nil, err
	}

	return a.RolesForUser(uid, tenantID)
}

// ImplicitRolesForActor returns all roles assigned to an actor in a tenant,
// including those inherited via the g2 role hierarchy.
// Only user actors can have tenant-scoped roles in the Casbin model.
// Non-user actors (bot, system, service) return nil roles — deny by default.
func (a *Authz) ImplicitRolesForActor(actorID ActorID, tenantID TenantID) ([]Role, error) {
	if actorID.Kind() != ActorUser {
		return nil, nil
	}

	uid, err := ParseUserID(actorID.Raw())
	if err != nil {
		return nil, err
	}

	return a.ImplicitRolesForUser(uid, tenantID)
}
