# Courier

Go 实现的邮件通知服务：对外提供发送邮件 API 与管理 API，邮件的实际投递通过
[taskd](../taskd) 注册为异步任务（DB 即队列、指数退避重试），发送结果全量落库；
自带 Next.js 管理控制台，支持 Provider 管理、邮件模板配置（渲染预览）、发送记录查询与测试发送。

> 设计方案与验证记录见 [docs/design.md](docs/design.md)。

## 功能

- **发送 API**：`POST /v1/emails/send` —— 校验 → 模板渲染 → 选 Provider → 小时配额检查 →
  落一条 `init` 日志 → 注册 taskd 任务（`ref_id=email:{logId}`），立即返回 `log_id`。
- **异步投递**：taskd 回调 `POST /v1/emails/execute` 执行真实发送；
  瞬时失败返回 503 由 taskd 退避重试，永久失败/成功落终态并清空正文；
  Outbox sweeper 兜底补偿未注册成功的任务，并把超时未终态的行死信为 `retry_exhausted`。
- **执行时背压**：execute 回调在投递前重查滚动小时配额（排除本行），
  provider 停用或配额饱和时 503 延迟投递（`provider_inactive` / `quota_deferred`），
  避免 provider 故障恢复后积压倾泻。
- **Provider 管理**：`ses`（AWS SES v2）与 `smtp` 两种实现；密钥 write-only（编辑留空保留旧值）；
  滚动 1 小时收件人配额。
- **模板管理**：Go template（`{{ .user.name }}` 嵌套变量、缺变量直接报错）、
  保存/激活前编译校验、draft→active→inactive 状态机、version 乐观锁、渲染预览。
- **发送记录**：每次发送尝试（含校验失败）一行日志，状态 `init/success/fail`，
  记录 task_id、provider_message_id、error_code/error_message 等，支持多维筛选。
- **测试发送**：`POST /v1/email-providers/:id/test`，同步直发固定内容，不走模板/配额/taskd。

## 架构

与 taskd 同构：echo + [vita](../vita)（vserver/verrors/vgorm/vlog）+ gorm/postgres + viper，
分层 `handler → service → repository → model`，统一错误中间件（14xx/15xx 映射 HTTP 状态），
单文件 `migration/init.sql`。

```
业务方 ──POST /v1/emails/send──▶ courier ──注册任务──▶ taskd ──回调 execute──▶ courier
管理端 ──CRUD /v1/...──────────▶ (echo+vita)             (重试/调度)          │ sender(SES/SMTP)
                                                                     日志 init/success/fail 落 Postgres
```

## 目录

```
cmd/courier/          启动入口（同 taskd 的组装流程）
internal/
  api/                router + handlers（薄壳）+ converter
  config/             viper YAML 配置
  container/          DI（gorm.DB + repository）
  constant/enum/      状态/类型/错误码
  infra/              model + repository（状态流转带条件守卫）
  service/            业务（模板渲染、发送/执行、provider、日志）
    sender/           EmailSender 接口 + SES/SMTP 实现
    taskd/            taskd HTTP client
  sweeper/            outbox 补偿循环
pkg/dto/              wire DTO（{"body":{...}} 信封，snake_case）
migration/init.sql    建表 SQL
deploy/               server-config.yaml
web/                  Next.js 管理前端（HeroUI + TanStack Query）
```

## 快速开始

```bash
# 1. Postgres（需要 pgcrypto 的 gen_random_uuid，PG13+ 自带）
make db-up && make db-init

# 2. taskd（异步调度；同一 Postgres 实例上建独立库即可）
cd ../taskd && go run ./cmd/taskd --config deploy/server-config.yaml

# 3. courier
make run                                  # API 监听 0.0.0.0:8090

# 4. 管理前端
cd web && bun install && bun run dev      # 默认指向 http://localhost:8090
```

> **Schema 变更**：与 taskd 一致采用单文件 `migration/init.sql`，无版本化迁移工具。
> 后续加列请同时更新 init.sql 并对已有库手工 `ALTER TABLE`（示例：
> `ALTER TABLE email_log ADD COLUMN attempt_count integer NOT NULL DEFAULT 0;`）。
> 生产镜像不内置配置文件，运行时挂载：`-v $PWD/courier.yaml:/etc/courier/server-config.yaml`。

配置见 `deploy/server-config.yaml`：

- `Taskd.BaseURL` / `Taskd.CallbackBaseURL`：taskd 地址与回调地址（必须 taskd 可达）
- `Taskd.CallbackToken`：execute 回调共享密钥（随任务 params 传递并在回调时校验；空 = 关闭校验，仅限本地开发）
- `Email.Async`：false 时同步直发，便于本地调试
- `Email.DeadLetterAfter`：init 行超过此时限被死信为 `fail/retry_exhausted`（须显著大于 taskd 全部重试时长）
- `Email.SweepInterval / SweepGracePeriod / SweepBatchSize`：outbox 补偿节奏

安全说明：访问日志会记录请求体，`/v1/email-providers*` 与 `/v1/emails/execute`
的请求体经脱敏中间件处理（`api_key`、`credentials`、`token` 等键替换为 `[REDACTED]`），
handler 仍从内存暂存读取原始值，功能不受影响。

## API 一览

```
POST /v1/emails/send                     发送邮件（异步，返回 log_id）
POST /v1/emails/execute                  taskd 回调（内部）

POST /v1/email-providers[/list|/:id|/:id/edit|/:id/test|/:id/delete]
POST /v1/email-templates[/list|/:id|/:id/edit|/:id/activate|/:id/deactivate|/:id/delete|/preview]
POST /v1/email-logs/list     GET /v1/email-logs/:id
GET  /health /ready /metrics
```

成功返回裸 JSON DTO；错误统一为 `{service, code, message, error}`（code 14xx/15xx）。

## 前端页面

- `/providers`：Provider 列表 + 新建/编辑（write-only 密钥）+ 测试发送 + 删除
- `/templates`：模板列表 + 新建/编辑 + 渲染预览 + 激活/停用/删除
- `/logs`：发送记录（时间/状态/模板筛选、行点击看详情与正文）
- `/send`：测试发送页（选激活模板、params JSON、异步结果 log_id）

前端通过 `NEXT_PUBLIC_API_BASE_URL`（默认 `http://localhost:8090`）直连后端。
