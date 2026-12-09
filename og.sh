
#!/usr/bin/env bash
set -euo pipefail

# Create domain directories.
mkdir -p \
    service/authorization \
    service/identity \
    service/organization \
    service/audit \
    service/dictionary \
    service/diagnostics \
    service/scheduler \
    service/settings \
    service/database \
    service/codegen \
    service/data_exchange \
    service/skills

# authorization
git mv service/system/enter.go service/authorization/enter.go
git mv service/system/sys_api.go service/authorization/api.go
git mv service/system/sys_api_catalog_cleanup.go service/authorization/api_catalog_cleanup.go
git mv service/system/sys_api_catalog_cleanup_test.go service/authorization/api_catalog_cleanup_test.go
git mv service/system/sys_authority.go service/authorization/authority.go
git mv service/system/sys_authority_btn.go service/authorization/authority_btn.go
git mv service/system/sys_authority_permissions.go service/authorization/authority_permissions.go
git mv service/system/sys_authority_permissions_resolver.go service/authorization/authority_permissions_resolver.go
git mv service/system/sys_authority_permissions_reverse.go service/authorization/authority_permissions_reverse.go
git mv service/system/sys_authority_permissions_store.go service/authorization/authority_permissions_store.go
git mv service/system/sys_authority_permissions_store_test.go service/authorization/authority_permissions_store_test.go
git mv service/system/sys_base_menu.go service/authorization/base_menu.go
git mv service/system/sys_casbin.go service/authorization/casbin.go
git mv service/system/data_scope.go service/authorization/data_scope.go
git mv service/system/sys_menu.go service/authorization/menu.go
git mv service/system/sys_permission_group.go service/authorization/permission_group.go
git mv service/system/sys_permission_group_service.go service/authorization/permission_group_service.go
git mv service/system/sys_permission_resource_snapshot.go service/authorization/permission_resource_snapshot.go
git mv service/system/sys_permission_resource_versions.go service/authorization/permission_resource_versions.go
git mv service/system/sys_user_authority_permission_groups_test.go service/authorization/user_authority_permission_groups_test.go

# identity
git mv service/system/sys_user.go service/identity/user.go
git mv service/system/jwt_black_list.go service/identity/jwt_black_list.go
git mv service/system/sys_api_token.go service/identity/api_token.go
git mv service/system/security_lock.go service/identity/security_lock.go
git mv service/system/security_lock_test.go service/identity/security_lock_test.go
git mv service/system/sys_user_password_policy_test.go service/identity/user_password_policy_test.go

# organization
git mv service/system/sys_department.go service/organization/department.go
git mv service/system/sys_department_test.go service/organization/department_test.go
git mv service/system/sys_position.go service/organization/position.go

# audit
git mv service/system/sys_data_access_log.go service/audit/data_access_log.go
git mv service/system/sys_login_log.go service/audit/login_log.go
git mv service/system/sys_operation_record.go service/audit/operation_record.go

# dictionary
git mv service/system/sys_dictionary.go service/dictionary/dictionary.go
git mv service/system/sys_dictionary_detail.go service/dictionary/dictionary_detail.go

# diagnostics
git mv service/system/sys_error.go service/diagnostics/error.go
git mv service/system/sys_log_viewer.go service/diagnostics/log_viewer.go
git mv service/system/sys_log_viewer_test.go service/diagnostics/log_viewer_test.go

# scheduler
git mv service/system/sys_timed_task.go service/scheduler/timed_task.go
git mv service/system/sys_timed_task_http.go service/scheduler/timed_task_http.go
git mv service/system/sys_timed_task_http_test.go service/scheduler/timed_task_http_test.go
git mv service/system/sys_timed_task_runner.go service/scheduler/timed_task_runner.go
git mv service/system/sys_timed_task_runner_test.go service/scheduler/timed_task_runner_test.go
git mv service/system/sys_timed_task_test.go service/scheduler/timed_task_test.go

# settings
git mv service/system/sys_params.go service/settings/params.go
git mv service/system/sys_security_config.go service/settings/security_config.go
git mv service/system/sys_security_config_test.go service/settings/security_config_test.go
git mv service/system/sys_system.go service/settings/system.go
git mv service/system/sys_version.go service/settings/version.go

# database initialization
git mv service/system/sys_initdb.go service/database/init.go
git mv service/system/sys_initdb_dm.go service/database/init_dm.go
git mv service/system/sys_initdb_kingbase.go service/database/init_kingbase.go
git mv service/system/sys_initdb_mssql.go service/database/init_mssql.go
git mv service/system/sys_initdb_mysql.go service/database/init_mysql.go
git mv service/system/sys_initdb_pgsql.go service/database/init_pgsql.go
git mv service/system/sys_initdb_sqlite.go service/database/init_sqlite.go
git mv service/system/sys_initdb_domestic_test.go service/database/init_domestic_test.go

# codegen
git mv service/system/auto_code_history.go service/codegen/history.go
git mv service/system/auto_code_llm.go service/codegen/llm.go
git mv service/system/auto_code_mcp.go service/codegen/mcp.go
git mv service/system/auto_code_package.go service/codegen/package.go
git mv service/system/auto_code_package_test.go service/codegen/package_test.go
git mv service/system/auto_code_persistence.go service/codegen/persistence.go
git mv service/system/auto_code_persistence_test.go service/codegen/persistence_test.go
git mv service/system/auto_code_plugin.go service/codegen/plugin.go
git mv service/system/auto_code_plugin_gorm_template_test.go service/codegen/plugin_gorm_template_test.go
git mv service/system/auto_code_plugin_security_test.go service/codegen/plugin_security_test.go
git mv service/system/auto_code_task.go service/codegen/task.go
git mv service/system/auto_code_task_test.go service/codegen/task_test.go
git mv service/system/auto_code_template.go service/codegen/template.go
git mv service/system/auto_code_template_test.go service/codegen/template_test.go
git mv service/system/auto_code_ast_security_test.go service/codegen/ast_security_test.go
git mv service/system/auto_code_injection_test.go service/codegen/injection_test.go
git mv service/system/sys_auto_code_domestic_test.go service/codegen/database_domestic_test.go
git mv service/system/sys_auto_code_interface.go service/codegen/database.go
git mv service/system/sys_auto_code_mssql.go service/codegen/database_mssql.go
git mv service/system/sys_auto_code_mysql.go service/codegen/database_mysql.go
git mv service/system/sys_auto_code_oracle.go service/codegen/database_oracle.go
git mv service/system/sys_auto_code_pgsql.go service/codegen/database_pgsql.go
git mv service/system/sys_auto_code_sqlite.go service/codegen/database_sqlite.go

# data exchange
git mv service/system/sys_export_template.go service/data_exchange/export_template.go

# skills
git mv service/system/sys_skills.go service/skills/skills.go

# Remove the old system directory after all files have been moved.
rmdir service/system

echo "service 目录迁移完成"
