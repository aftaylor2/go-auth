package models

const (
	ScopeUsersRead   = "users:read"
	ScopeUsersCreate = "users:create"
	ScopeUsersUpdate = "users:update"
	ScopeUsersDelete = "users:delete"

	ScopeProfileRead   = "profile:read"
	ScopeProfileUpdate = "profile:update"

	ScopeAdminRead   = "admin:read"
	ScopeAdminCreate = "admin:create"
	ScopeAdminUpdate = "admin:update"
	ScopeAdminDelete = "admin:delete"
)

var DefaultUserScopes = []string{
	ScopeProfileRead,
	ScopeProfileUpdate,
}

var DefaultAdminScopes = []string{
	ScopeProfileRead,
	ScopeProfileUpdate,
	ScopeUsersRead,
	ScopeUsersCreate,
	ScopeUsersUpdate,
	ScopeUsersDelete,
	ScopeAdminRead,
	ScopeAdminCreate,
	ScopeAdminUpdate,
	ScopeAdminDelete,
}

func HasScope(userScopes []string, required string) bool {
	for _, s := range userScopes {
		if s == required {
			return true
		}
	}
	return false
}

func HasAnyScope(userScopes []string, required []string) bool {
	for _, r := range required {
		if HasScope(userScopes, r) {
			return true
		}
	}
	return false
}
