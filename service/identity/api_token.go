package identity

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/identity"
	"github.com/kumo-go/kutils/timeutil"
)

type ApiTokenService struct{}

func (apiVersion *ApiTokenService) CreateApiToken(ctx context.Context, apiToken identity.SysApiToken, days int) (string, error) {
	var user identity.SysUser
	if err := global.KMA_DB.WithContext(ctx).Preload("Authorities").Where("id = ?", apiToken.UserID).First(&user).Error; err != nil {
		return "", errors.New("用户不存在")
	}

	hasAuth := false
	for _, auth := range user.Authorities {
		if auth.AuthorityId == apiToken.AuthorityID {
			hasAuth = true
			break
		}
	}
	if !hasAuth && user.AuthorityId != apiToken.AuthorityID {
		return "", errors.New("用户不具备该角色权限")
	}

	j := &identity.JWT{SigningKey: []byte(global.KMA_CONFIG.JWT.SigningKey)} // 唯一不同的部分是过期时间

	expireTime := time.Duration(days) * 24 * time.Hour
	if days == -1 {
		expireTime = 100 * 365 * 24 * time.Hour
	}

	bf, _ := timeutil.ParseDuration(global.KMA_CONFIG.JWT.BufferTime)

	claims := identity.CustomClaims{
		BaseClaims: identity.BaseClaims{
			UUID:        user.UUID,
			ID:          user.ID,
			Username:    user.Username,
			NickName:    user.NickName,
			AuthorityId: apiToken.AuthorityID,
			UserType:    user.GetUserType(),
		},
		BufferTime: int64(bf / time.Second), // 缓冲时间
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{"KMA"},
			NotBefore: jwt.NewNumericDate(time.Now().Add(-1000)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expireTime)),
			Issuer:    global.KMA_CONFIG.JWT.Issuer,
		},
	}

	token, err := j.CreateToken(claims)
	if err != nil {
		return "", err
	}

	apiToken.Token = token
	apiToken.Status = true
	apiToken.ExpiresAt = time.Now().Add(expireTime)
	err = global.KMA_DB.WithContext(ctx).Create(&apiToken).Error
	return token, err
}

func (apiVersion *ApiTokenService) GetApiTokenList(ctx context.Context, info identity.SysApiTokenSearch) (list []identity.SysApiToken, total int64, err error) {
	limit, offset := info.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(&identity.SysApiToken{})

	db = db.Preload("User")

	if info.UserID != 0 {
		db = db.Where("user_id = ?", info.UserID)
	}
	if info.Status != nil {
		db = db.Where("status = ?", *info.Status)
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}
	err = db.Limit(limit).Offset(offset).Order("created_at desc").Find(&list).Error
	return list, total, err
}

func (apiVersion *ApiTokenService) DeleteApiToken(ctx context.Context, id uint) error {
	var apiToken identity.SysApiToken
	err := global.KMA_DB.WithContext(ctx).First(&apiToken, id).Error
	if err != nil {
		return err
	}

	jwtService := JwtService{}
	err = jwtService.JsonInBlacklist(ctx, identity.JwtBlacklist{Jwt: apiToken.Token})
	if err != nil {
		return err
	}

	return global.KMA_DB.WithContext(ctx).Model(&apiToken).Update("status", false).Error
}
