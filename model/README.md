```text
model/
├── identity/
├── organization/
├── authorization/
├── audit/
├── media/
├── codegen/
├── dictionary/
├── scheduler/
├── settings/
├── diagnostics/
├── common/
└── example/
```

有两点边界需要说明：
1. request/sys_user.go 中的 SetUserAuth、SetUserAuthorities、SetRoleUsers、SetDataScope 属于授权管理，不应放进 identity。SetUserDepartments、SetUserPositions 则属于组织关系管理。
2. SysSecurityConfig 虽然包含密码复杂度配置，但它是系统安全配置实体，仍然归 settings；password.go 负责密码规则本身。


