package authorization

import (
	"github.com/kumo-go/kmacore/service/audit"
	"github.com/kumo-go/kmacore/service/codegen"
	"github.com/kumo-go/kmacore/service/data_exchange"
	"github.com/kumo-go/kmacore/service/database"
	"github.com/kumo-go/kmacore/service/diagnostics"
	"github.com/kumo-go/kmacore/service/dictionary"
	"github.com/kumo-go/kmacore/service/identity"
	"github.com/kumo-go/kmacore/service/organization"
	"github.com/kumo-go/kmacore/service/scheduler"
	"github.com/kumo-go/kmacore/service/settings"
	"github.com/kumo-go/kmacore/service/skills"
)

type ServiceGroup struct {
	identity.JwtService
	ApiService
	MenuService
	identity.UserService
	CasbinService
	database.InitDBService
	codegen.AutoCodeService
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
	AutoCodePlugin   autoCodePlugin
	AutoCodePackage  autoCodePackage
	AutoCodeHistory  autoCodeHistory
	AutoCodeTemplate autoCodeTemplate
	diagnostics.SysErrorService
	audit.LoginLogService
	identity.ApiTokenService
	scheduler.TimedTaskService
	diagnostics.LogViewerService
	PermissionGroupService
	AuthorityPermissionService
}
