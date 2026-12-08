package authorization

type SysAuthorityResponse struct {
	Authority SysAuthority `json:"authority"`
}

type SysAuthorityCopyResponse struct {
	Authority      SysAuthority `json:"authority"`
	OldAuthorityId uint         `json:"oldAuthorityId"` // 旧角色ID
}
