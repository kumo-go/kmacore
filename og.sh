#!/usr/bin/env bash
set -euo pipefail

mkdir -p model/database

git mv model/request/sys_init.go model/database/init_request.go

rmdir model/request

echo "database 初始化请求文件迁移完成"