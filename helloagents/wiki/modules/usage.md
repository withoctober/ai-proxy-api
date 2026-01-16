# Usage 模块

## 目的
收集并聚合请求使用量统计。

## 模块概述
- **职责:** usage 插件、内存统计聚合、导入/导出与本地持久化
- **状态:** 🚧开发中
- **最后更新:** 2026-01-16

## 规范

### 需求: 统计聚合
**模块:** usage
接收 runtime 发布的 usage 记录并聚合。

#### 场景: 统计快照
导出当前内存中的统计快照。
- 支持导出/导入
- 支持持久化扩展

#### 场景: 定时持久化
按配置间隔将 usage 快照写入本地文件并在启动时合并。
- 默认保留 365 天明细
- 写入失败不影响主流程

## API接口
### GET /v0/management/usage
**描述:** 获取 usage 统计快照
**输入:** 无
**输出:** JSON 快照

## 数据模型
### usage snapshot
| 字段 | 类型 | 说明 |
|------|------|------|
| total_requests | int | 总请求数 |
| apis | object | API Key 维度聚合 |

## 依赖
- runtime
- api
- config

## 变更历史
- [202601161450_usage_persistence](../../history/2026-01/202601161450_usage_persistence/) - Usage 本地持久化
