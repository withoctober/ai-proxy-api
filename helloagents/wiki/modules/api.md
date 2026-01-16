# API 模块

## 目的
对外提供兼容 API 与管理接口的 HTTP 服务。

## 模块概述
- **职责:** Gin 路由、管理接口注册、请求中间件与 handler 组装
- **状态:** ✅稳定
- **最后更新:** 2026-01-16

## 规范

### 需求: 兼容 API 路由
**模块:** api
提供对 OpenAI/Gemini/Claude/Codex 兼容的 API 路由入口。

#### 场景: 处理标准请求
接收 HTTP 请求并分发到对应 handler。
- 返回规范化响应
- 保持流式与非流式一致性

## API接口
### GET /v0/management/usage
**描述:** 获取 usage 统计快照
**输入:** 无
**输出:** JSON 快照

## 数据模型
无

## 依赖
- auth
- config
- logging
- usage
- sdk

## 变更历史
- 无
