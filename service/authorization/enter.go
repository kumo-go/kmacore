package authorization

import (
	"github.com/kumo-go/kmacore/service/audit"
	"github.com/kumo-go/kmacore/service/data_exchange"
	"github.com/kumo-go/kmacore/service/database"
	"github.com/kumo-go/kmacore/service/dictionary"
	"github.com/kumo-go/kmacore/service/organization"
	"github.com/kumo-go/kmacore/service/scheduler"
	"github.com/kumo-go/kmacore/service/settings"
	"github.com/kumo-go/kmacore/service/skills"
)

type ServiceGroup struct {
	ApiService
	MenuService
	CasbinService
	database.InitDBService
	BaseMenuService
	AuthorityService
	organization.SysDepartmentService
	organization.SysPositionService
	DataScopeService
	audit.DataAccessLogService
	dictionary.DictionaryService
	settings.SystemConfigService
	audit.OperationRecordService
	dictionary.DictionaryDetailService
	AuthorityBtnService
	data_exchange.SysExportTemplateService
	settings.SysParamsService
	settings.SecurityConfigService
	settings.SysVersionService
	skills.SkillsService
	audit.LoginLogService
	scheduler.TimedTaskService
	PermissionGroupService
	AuthorityPermissionService
}
