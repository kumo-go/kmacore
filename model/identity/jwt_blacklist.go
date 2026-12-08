package identity

import "github.com/kumo-go/kmacore/kgorm"

type JwtBlacklist struct {
	kgorm.KMA_MODEL
	Jwt string `gorm:"type:text;comment:jwt"`
}
