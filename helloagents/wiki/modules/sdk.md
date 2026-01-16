# SDK 模块

## 目的
提供可复用的 SDK 与 Cliproxy 组件。

## 模块概述
- **职责:** SDK handlers、cliproxy runtime、usage manager
- **状态:** ✅稳定
- **最后更新:** 2026-01-16

## 规范

### 需求: SDK 复用
**模块:** sdk
提供可嵌入的 API handler 和执行逻辑。

#### 场景: 内嵌 Proxy
在外部项目中使用 SDK 提供代理能力。
- 提供统一 handler
- 支持 usage 插件

## API接口
无

## 数据模型
无

## 依赖
- api
- usage

## 变更历史
- 无
