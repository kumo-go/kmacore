#!/usr/bin/env bash
#
# Archive api/v1/system handlers into business-domain directories.
# Filesystem-only: no package declarations, imports, handlers, routes, or service wiring are edited.
#
# Run from the repository root:
#   bash /path/to/archive_api_dirs.sh
#
set -euo pipefail

ROOT="$(pwd)"
SYSTEM_DIR="$ROOT/api/v1/system"

if [[ ! -d "$SYSTEM_DIR" || ! -f "$ROOT/go.mod" ]]; then
  echo "error: run this script from the repository root (api/v1/system and go.mod must exist)." >&2
  exit 1
fi

move_file() {
  local src="$1"
  local dst="$2"

  if [[ ! -f "$src" ]]; then
    echo "skip (not found): ${src#"$ROOT"/}"
    return
  fi
  if [[ -e "$dst" ]]; then
    echo "error: destination already exists: ${dst#"$ROOT"/}" >&2
    exit 1
  fi

  mkdir -p "$(dirname "$dst")"
  if git -C "$ROOT" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    git -C "$ROOT" mv -- "$src" "$dst"
  else
    mv -- "$src" "$dst"
  fi
  echo "moved: ${src#"$ROOT"/} -> ${dst#"$ROOT"/}"
}

for domain in identity authorization organization audit settings dictionary database scheduler codegen data_exchange diagnostics skills; do
  mkdir -p "$ROOT/api/v1/$domain"
done

# identity
for file in sys_user.go sys_captcha.go sys_jwt_blacklist.go sys_api_token.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/identity/$file"
done

# authorization
for file in sys_authority.go sys_authority_btn.go sys_authority_permissions.go sys_permission_group.go sys_casbin.go sys_api.go sys_menu.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/authorization/$file"
done

# organization
for file in sys_department.go sys_position.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/organization/$file"
done

# audit
for file in sys_data_access_log.go sys_login_log.go sys_operation_record.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/audit/$file"
done

# settings
for file in sys_system.go sys_params.go sys_security_config.go sys_version.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/settings/$file"
done

# dictionary
for file in sys_dictionary.go sys_dictionary_detail.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/dictionary/$file"
done

# database and scheduler
move_file "$SYSTEM_DIR/sys_initdb.go" "$ROOT/api/v1/database/sys_initdb.go"
move_file "$SYSTEM_DIR/sys_timed_task.go" "$ROOT/api/v1/scheduler/sys_timed_task.go"

# codegen
for file in sys_auto_code.go sys_auto_code_sse.go auto_code_history.go auto_code_mcp.go auto_code_package.go auto_code_plugin.go auto_code_template.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/codegen/$file"
done

# data exchange
move_file "$SYSTEM_DIR/sys_export_template.go" "$ROOT/api/v1/data_exchange/sys_export_template.go"

# diagnostics
for file in sys_error.go sys_log_viewer.go; do
  move_file "$SYSTEM_DIR/$file" "$ROOT/api/v1/diagnostics/$file"
done

# skills
move_file "$SYSTEM_DIR/sys_skills.go" "$ROOT/api/v1/skills/sys_skills.go"

# Preserve the old aggregate entry point without compiling it.
if [[ -f "$SYSTEM_DIR/enter.go" ]]; then
  if [[ -e "$SYSTEM_DIR/enter.go.pre-split" ]]; then
    echo "error: api/v1/system/enter.go.pre-split already exists." >&2
    exit 1
  fi
  if git -C "$ROOT" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    git -C "$ROOT" mv -- "$SYSTEM_DIR/enter.go" "$SYSTEM_DIR/enter.go.pre-split"
  else
    mv -- "$SYSTEM_DIR/enter.go" "$SYSTEM_DIR/enter.go.pre-split"
  fi
  echo "archived: api/v1/system/enter.go -> api/v1/system/enter.go.pre-split"
fi

echo
echo "Filesystem archive step completed."
echo "No Go package declarations, imports, handlers, routes, or service bindings were changed."
echo "Review remaining files under api/v1/system (especially tests) before the next step."
echo "After this step is committed, inspect the moved source and rebuild package/ApiGroup wiring."
