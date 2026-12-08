package authorization

type SysAPIResponse struct {
	Api SysApi `json:"api"`
}

type SysAPIListResponse struct {
	Apis []SysApi `json:"apis"`
}

type SysSyncApis struct {
	NewApis    []SysApi `json:"newApis"`
	DeleteApis []SysApi `json:"deleteApis"`
}
