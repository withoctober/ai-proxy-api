# Config 模块

## 目的
加载与管理服务配置。

## 模块概述
- **职责:** 解析 config.yaml、配置校验、热更新通知
- **状态:** ✅稳定
- **最后更新:** 2026-01-16

## 规范

### 需求: 配置加载
**模块:** config
启动时加载配置并应用默认值。

#### 场景: 配置热更新
检测到配置变化时刷新运行时状态。
- 更新日志开关
- 更新 usage 统计开关

## API接口
无

## 数据模型
### config.yaml
| 字段 | 类型 | 说明 |
|------|------|------|
| auth-dir | string | OAuth 凭据目录 |
| usage-statistics-enabled | bool | usage 开关 |
| usage-persistence-dir | string | usage 持久化基目录（落盘到 usage/） |
| usage-persistence-interval-seconds | int | usage 定时落盘间隔 |
| usage-retention-days | int | usage 明细保留天数 |

## 依赖
- logging
- usage

## 变更历史
- [202601161450_usage_persistence](../../history/2026-01/202601161450_usage_persistence/) - Usage 持久化配置扩展
