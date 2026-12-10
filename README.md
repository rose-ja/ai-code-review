# AI Code Review

基于 LangGraph 的多语言 AI 代码审查系统。

## 服务

| 服务 | 目录 | 端口 | 职责 |
|---|---|---|---|
| backend-go | `backend-go/` | 8080 | 业务 API、鉴权、任务编排 |
| agent-py | `agent-py/` | 8000 | RAG、LLM 审查、LangGraph 工作流 |
| web | `web/` | 5173 | Vue3 管理界面 |
| postgres | `deploy/` | 5432 | 主数据库 |
| redis | `deploy/` | 6379 | 缓存与限流 |

## 快速开始

```bash
cp .env.example .env
# 编辑 .env，填入 JWT_SECRET
make up
make backend-run   # 终端 1
make agent-run     # 终端 2
make web-dev       # 终端 3
```

健康检查：

```bash
curl -s localhost:8080/healthz | jq
curl -s localhost:8000/healthz | jq
```

## 常用命令

```bash
make help
make ps
make logs
make down
```

## diffstat

统计一个 diff 的文件数与增删行：

    cd backend-go
    go run ./cmd/diffstat /path/to/change.diff
    git diff | go run ./cmd/diffstat