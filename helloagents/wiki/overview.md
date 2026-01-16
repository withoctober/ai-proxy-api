# CLI Proxy API

> 本文件包含项目级别的核心信息。详细的模块文档见 `modules/` 目录。

---

## 1. 项目概述

### 目标与背景
为 CLI 工具提供 OpenAI/Gemini/Claude/Codex 兼容 API 代理能力，支持多账号、OAuth 登录与统一路由。

### 范围
- **范围内:** API 代理、模型路由、OAuth 登录、管理接口、SDK 能力
- **范围外:** 外部管理 UI 的独立发布与第三方账号获取

### 干系人
- **负责人:** 项目维护者

---

## 2. 模块索引

| 模块名称 | 职责 | 状态 | 文档 |
|---------|------|------|------|
| api | HTTP 服务与管理接口 | ✅稳定 | [链接](modules/api.md) |
| auth | OAuth 登录与凭据管理 | ✅稳定 | [链接](modules/auth.md) |
| config | 配置加载与热更新 | ✅稳定 | [链接](modules/config.md) |
| runtime | 请求执行与 provider 调度 | ✅稳定 | [链接](modules/runtime.md) |
| translator | 协议转换与格式适配 | ✅稳定 | [链接](modules/translator.md) |
| usage | 使用量统计与持久化 | 🚧开发中 | [链接](modules/usage.md) |
| logging | 日志与请求记录 | ✅稳定 | [链接](modules/logging.md) |
| store | 存储适配（对象存储/数据库） | ✅稳定 | [链接](modules/store.md) |
| sdk | 可复用 SDK 与 Cliproxy | ✅稳定 | [链接](modules/sdk.md) |
| watcher | 配置与模型监听 | ✅稳定 | [链接](modules/watcher.md) |

---

## 3. 快速链接
- [技术约定](../project.md)
- [架构设计](arch.md)
- [API 手册](api.md)
- [数据模型](data.md)
- [变更历史](../history/index.md)
