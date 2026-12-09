package settings

import (
	"context"

	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/settings"
	"gorm.io/gorm/clause"
)

type SysParamsService struct{}

// CreateSysParams 创建参数记录
// Author [Mr.奇淼](https://github.com/pixelmaxQm)
func (sysParamsService *SysParamsService) CreateSysParams(ctx context.Context, sysParams *settings.SysParams) (err error) {
	err = global.KMA_DB.WithContext(ctx).Create(sysParams).Error
	return err
}

// DeleteSysParams 删除参数记录
// Author [Mr.奇淼](https://github.com/pixelmaxQm)
func (sysParamsService *SysParamsService) DeleteSysParams(ctx context.Context, ID string) (err error) {
	err = global.KMA_DB.WithContext(ctx).Delete(&settings.SysParams{}, "id = ?", ID).Error
	return err
}

// DeleteSysParamsByIds 批量删除参数记录
// Author [Mr.奇淼](https://github.com/pixelmaxQm)
func (sysParamsService *SysParamsService) DeleteSysParamsByIds(ctx context.Context, IDs []string) (err error) {
	err = global.KMA_DB.WithContext(ctx).Delete(&[]settings.SysParams{}, "id in ?", IDs).Error
	return err
}

// UpdateSysParams 更新参数记录
// Author [Mr.奇淼](https://github.com/pixelmaxQm)
func (sysParamsService *SysParamsService) UpdateSysParams(ctx context.Context, sysParams settings.SysParams) (err error) {
	err = global.KMA_DB.WithContext(ctx).Model(&settings.SysParams{}).Where("id = ?", sysParams.ID).Updates(&sysParams).Error
	return err
}

// GetSysParams 根据ID获取参数记录
// Author [Mr.奇淼](https://github.com/pixelmaxQm)
func (sysParamsService *SysParamsService) GetSysParams(ctx context.Context, ID string) (sysParams settings.SysParams, err error) {
	err = global.KMA_DB.WithContext(ctx).Where("id = ?", ID).First(&sysParams).Error
	return
}

// GetSysParamsInfoList 分页获取参数记录
// Author [Mr.奇淼](https://github.com/pixelmaxQm)
func (sysParamsService *SysParamsService) GetSysParamsInfoList(ctx context.Context, info settings.SysParamsSearch) (list []settings.SysParams, total int64, err error) {
	limit, offset := info.LimitOffset()
	// 创建db
	db := global.KMA_DB.WithContext(ctx).Model(&settings.SysParams{})
	var sysParamss []settings.SysParams
	// 如果有条件搜索 下方会自动创建搜索语句
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	if info.Name != "" {
		db = db.Where("name LIKE ?", "%"+info.Name+"%")
	}
	if info.Key != "" {
		db = db.Where(clause.Like{
			Column: clause.Column{Name: "key"},
			Value:  "%" + info.Key + "%",
		})
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&sysParamss).Error
	return sysParamss, total, err
}

// GetSysParam 根据key获取参数value
// Author [Mr.奇淼](https://github.com/pixelmaxQm)
func (sysParamsService *SysParamsService) GetSysParam(ctx context.Context, key string) (param settings.SysParams, err error) {
	err = global.KMA_DB.WithContext(ctx).Where(settings.SysParams{Key: key}).First(&param).Error
	return
}
