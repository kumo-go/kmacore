package authorization

type PermissionMenuRoles struct {
	PermissionResourceRoles
	DefaultRouterAuthorityIDs []uint `json:"defaultRouterAuthorityIds"`
}
