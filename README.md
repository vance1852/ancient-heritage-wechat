# 古籍保护修复协同后端

Go 1.26 与 PostgreSQL 16 构建的纯后端业务系统。平台面向馆藏主管、古籍修复师和质量复核员，管理古籍建档、病害评估、修复方案审批、修复工序批次、馆内交接、环境观察、保存风险告警与审计追溯。

## 启动

```bash
docker compose up -d postgres
go test ./... -count=1
go run ./cmd/server
```

默认数据库为 `postgres://manuscript:manuscript@localhost:5432/manuscript_conservation?sslmode=disable`，可通过 `DATABASE_URL` 覆盖。`GET /healthz` 检查进程存活，`GET /readyz` 实际探测 PostgreSQL。

开发环境初始账号为 `admin / admin123`。`POST /api/auth/login` 创建有过期时间的服务端会话；`GET /api/auth/info` 校验会话与角色；`POST /api/auth/logout` 撤销当前会话。业务接口根据馆藏主管、修复师和质检员的职责执行授权。

## 业务路径

1. 馆藏主管创建保护项目并登记项目内古籍，设置处理窗口和责任人员。
2. 修复师完成病害评估、馆内交接和修复工序，工序进入修复批次后接受容量与状态约束。
3. 质检员复核修复观察记录，不合格结果生成保存风险告警并进入干预处置流程。
4. 环境 worker 扫描逾期工序和未关闭告警，支持取消、重试、永久失败记录与优雅停止。
5. 所有关键变化写入可查询的审计链，并保留请求、操作者、对象和结果关联。

数据库迁移包含保护项目、古籍、任务分配、修复工序、馆内交接、修复批次、观察记录、保存告警、审计、幂等键、登录会话和控制台辅助表。迁移有版本锁；应用重启后从 PostgreSQL 恢复状态。
