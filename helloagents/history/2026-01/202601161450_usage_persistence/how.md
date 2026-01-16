# 技术设计: Usage 本地持久化

## 技术方案
### 核心技术
- Go `time.Ticker` 定时落盘
- `encoding/json` 序列化 usage 快照
- 临时文件写入 + `os.Rename` 原子替换

### 方案概述
- 在 `internal/usage` 增加持久化组件，定期从 `RequestStatistics` 生成快照并写入本地文件。
- 启动时读取持久化快照并调用 `MergeSnapshot` 合并到内存统计。
- 按配置目录在本地创建 `usage/` 子目录，文件落盘在该目录。
- 写入前对 details 执行保留期过滤（默认 365 天）。

### 配置设计
新增可选配置（保持最小改动）：
- `usage-persistence-dir`: 指定本地基目录，数据落盘到 `${usage-persistence-dir}/usage/`。
- `usage-persistence-interval-seconds`: 定时落盘间隔，默认 60 秒。
- `usage-retention-days`: 过期清理天数，默认 365。

> 当 `usage-statistics-enabled=false` 时，持久化逻辑保持关闭。

### 文件格式
- 文件内容为 JSON，结构包含 `version`、`saved_at` 与 `usage` 快照（等价于管理导出格式）。
- 单文件覆盖写入，避免增量格式引入额外复杂度。

## 实现要点
- `usage` 包新增持久化管理器（启动/停止/定时写入/加载合并）。
- `RequestStatistics` 增加过滤 details 的辅助方法（按时间截断）。
- `api` 服务启动与配置热更新时驱动持久化管理器刷新配置。
- 目录创建与文件写入失败时记录日志，不影响主业务请求。

## 数据模型
```json
{
  "version": 1,
  "saved_at": "2026-01-16T14:50:00Z",
  "usage": {
    "total_requests": 0,
    "success_count": 0,
    "failure_count": 0,
    "total_tokens": 0,
    "apis": {}
  }
}
```

## 安全与性能
- **安全:** usage 目录权限使用 `0700`（仅进程用户可读写）。
- **性能:** 定时写入 + 过期清理，避免每请求落盘带来的 IO 抖动。

## 测试与部署
- **测试:** 新增单元测试覆盖加载/合并、过期清理、原子写入回退。
- **部署:** 更新 `config.yaml` 说明并保持默认值可运行（不强制新增配置）。
