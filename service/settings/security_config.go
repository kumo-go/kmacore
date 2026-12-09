package settings

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/logger"
	"github.com/kumo-go/kmacore/model/identity"
	"github.com/kumo-go/kmacore/model/settings"
	"gorm.io/gorm"
)

type SecurityConfigService struct{}

// securityConfigCache 进程内当前生效配置 热读
var securityConfigCache atomic.Value

func SetSecurityConfigCache(cfg settings.SysSecurityConfig) {
	securityConfigCache.Store(cfg)
}

func getSecurityConfigCache() settings.SysSecurityConfig {
	if v := securityConfigCache.Load(); v != nil {
		return v.(settings.SysSecurityConfig)
	}
	return settings.SysSecurityConfig{}
}

// Get 读取单行配置 不存在则按代码默认值创建并返回
func (s *SecurityConfigService) Get(ctx context.Context) (settings.SysSecurityConfig, error) {
	var cfg settings.SysSecurityConfig
	// 系统尚未初始化(未走 init 向导)或连库失败时 global.KMA_DB 为 nil
	// 此时返回代码默认配置并带错误: 调用方 Current 据此不写缓存
	// 待数据库就绪后再惰性加载真实行 同时避免对 nil 的 *gorm.DB 解引用导致 panic
	if global.KMA_DB == nil {
		return settings.DefaultSecurityConfig(), errors.New("数据库未初始化")
	}
	err := global.KMA_DB.WithContext(ctx).Where("id = ?", 1).First(&cfg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		cfg = settings.DefaultSecurityConfig()
		cfg.ID = 1
		if err = global.KMA_DB.WithContext(ctx).Create(&cfg).Error; err != nil {
			return cfg, err
		}
		return cfg, nil
	}
	return cfg, err
}

// Set 持久化配置 刷新内存缓存 密码过期由关变开时回填存量 NULL 用户
func (s *SecurityConfigService) Set(ctx context.Context, cfg settings.SysSecurityConfig) error {
	prev, err := s.Get(ctx)
	if err != nil {
		return err
	}
	cfg.KMA_MODEL = prev.KMA_MODEL
	if err = global.KMA_DB.WithContext(ctx).Save(&cfg).Error; err != nil {
		return err
	}
	SetSecurityConfigCache(cfg)
	// 密码过期由关变开 回填存量 PasswordUpdatedAt 为 NULL 的用户
	if cfg.PwdExpireEnable && !prev.PwdExpireEnable {
		now := time.Now()
		if err = global.KMA_DB.WithContext(ctx).Model(&identity.SysUser{}).
			Where("password_updated_at IS NULL").
			Update("password_updated_at", now).Error; err != nil {
			return err
		}
	}
	return nil
}

// Current 返回内存缓存当前配置 未加载则惰性 Get
func (s *SecurityConfigService) Current(ctx context.Context) settings.SysSecurityConfig {
	if v := securityConfigCache.Load(); v != nil {
		return v.(settings.SysSecurityConfig)
	}
	cfg, err := s.Get(ctx)
	if err == nil {
		SetSecurityConfigCache(cfg)
	}
	return cfg
}

// LoadAll 启动时加载配置入内存缓存
func (s *SecurityConfigService) LoadAll(ctx context.Context) {
	cfg, err := s.Get(ctx)
	if err != nil {
		logger.WithCtx(ctx).Mod("biz").Error("加载安全配置失败!")
		return
	}
	SetSecurityConfigCache(cfg)
}

// CurrentLimit 供中间件读取限流配置 返回 enable/window/count
func (s *SecurityConfigService) CurrentLimit(ctx context.Context) (enable bool, window int, count int) {
	cfg := s.Current(ctx)
	return cfg.LimitEnable, cfg.LimitWindow, cfg.LimitCount
}
