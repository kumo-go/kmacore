package plugin

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/kumo-go/kmacore/model/dictionary"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/authorization"
)

var (
	ApiMap  = make(map[string][]authorization.SysApi)
	MenuMap = make(map[string][]authorization.SysBaseMenu)
	DictMap = make(map[string][]dictionary.SysDictionary)
	rw      sync.Mutex
)

func getPluginName() string {
	_, file, _, ok := runtime.Caller(2)
	pluginName := ""
	if ok {
		file = filepath.ToSlash(file)
		const key = "server/plugin/"
		if idx := strings.Index(file, key); idx != -1 {
			remain := file[idx+len(key):]
			parts := strings.Split(remain, "/")
			if len(parts) > 0 {
				pluginName = parts[0]
			}
		}
	}
	return pluginName
}

func RegisterApis(apis ...authorization.SysApi) {
	name := getPluginName()
	if name != "" {
		rw.Lock()
		ApiMap[name] = apis
		rw.Unlock()
	}

	err := global.KMA_DB.Transaction(func(tx *gorm.DB) error {
		for _, api := range apis {
			err := tx.Model(authorization.SysApi{}).Where("path = ? AND method = ? AND api_group = ? ", api.Path, api.Method, api.ApiGroup).FirstOrCreate(&api).Error
			if err != nil {
				zap.L().Error("注册API失败", zap.Error(err), zap.String("api", api.Path), zap.String("method", api.Method), zap.String("apiGroup", api.ApiGroup))
				return err
			}
		}
		return nil
	})
	if err != nil {
		zap.L().Error("注册API失败", zap.Error(err))
	}
}

func RegisterMenus(menus ...authorization.SysBaseMenu) {
	name := getPluginName()
	if name != "" {
		rw.Lock()
		MenuMap[name] = menus
		rw.Unlock()
	}

	if err := registerMenus(global.KMA_DB, menus...); err != nil {
		zap.L().Error("注册菜单失败", zap.Error(err))
	}
}

func registerMenus(db *gorm.DB, menus ...authorization.SysBaseMenu) error {
	if db == nil {
		return errors.New("注册菜单失败: 数据库未初始化")
	}
	if len(menus) == 0 {
		return errors.New("注册菜单失败: 菜单不能为空")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		parentMenu, err := registerMenu(tx, menus[0])
		if err != nil {
			return err
		}
		for _, menu := range menus[1:] {
			menu.ParentId = parentMenu.ID
			if _, err := registerMenu(tx, menu); err != nil {
				return err
			}
		}
		return nil
	})
}

func registerMenu(tx *gorm.DB, menu authorization.SysBaseMenu) (authorization.SysBaseMenu, error) {
	buttons := menu.MenuBtn
	menu.MenuBtn = nil
	if err := tx.Model(authorization.SysBaseMenu{}).
		Where("name = ?", menu.Name).
		FirstOrCreate(&menu).Error; err != nil {
		return menu, errors.Wrap(err, "注册菜单失败")
	}

	for _, button := range buttons {
		button.SysBaseMenuID = menu.ID
		if err := tx.Model(authorization.SysBaseMenuBtn{}).
			Where("sys_base_menu_id = ? AND name = ?", menu.ID, button.Name).
			FirstOrCreate(&button).Error; err != nil {
			return menu, fmt.Errorf("注册菜单按钮 %s 失败: %w", button.Name, err)
		}
	}

	return menu, nil
}

func RegisterDictionaries(dictionaries ...dictionary.SysDictionary) {
	name := getPluginName()
	if name != "" {
		rw.Lock()
		DictMap[name] = dictionaries
		rw.Unlock()
	}

	err := global.KMA_DB.Transaction(func(tx *gorm.DB) error {
		for _, dict := range dictionaries {
			details := dict.SysDictionaryDetails
			dict.SysDictionaryDetails = nil
			err := tx.Model(dictionary.SysDictionary{}).Where("type = ?", dict.Type).FirstOrCreate(&dict).Error
			if err != nil {
				zap.L().Error("注册字典失败", zap.Error(err), zap.String("type", dict.Type))
				return err
			}
			for _, detail := range details {
				detail.SysDictionaryID = int(dict.ID)
				err = tx.Model(dictionary.SysDictionaryDetail{}).Where("sys_dictionary_id = ? AND value = ?", dict.ID, detail.Value).FirstOrCreate(&detail).Error
				if err != nil {
					zap.L().Error("注册字典详情失败", zap.Error(err), zap.String("value", detail.Value))
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		zap.L().Error("注册字典失败", zap.Error(err))
	}
}

func Pointer[T any](in T) *T {
	return &in
}

func GetPluginData(pluginName string) ([]authorization.SysApi, []authorization.SysBaseMenu, []dictionary.SysDictionary) {
	rw.Lock()
	defer rw.Unlock()
	return ApiMap[pluginName], MenuMap[pluginName], DictMap[pluginName]
}

// PluginResources 是插件在注册阶段登记的资源定义快照。
// 默认授权由框架在插件注册完成后统一补齐，插件自身不写授权记录。
type PluginResources struct {
	Name  string
	APIs  []authorization.SysApi
	Menus []authorization.SysBaseMenu
}

// RegisteredResources 返回全部已注册插件的资源定义快照，按插件名排序，
// 供框架统一写入内置角色的默认授权。
func RegisteredResources() []PluginResources {
	rw.Lock()
	defer rw.Unlock()

	names := make(map[string]struct{}, len(ApiMap)+len(MenuMap))
	for name := range ApiMap {
		names[name] = struct{}{}
	}
	for name := range MenuMap {
		names[name] = struct{}{}
	}
	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)

	resources := make([]PluginResources, 0, len(sorted))
	for _, name := range sorted {
		resources = append(resources, PluginResources{
			Name:  name,
			APIs:  append([]authorization.SysApi(nil), ApiMap[name]...),
			Menus: append([]authorization.SysBaseMenu(nil), MenuMap[name]...),
		})
	}
	return resources
}
