# 架构设计

## 总体架构
```mermaid
flowchart TD
    Client[CLI/SDK Client] --> API[API Server (Gin)]
    API --> Router[Routing/Auth]
    Router --> Executor[Runtime Executors]
    Executor --> Translator[Protocol Translators]
    Translator --> Upstream[Upstream Providers]
    API --> Management[Management API]
```

## 技术栈
- **后端:** Go 1.24, Gin
- **日志:** logrus, lumberjack
- **数据:** 本地文件（config/auth），可选对象存储/数据库

## 核心流程
```mermaid
sequenceDiagram
    participant C as Client
    participant A as API Server
    participant R as Auth/Router
    participant E as Executor
    participant T as Translator
    participant U as Upstream
    C->>A: HTTP Request
    A->>R: Auth + Route
    R->>E: Dispatch
    E->>T: Build Provider Payload
    T->>U: Upstream Call
    U-->>T: Response
    T-->>A: Normalized Response
    A-->>C: HTTP Response
```

## 重大架构决策
完整的ADR存储在各变更的how.md中，本章节提供索引。

| adr_id | title | date | status | affected_modules | details |
|--------|-------|------|--------|------------------|---------|
