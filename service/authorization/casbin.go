package authorization

import (
	"context"
	"strconv"

	gormadapter "github.com/casbin/gorm-adapter/v3"
	_ "github.com/go-sql-driver/mysql"
	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/authorization"
	"gorm.io/gorm"
)

//@author: [piexlmax](https://github.com/piexlmax)
//@function: UpdateCasbin
//@description: 更新casbin权限
//@param: authorityId string, casbinInfos []authorization.CasbinInfo
//@return: error

type CasbinService struct{}

var CasbinServiceApp = new(CasbinService)

func (casbinService *CasbinService) UpdateCasbin(ctx context.Context, adminAuthorityID, AuthorityID uint, casbinInfos []authorization.CasbinInfo) error {
	return AuthorityPermissionServiceApp.SetDirectAPIs(ctx, adminAuthorityID, AuthorityID, casbinInfos)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: UpdateCasbinApi
//@description: API更新随动
//@param: oldPath string, newPath string, oldMethod string, newMethod string
//@return: error

func (casbinService *CasbinService) UpdateCasbinApi(ctx context.Context, oldPath, newPath, oldMethod, newMethod string) error {
	var api authorization.SysApi
	if err := global.KMA_DB.WithContext(ctx).Where("path = ? AND method = ?", oldPath, oldMethod).First(&api).Error; err != nil {
		return err
	}
	api.Path = newPath
	api.Method = newMethod
	return ApiServiceApp.UpdateApi(ctx, api)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetPolicyPathByAuthorityId
//@description: 获取权限列表
//@param: authorityId string
//@return: pathMaps []authorization.CasbinInfo

func (casbinService *CasbinService) GetPolicyPathByAuthorityId(AuthorityID uint) (pathMaps []authorization.CasbinInfo) {
	var rules []gormadapter.CasbinRule
	if global.KMA_DB.Where("ptype = 'p' AND v0 = ?", strconv.FormatUint(uint64(AuthorityID), 10)).Find(&rules).Error != nil {
		return nil
	}
	for _, rule := range rules {
		pathMaps = append(pathMaps, authorization.CasbinInfo{Path: rule.V1, Method: rule.V2})
	}
	return pathMaps
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: ClearCasbin
//@description: 清除匹配的权限
//@param: v int, p ...string
//@return: bool

func (casbinService *CasbinService) ClearCasbin(v int, p ...string) bool {
	e := authorization.GetCasbin()
	if e == nil {
		return false
	}
	success, _ := e.RemoveFilteredPolicy(v, p...)
	return success
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: RemoveFilteredPolicy
//@description: 使用数据库方法清理筛选的politicy 此方法需要调用FreshCasbin方法才可以在系统中即刻生效
//@param: db *gorm.DB, authorityId string
//@return: error

func (casbinService *CasbinService) RemoveFilteredPolicy(db *gorm.DB, authorityId string) error {
	return db.Delete(&gormadapter.CasbinRule{}, "v0 = ?", authorityId).Error
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: SyncPolicy
//@description: 同步目前数据库的policy 此方法需要调用FreshCasbin方法才可以在系统中即刻生效
//@param: db *gorm.DB, authorityId string, rules [][]string
//@return: error

func (casbinService *CasbinService) SyncPolicy(db *gorm.DB, authorityId string, rules [][]string) error {
	err := casbinService.RemoveFilteredPolicy(db, authorityId)
	if err != nil {
		return err
	}
	return casbinService.AddPolicies(db, rules)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: AddPolicies
//@description: 添加匹配的权限
//@param: v int, p ...string
//@return: bool

func (casbinService *CasbinService) AddPolicies(db *gorm.DB, rules [][]string) error {
	if len(rules) == 0 {
		return nil
	}
	var casbinRules []gormadapter.CasbinRule
	for i := range rules {
		casbinRules = append(casbinRules, gormadapter.CasbinRule{
			Ptype: "p",
			V0:    rules[i][0],
			V1:    rules[i][1],
			V2:    rules[i][2],
		})
	}
	return db.Create(&casbinRules).Error
}

func (casbinService *CasbinService) FreshCasbin() error {
	return authorization.ReloadPermissionPolicy()
}

// GetAuthoritiesByApi 获取拥有指定API权限的所有角色ID
func (casbinService *CasbinService) GetAuthoritiesByApi(ctx context.Context, path, method string) (authorityIds []uint, err error) {
	var rules []gormadapter.CasbinRule
	err = global.KMA_DB.WithContext(ctx).Where("ptype = 'p' AND v1 = ? AND v2 = ?", path, method).Find(&rules).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		id, e := strconv.Atoi(r.V0)
		if e == nil {
			authorityIds = append(authorityIds, uint(id))
		}
	}
	return authorityIds, nil
}

// SetApiAuthorities 全量覆盖某API关联的角色列表
func (casbinService *CasbinService) SetApiAuthorities(ctx context.Context, actorID uint, path, method string, authorityIds []uint, revisions []authorization.AuthorityPermissionRevision, resourceRevisions ...string) error {
	return AuthorityPermissionServiceApp.SetDirectApiRoles(ctx, actorID, path, method, authorityIds, revisions, resourceRevisions...)
}
