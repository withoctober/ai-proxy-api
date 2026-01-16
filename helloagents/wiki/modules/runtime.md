# Runtime 模块

## 目的
执行 provider 请求并汇总响应。

## 模块概述
- **职责:** 调度 executor、调用上游 provider、生成 usage 记录
- **状态:** ✅稳定
- **最后更新:** 2026-01-16

## 规范

### 需求: Provider 调度
**模块:** runtime
按路由策略选择 credential 并执行请求。

#### 场景: 执行请求
发送请求到上游并处理响应。
- 处理错误与重试
- 采集 usage 指标

## API接口
无

## 数据模型
无

## 依赖
- translator
- auth
- usage

## 变更历史
- 无
