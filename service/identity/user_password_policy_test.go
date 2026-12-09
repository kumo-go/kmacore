package identity

import (
	"context"
	"testing"

	"github.com/kumo-go/kmacore/model/identity"
	msettings "github.com/kumo-go/kmacore/model/settings"
	setting "github.com/kumo-go/kmacore/model/settings"
	"github.com/kumo-go/kmacore/service/settings"
	"github.com/kumo-go/kmacore/utils/testutil"
	"github.com/kumo-go/kutils/hashutil"
)

func TestUserServiceRegisterSnapshotsForcePasswordChangePolicy(t *testing.T) {
	tests := []struct {
		name  string
		force bool
	}{
		{name: "enabled", force: true},
		{name: "disabled", force: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := testutil.NewMemoryDB(t, &identity.SysUser{})
			settings.SetSecurityConfigCache(setting.SysSecurityConfig{ForceNewUserChangePassword: tt.force})
			t.Cleanup(func() { settings.SetSecurityConfigCache(msettings.DefaultSecurityConfig()) })

			created, err := UserServiceApp.Register(context.Background(), identity.SysUser{
				Username: "new-user",
				Password: "initial-password",
			})
			if err != nil {
				t.Fatal(err)
			}
			if created.MustChangePassword != tt.force {
				t.Fatalf("created.MustChangePassword = %v, want %v", created.MustChangePassword, tt.force)
			}

			var stored identity.SysUser
			if err = db.First(&stored, created.ID).Error; err != nil {
				t.Fatal(err)
			}
			if stored.MustChangePassword != tt.force {
				t.Fatalf("stored.MustChangePassword = %v, want %v", stored.MustChangePassword, tt.force)
			}
		})
	}
}

func TestUserServiceChangePasswordClearsMustChangePassword(t *testing.T) {
	db := testutil.NewMemoryDB(t, &identity.SysUser{})
	user := identity.SysUser{
		Username:           "pending-user",
		Password:           hashutil.BcryptHash("old-password"),
		MustChangePassword: true,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}

	err := UserServiceApp.ChangePassword(
		context.Background(),
		&identity.SysUser{KMA_MODEL: user.KMA_MODEL, Password: "old-password"},
		"new-password",
	)
	if err != nil {
		t.Fatal(err)
	}

	var stored identity.SysUser
	if err = db.First(&stored, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.MustChangePassword {
		t.Fatal("MustChangePassword remained true after self-service password change")
	}
}

func TestUserServiceResetPasswordPreservesMustChangePassword(t *testing.T) {
	db := testutil.NewMemoryDB(t, &identity.SysUser{})
	user := identity.SysUser{
		Username:           "reset-user",
		Password:           hashutil.BcryptHash("old-password"),
		MustChangePassword: true,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}

	if err := UserServiceApp.ResetPassword(context.Background(), user.ID, "reset-password"); err != nil {
		t.Fatal(err)
	}

	var stored identity.SysUser
	if err := db.First(&stored, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !stored.MustChangePassword {
		t.Fatal("ResetPassword changed MustChangePassword, want it preserved")
	}
}
