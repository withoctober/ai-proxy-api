# Auth 模块

## 目的
管理 OAuth 登录与凭据选择。

## 模块概述
- **职责:** OAuth 登录流程、凭据解析、选择器与路由策略
- **状态:** ✅稳定
- **最后更新:** 2026-01-16

## 规范

### 需求: OAuth 登录
**模块:** auth
支持 Claude/Codex/Gemini/Qwen/iFlow 等 OAuth 登录流程。

#### 场景: 本地回调写入
生成回调文件并更新认证状态。
- 支持多 provider
- 处理失败重试

## API接口
无

## 数据模型
### auth/*.json
| 字段 | 类型 | 说明 |
|------|------|------|
| id | string | 凭据 ID |
| provider | string | provider 名称 |

## 依赖
- config
- store

## 变更历史
- 无
