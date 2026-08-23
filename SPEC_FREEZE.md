# 古建筑微信基础项目规格冻结表

批次：`ancient-heritage-wechat-20260824`  
业务方向：古建筑微信保护与修缮协同（backend）  
目标容量：30 个彼此独立的运行时出题边界；本阶段不设计具体 Bug、题面、私测或任务分支。

## 冻结约束

| 领域 | 冻结规格 |
|---|---|
| 业务边界 | 馆藏主管创建保护项目、古建档案与病害评估；修缮师提交方案、工序与交接；质检员复核观察、生成风险告警；后台 worker 处理到期工序和告警；微信场景由稳定 HTTP API 提供。禁止电商、支付、社交聊天、游戏、医疗、博彩、加密货币等题材。 |
| 持久化 | PostgreSQL 16，真实 SQL 与 pgx；默认 DSN 通过 `DATABASE_URL` 注入，不以内存 map 代替生产状态。 |
| Migration | `migrations/001_initial.sql`、`002_observation_contract.sql`、`003_console.sql` 版本化、按序执行，记录 schema 版本，支持空库重建与已有库升级。 |
| 关联表 | protection_projects、manuscripts、assignments、workflows、handoffs、batches、observations、preservation_alerts、audit_events、idempotency_keys、sessions、console_jobs 等 12 张有关联表，具备外键、唯一约束、索引、时间与状态字段。 |
| 事务 | 项目/档案写入、工序分配、交接、批次提交、观察复核、告警确认均在跨实体事务中完成；失败回滚并保留 sentinel error。 |
| 状态机 | 保护项目 draft→active→closed；工序 planned→assigned→in_progress→submitted→approved/rejected；交接 pending→accepted/rejected；告警 open→acknowledged→resolved；非法转移拒绝。 |
| 并发控制 | PostgreSQL 行锁、版本号乐观锁、唯一幂等键；并发分配与批次提交验证容量、版本冲突和重复请求。 |
| context | HTTP request id、超时与取消沿 handler→service→repository→worker 传播；数据库调用检查 `ctx.Err()`，优雅停机取消 worker。 |
| worker | 定期扫描逾期工序和未关闭告警，有限重试、退避、永久失败落库、停止信号与重启恢复。 |
| 错误传播 | 统一 sentinel/domain errors，使用 `errors.Is/As` 保留根因；HTTP 映射稳定错误码、消息与 request id，禁止吞错。 |
| HTTP | `/healthz` 存活、`/readyz` 真实探测数据库；登录、会话信息、退出；项目、档案、评估、方案、批次、交接、观察、告警、审计 API；JSON 错误协议与 panic recovery。 |
| 身份与权限 | 登录创建可撤销且带过期时间的服务端会话；logout 撤销；过期拒绝；角色 `curator`、`restorer`、`inspector` 至少两种业务角色；每条受保护路由做 service/HTTP 授权验证。 |
| Docker | 多阶段 `golang:1.26` 构建真实 `./cmd/server`，复制真实 migration，distroless nonroot 默认入口 `/app/task-api`；docker compose 提供 PostgreSQL。 |
| 测试 | 领域状态机、service 跨实体事务、真实数据库集成、HTTP 契约、回滚、并发/race、重启恢复、worker 取消/重试、分页过滤排序、权限与会话均有测试；不依赖在线服务。 |
| 规模 | ≥5000 生产物理行、≥30 生产 Go 文件、≥10 实际 package、≥1500 测试物理行；以 `measure_project.go -enforce` 为准。 |
| 后续出题容量 | 30 个边界分别覆盖事务回滚、状态机、版本冲突、幂等、锁、context、worker、错误链、会话过期/撤销、权限、审计、分页、时间窗、恢复等；只在后续候选阶段从 immutable baseline 设计单根因差异。 |

## 30 个运行时边界（仅容量规划）

1. 登录会话创建与过期；2. logout 撤销；3. 角色授权；4. 项目创建事务；5. 档案登记；6. 病害评估；7. 方案提交；8. 工序状态转移；9. 容量分配；10. 交接确认；11. 批次提交；12. 观察记录；13. 质检复核；14. 告警生成；15. 告警确认；16. 审计落库；17. 幂等请求；18. 乐观锁冲突；19. 行锁并发；20. 分页查询；21. 过滤排序；22. 时间窗口校验；23. worker 到期扫描；24. worker 重试退避；25. worker 永久失败；26. context 超时；27. context 取消；28. 错误链映射；29. 重启恢复；30. 健康/就绪探测。

## 禁止事项

本基础版本不包含已知缺陷、gold/参考修复、私有题测、`tasks/<task_key>/red|green`、候选题面或 intake 数据；不调用遗留批量脚本，不使用前端伪装或内存状态凑规模。
