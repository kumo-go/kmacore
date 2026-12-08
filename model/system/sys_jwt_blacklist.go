package system

type JwtBlacklist struct {
	kgorm.KMA_MODEL
	Jwt string `gorm:"type:text;comment:jwt"`
}
