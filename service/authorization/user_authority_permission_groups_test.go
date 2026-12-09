package authorization

import (
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-go/kmacore/model/authorization"
	"github.com/kumo-go/kmacore/model/identity"
	"github.com/kumo-go/kmacore/utils/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type userAuthorityGroupFixture struct {
	db      *gorm.DB
	catalog permissionTestCatalog
	role    authorization.SysAuthority
	user    identity.SysUser
}

func newUserAuthorityGroupFixture(t *testing.T, defaultRouter string, bindUser bool) userAuthorityGroupFixture {
	t.Helper()
	// SetUserAuthority uses KMA_DB; keep these tests sequential and let testutil restore it.
	db := testutil.NewMemoryDB(t,
		&identity.SysUser{},
		&authorization.SysUserAuthority{},
		&authorization.SysAuthority{},
		&authorization.SysApi{},
		&authorization.SysBaseMenu{},
		&authorization.SysBaseMenuParameter{},
		&authorization.SysBaseMenuBtn{},
		&authorization.SysAuthorityMenu{},
		&authorization.SysAuthorityBtn{},
		&authorization.SysPermissionGroup{},
		&authorization.SysPermissionGroupAPI{},
		&authorization.SysPermissionGroupMenu{},
		&authorization.SysPermissionGroupButton{},
		&authorization.SysAuthorityPermissionGroup{},
		&adapter.CasbinRule{},
	)
	catalog := seedPermissionCatalog(t, db)
	role := createPermissionTestRole(t, db)
	// Explicit UPDATE preserves an empty homepage despite the model's dashboard default.
	require.NoError(t, db.Model(&role).Update("default_router", defaultRouter).Error)
	currentRole := authorization.SysAuthority{AuthorityId: role.AuthorityId + 1, AuthorityName: "当前角色"}
	require.NoError(t, db.Create(&currentRole).Error)
	user := identity.SysUser{Username: "role-switch-user", AuthorityId: currentRole.AuthorityId}
	require.NoError(t, db.Create(&user).Error)
	require.NoError(t, db.Create(&authorization.SysUserAuthority{
		SysUserId: user.ID, SysAuthorityAuthorityId: currentRole.AuthorityId,
	}).Error)
	if bindUser {
		require.NoError(t, db.Create(&authorization.SysUserAuthority{
			SysUserId: user.ID, SysAuthorityAuthorityId: role.AuthorityId,
		}).Error)
	}
	return userAuthorityGroupFixture{db: db, catalog: catalog, role: role, user: user}
}

func (f userAuthorityGroupFixture) createGroup(t *testing.T, enabled, bound bool, menuID, buttonID uint) authorization.SysPermissionGroup {
	t.Helper()
	group := authorization.SysPermissionGroup{
		Name: "角色切换权限组", Code: "role-switch", Enabled: enabled, Revision: 1, BindingRevision: 1,
	}
	require.NoError(t, f.db.Create(&group).Error)
	if menuID != 0 {
		require.NoError(t, f.db.Create(&authorization.SysPermissionGroupMenu{
			PermissionGroupID: group.ID, MenuID: menuID,
		}).Error)
	}
	if buttonID != 0 {
		require.NoError(t, f.db.Create(&authorization.SysPermissionGroupButton{
			PermissionGroupID: group.ID, ButtonID: buttonID,
		}).Error)
	}
	if bound {
		require.NoError(t, f.db.Create(&authorization.SysAuthorityPermissionGroup{
			AuthorityId: f.role.AuthorityId, PermissionGroupID: group.ID,
		}).Error)
	}
	return group
}

func (f userAuthorityGroupFixture) assertAuthority(t *testing.T, want uint) {
	t.Helper()
	var stored identity.SysUser
	require.NoError(t, f.db.First(&stored, f.user.ID).Error)
	assert.Equal(t, want, stored.AuthorityId, "应只在允许切换时修改当前角色")
}

func TestPermissionGroupRejectsMissingGroup(t *testing.T) {
	f := newUserAuthorityGroupFixture(t, "report", true)
	for _, id := range []uint{0, 999} {
		_, err := permissionGroup(f.db, id)
		require.Error(t, err)
	}
}
