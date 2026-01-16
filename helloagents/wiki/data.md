# 数据模型

## 概述
本项目以本地文件为主，包含配置文件与 OAuth 凭据文件。部分场景支持对象存储/数据库同步。

---

## 配置文件
### config.yaml
| 字段 | 类型 | 说明 |
|------|------|------|
| debug | bool | 是否启用调试日志 |
| auth-dir | string | OAuth 凭据目录 |
| usage-statistics-enabled | bool | 是否启用 usage 聚合 |
| usage-persistence-dir | string | usage 持久化基目录 |
| usage-persistence-interval-seconds | int | usage 定时落盘间隔 |
| usage-retention-days | int | usage 明细保留天数 |

---

## OAuth 凭据文件
### auth/*.json
| 字段 | 类型 | 说明 |
|------|------|------|
| id | string | 凭据 ID |
| provider | string | provider 名称 |
| token | object | OAuth token 信息 |

---

## Usage 统计快照
### usage snapshot
| 字段 | 类型 | 说明 |
|------|------|------|
| total_requests | int | 总请求数 |
| total_tokens | int | 总 token 数 |
| apis | object | 按 API Key 聚合 |

---

## Usage 持久化文件
### usage/usage.json
| 字段 | 类型 | 说明 |
|------|------|------|
| version | int | 版本号 |
| exported_at | string | 快照生成时间 |
| usage | object | 统计快照（含 details） |
