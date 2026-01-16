# API 手册

## 概述
本服务提供 OpenAI/Gemini/Claude/Codex 兼容 API，用于 CLI 工具与 SDK 访问。

## 认证方式
- OAuth 登录（Claude/Codex/Gemini/Qwen/iFlow 等）
- API Key（部分 provider 或兼容模式）

---

## 接口列表

### 管理接口

#### GET /v0/management/usage
**描述:** 获取使用量统计快照

#### GET /v0/management/usage/export
**描述:** 导出 usage 统计快照

#### POST /v0/management/usage/import
**描述:** 导入 usage 统计快照

#### GET /v0/management/config
**描述:** 获取当前配置

#### GET /v0/management/config.yaml
**描述:** 获取配置文件

#### PUT /v0/management/config.yaml
**描述:** 更新配置文件

---

### 兼容接口

#### POST /v1/*
**描述:** OpenAI/Claude/Gemini/Codex 兼容请求入口（具体路径由 provider/协议决定）
