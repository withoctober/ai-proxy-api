# 任务清单: Usage 本地持久化

目录: `helloagents/plan/202601161450_usage_persistence/`

---

## 1. usage 持久化
- [√] 1.1 在 `internal/usage/persistence.go` 中实现持久化管理器（启动/停止/定时写入/加载合并），验证 why.md#需求-usage-本地持久化-场景-定时落盘
- [√] 1.2 在 `internal/usage/logger_plugin.go` 中补充按时间裁剪 details 的辅助方法，验证 why.md#需求-usage-本地持久化-场景-过期清理
- [√] 1.3 在 `internal/usage/persistence.go` 中实现启动时加载并合并快照，验证 why.md#需求-usage-本地持久化-场景-重启恢复，依赖任务1.1

## 2. 配置与启动
- [√] 2.1 在 `internal/config/config.go` 增加配置字段并设置默认值，同时更新 `config.example.yaml`，验证 why.md#需求-usage-本地持久化-场景-定时落盘
- [√] 2.2 在 `internal/api/server.go` 接入持久化管理器启动/停止与配置刷新，验证 why.md#需求-usage-本地持久化-场景-重启恢复，依赖任务1.1/2.1

## 3. 安全检查
- [√] 3.1 执行安全检查（按G9: 输入验证、敏感信息处理、权限控制、EHRB风险规避）

## 4. 文档更新
- [√] 4.1 更新 `helloagents/wiki/modules/usage.md`
- [√] 4.2 更新 `helloagents/wiki/modules/config.md`
- [√] 4.3 更新 `helloagents/wiki/data.md`
- [√] 4.4 更新 `helloagents/CHANGELOG.md`

## 5. 测试
- [√] 5.1 在 `internal/usage/persistence_test.go` 中覆盖场景: 定时落盘/重启恢复/过期清理，验证点: 快照合并正确、过期过滤生效、写入失败可恢复
