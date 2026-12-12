# CraneStarter 服务端质量审计

2026 年 12 月 13 日 · 分支 `0.0.1` · 基线 `961390d` 加本地改动

**修复进度**　下表记录本次工作区修复和验证。原审计结论及其代码行号保留作修复前对照。尚未发布或修改线上数据。

## 服务端测试覆盖率复测

在修复后的工作区新增 41 个顶层用例和 40 个子用例。Go 服务端的语句覆盖率从 **23.6% 提升到 51.1%**，增加 27.5 个百分点。两次测量都包含全部包，沿用 Go 默认的包内覆盖率统计。新增的 HTTP 测试辅助包也计入分母。

| 包 | 补充前 | 补充后 | 主要验证内容 |
| --- | ---: | ---: | --- |
| `internal/points` | 13.9% | 81.6% | 积分规则、余额、流水、回滚和重试 |
| `internal/membership` | 27.0% | 54.3% | 积分购买与退款、重复兑换、超时后到账、权益到期和通知重试 |
| `internal/messagecenter` | 56.9% | 82.1% | 发布、未读数、单条和批量已读、无效发布不产生投递 |
| `internal/presence` | 50.6% | 81.3% | 心跳、设备离线、历史采样、Redis 不可用 |
| `internal/service` | 20.6% | 54.2% | 文章发布与下架、反馈处理、字典、展位和通知偏好 |
| `internal/repository` | 13.6% | 63.1% | 分页与计数一致性、软删除、日志时间边界和版本策略 |
| `internal/api/handler` | 12.7% | 27.9% | 内容编辑、重复处理反馈、个人资料和素材接口 |
| `internal/api/middleware` | 0.0% | 32.9% | 路径、查询参数和 JSON 联合校验，操作日志的业务状态 |
| `internal/api/router` | 0.0% | 95.6% | 路由注册与部分公开接口，包括版本判断及反馈提交 |
| `internal/model` | 0.0% | 67.4% | JSON 数据库存取、套餐期限与渠道边界 |

路由包覆盖率包含注册代码，不能据此推算接口已测比例。公开接口用例参考 Pixel 6 Pro 模拟器访问本机临时服务时观察到的反馈字典与空展位响应。测试本身使用进程内 HTTP 请求，无需模拟器或真实支付、短信、邮件渠道。

### 复现与结果

在 `services/gin-template` 目录使用 Go 1.24.11，设置 `CRANE_TEST_POSTGRES_DSN` 指向独立 PostgreSQL 测试库，采用 pgx 键值形式。测试账号需能创建和删除本次测试专用的 schema。

```sh
go test -race -shuffle=on -count=1 -coverprofile=server.cover ./...
go tool cover -func=server.cover
```

- PostgreSQL 18.7 全量回归与竞态检测通过。顶层用例 167 通过、0 失败，跳过需要真实渠道的 `TestChannelSmoke`。
- 不设置上述变量时，SQLite 模式下 164 通过、0 失败，另跳过 3 项 PostgreSQL 专用测试。新增用例在两种模式下均通过。
- SQLite 模式下以 `TZ=UTC go test -shuffle=on -count=3 ./internal/...` 重复运行通过。`go vet ./...` 和 `go build ./...` 通过。

## 修复与复测

| 原编号 | 本次处理 | 验证结果和边界 |
| --- | --- | --- |
| 01 | [就绪检查](../services/gin-template/internal/api/handler/user_handler.go)用两秒预算查询主库。发布脚本同时校验版本接口的业务码和平台。 | 隔离库停机时 `/ready` 为 503，`/health` 仍为 200。恢复后就绪返回 200。Pixel 6 Pro 模拟器的 Chrome 通过本地转发读取了就绪和 Android 版本响应。 |
| 02 | [备份脚本](../services/gin-template/scripts/backup-postgres.sh)先写临时文件，检查管道退出状态、压缩包和全库导出结束标记，通过后才改名。 | [失败分支](../services/gin-template/scripts/test-backup.sh)覆盖导出失败、内容截断、写盘失败。使用隔离库端口导出的 SQL 在另一个空集群恢复出 33 张业务表、原有 6 条反馈和 3 条版本策略。 |
| 03、07、08 | [Apple 交易处理](../services/gin-template/internal/membership/apple_service.go)复用首购预单，按交易号处理到期和退款。120 天窗口内按 ID 翻页，对账独立调度并记录失败。 | 以模拟交易验证首购重放、旧周期到期、下一期和永久权益。201 笔中模拟 1 笔查询失败，仍访问第二页并报告失败。 |
| 04、05 | [订单](../services/gin-template/internal/membership/order.go)保存套餐快照。[退款](../services/gin-template/internal/membership/refund.go)预扣待办金额，按订单锁定，在全退时排除该订单的发放记录并重算权益。 | 测试覆盖改价以外的套餐期限和启用状态变更、叠加、替换、永久权益、部分退款、撤单重办、重复回执和渠道整单退款。历史订单缺少可信依据时标记待复核。 |
| 06、09 | [账单导入](../services/gin-template/internal/membership/reconcile.go)验证文件大小、字段、金额和可识别的汇总，按本地 ID 跟踪匹配。原始金额与对平明细金额分列。同一渠道和日期仅一份当前批次。 | 坏行、超限、重复、汇总不符均拒绝。关闭和未知状态列为差异。三次并发重导保留三份记录，只有一份生效。无表尾的文件无法仅凭 CSV 判断来源是否漏导。 |
| 10 | [业务看板](../services/gin-template/internal/service/dashboard_service.go)及会员概览以人民币净收入计，扣除部分退款，归属原支付日。各币种收款、退款、净额和积分订单分列。 | PostgreSQL 用例中 10 元退 3 元的订单计入 7 元，另有全退、美元、纯积分订单。趋势、套餐、付费人数和净额一致。外币不按人民币规则赠送积分。 |
| 11、21、22 | [积分服务](../services/gin-template/internal/points/service.go)在交易内读取规则，直接返回记账后的余额。管理端仅展示已生效的赠送和套餐固定积分价逻辑。 | 单连接支付事务完成。100 积分消费 20 返回 80，退款返回 100，最后一条流水和账户均为 100。 |
| 12、13 | 两种账号删除方式共用[事务处理](../services/gin-template/internal/repository/account_repository.go)。通知偏好全量校验后批量写入，保留显式关闭。 | 验证绑定清理失败回滚、同手机号重新注册、首次关闭后读取和跳过投递、停用套餐不展示。 |
| 14、15 | Apple、华为实现和测试已登记到 Git 工作区。本机部署目录已补外部渠道配置映射、上传目录挂载、旧容器文件迁移、原路径代理。 | 只复制 Git 登记的服务端工作区文件即可编译。本机进程重启两次后原上传地址仍可读取。Compose 配置检查通过，Docker 守护进程未运行，容器重建与外部渠道仍待实测。 |
| 16、17、24 | 反馈只允许从待处理状态完成。分类名只约束有效记录，初始化尊重已删除分类。示例反馈由 `SEED_DEMO` 控制，默认关闭。 | 并发处理只有一次成功。隔离库空库反馈为零，版本策略存在。删除分类后连续两次迁移保留删除状态，可重新创建同名分类。开启演示开关后生成样例，关闭开关不清理旧数据。 |
| 18、19 | [AI 流](../services/gin-template/internal/api/handler/ai_handler.go)按输出续期，空闲 50 秒、总时限 10 分钟。关停共享 25 秒预算，等待在途任务写回，保存短信 BizId 或邮件 Message-ID。 | 模拟上游持续输出 62 秒，收到完整末段。客户端断开后上游取消。模拟邮件已受理时关停，重新处理队列未重复发送。标识仅供核对，无法证明最终送达。 |
| 20 | [CI](../.github/workflows/template-ci.yml)覆盖 `0.0.1` 分支、PostgreSQL 迁移、竞态、Linux 发布构建、备份脚本及 Swagger 差异。 | 本地执行同类检查。GitHub 托管任务尚未运行。 |
| 23 | 超过扫描上限时按 Redis 完整索引统计各平台，版本样本返回 `versions_truncated`。在线统计失败时看板返回 `null`。 | 缩小上限验证临界值、跨平台切换和超限。测试关闭模拟 Redis 前为零，关闭后为不可用。 |
| 25 | [API 示例](../services/gin-template/docs/API.md)和 [Swagger](../services/gin-template/openapi/swagger.json)已同步。宿主机 8090、容器 Nginx 8080、Go 9000。 | 生成物含 64 条路径、84 个操作。独立副本重复生成一致，未覆盖所有未注解路由。 |

### 补充测试用例之前的复测记录

- 在独立副本中使用 Go 1.24.11、PostgreSQL 18.7 跑 `go test -race -shuffle=on -count=1 -coverprofile=server.cover ./...`。顶层用例 126 通过、0 失败、1 跳过。`TestChannelSmoke` 需要真实渠道。常规语句覆盖率为 23.6%，初次审查为 14.3%。
- 不设置 `CRANE_TEST_POSTGRES_DSN` 时，常规测试 123 通过、4 跳过，包含三项 PostgreSQL 专用用例。要覆盖迁移与并发，使用独立测试库，设置该变量为 pgx 键值形式 DSN。测试为每个用例创建并清理独立 schema。
- `go mod verify`、`go build ./...`、`go vet ./...`、Linux/amd64 静态构建通过。管理端 `npm run lint`、`npx antd lint ./src`、`npm run build` 退出码均为零，其他文件仍有 4 条 Biome 警告和 80 条 Ant Design 提示。
- `deploy/` 受 Git 忽略，本机的 Compose、代理和部署脚本改动不会随普通 Git 提交传递。未进行生产部署、真实资金操作或真实短信和邮件投递。历史退款若无可重算的流水，需按后台订单的复核提示与渠道记录核对。

## 修复前的结论

**审计时建议暂缓将基线版本用于正式收费。** 本地构建和已有测试通过，但数据库断开时发布检查仍显示正常。会员、积分和对账的几个关键流程没有被现有测试执行过。对经营数据已有可重复的本地反例。

本次按修复优先级记录 **25 项**，其中 P1 有 6 项，P2 有 14 项，P3 有 5 项。P1 建议在启用相关业务或下次正式发布前解决，P2 建议在下个迭代修复，P3 用于补齐功能和工程维护。优先级是本次审查建议，不代表线上已经发生事故。

范围包括 `services/gin-template`、生产部署脚本和配置、CI、相关管理端统计口径及 Web 服务端代理。主验收取北京时间 01:19 的工作区快照，包含当时未提交的华为登录改动。下文的文件行号以该快照为准。审查未连接生产、未调用真实支付或通知渠道，未进行漏洞挖掘、渗透测试或攻击路径验证，不能据此作出安全验收结论。

## 实测结果

| 检查 | 结果与边界 |
| --- | --- |
| 构建 | 干净的 `961390d` 和完整工作区都能构建。Go 1.27.1 本地构建与 Linux/amd64 静态发布构建通过。按 `go.mod` 指定的 Go 1.24.11 复跑快照构建、vet、单测也通过。 |
| 自动化测试 | 35 个 Go 包中 21 个没有测试文件。按顶层用例统计，109 通过、0 失败、1 跳过。跳过项是会访问真实渠道的 `TestChannelSmoke`。竞态检测和 3 轮乱序测试通过。 |
| 覆盖率 | 常规语句覆盖率 14.3%，计入其他包测试的间接调用后为 16.3%。常规口径下会员 4.2%，积分 1.2%，消息中心 54.4%，在线状态 51.5%。两个覆盖率口径不能相加。 |
| 依赖与格式 | `go mod verify`、`go vet ./...` 均通过。模块校验只核对缓存内容。初始工作区有 5 个 Go 文件需要 gofmt。 |
| 启动和恢复 | 临时副本只将 HTTP 监听改为本机回环地址，使用独立配置、PostgreSQL 18.7、Redis 8.12.0，禁用外部对账。空库启动创建 33 张业务表。数据库停机和恢复后分别检查业务响应，随后重启服务。测试实例均已停止。 |
| 备份恢复 | 本机 `pg_dump -Fc` 导出后用 `pg_restore` 恢复到第二个空库，核对到 33 张表、6 条示例反馈和 3 条版本策略。未验证生产脚本的远程全库备份或生产数据可恢复性。部署说明采用 PostgreSQL 16 和 Redis 7，仍需用同版本复验。 |

**证据分级**　“实测”表示在隔离环境观察到了结果。“SQL 复算”表示直接执行了与代码相同的聚合条件。“代码”表示检查了实现和调用关系，尚未做真实渠道或并发环境复验。“条件性”表示结论依赖于部署方式、业务规模或运行时状态。

## P1　发布和收费业务优先处理

### 01　数据库不可用时仍能通过发布检查 · 实测

| 临时 PostgreSQL 状态 | 存活检查 | App 版本检查 |
| --- | --- | --- |
| 正常 | HTTP 200，业务码 0 | HTTP 200，业务码 0 |
| 停止 | HTTP 200，业务码 0 | HTTP 200，业务码 500 |
| 恢复 | HTTP 200，业务码 0 | HTTP 200，业务码 0 |

[健康检查](../services/gin-template/internal/api/handler/user_handler.go#L121)固定返回正常。[统一错误响应](../services/gin-template/pkg/response/response.go#L31)将错误码写到 JSON，HTTP 状态仍为 200。[请求日志](../services/gin-template/internal/api/middleware/logger.go#L23)只记录 HTTP 状态。[部署脚本](../deploy/production/deploy.sh#L92)和 [Compose](../deploy/production/docker-compose.yml#L81)使用这个存活检查判断就绪。

**修复与验收**　保留存活检查，增加独立的就绪检查，对 PostgreSQL 做有时限的查询，失败时返回 HTTP 503。Redis 只影响在线状态时可标记降级。发布脚本还应校验一个只读业务响应的业务码。重复上表三阶段，只有中间阶段应阻止切换。日志同时记录 HTTP 状态和业务码，保留现有客户端协议。

### 02　部署前备份失败时，发布脚本可能继续运行 · 代码与本地管道实测

[部署脚本第 10、70–84 行](../deploy/production/deploy.sh#L70)在本地开启了 `pipefail`，导出与压缩管道却运行在另一台机器的 shell 中。远端命令未显式检查导出进程是否成功。用失败的本地命令代替导出进程、压缩端正常结束，默认 Bash 返回 0，开启 `pipefail` 后返回 1。没有执行远程命令，远端默认选项未知。

**修复与验收**　在实际执行管道的 shell 中检查各进程状态。先写临时文件，校验后再改名，避免同一分钟的备份相互覆盖。分别模拟导出失败和写盘失败，两种情况都应在启动新容器前退出。定期在空库恢复并核对业务数据。

### 03　旧 Apple 交易到期可能终止新一期或其他来源的权益 · 代码

[每日对账](../services/gin-template/internal/membership/apple_service.go#L471)逐笔检查历史订单，已过期的历史交易会进入[到期处理](../services/gin-template/internal/membership/apple_service.go#L221)。该处理按用户和权益键读取[共享权益行](../services/gin-template/internal/model/membership.go#L251)，仅跳过已到期的记录。未来才到期的续费记录和永久记录都可能被改为当下失效。另一个方向上，[到期时间计算](../services/gin-template/internal/membership/entitlement.go#L111)会先应用 Apple 指定时间，再判断已有永久权益。

**修复与验收**　将每笔购买的有效期和来源单独保存，按仍有效的来源计算最终权益。旧周期到期、通知乱序、其他渠道叠加和永久权益都需覆盖。首月已过期而次月有效时，自动对账前后的次月到期时间必须一致。

### 04　历史订单的履约和退款跟着当前套餐变化 · 代码

[创建订单](../services/gin-template/internal/membership/order.go#L72)保存了价格、名称和套餐键。[编辑套餐](../services/gin-template/internal/membership/service.go#L228)可以改变有效期、叠加策略和权益列表。[支付确认](../services/gin-template/internal/membership/order.go#L196)重新读取当前套餐，[退款](../services/gin-template/internal/membership/refund.go#L217)虽找回了实际发放的权益键，扣减天数仍来自当前套餐。按月售出、后来改为按年销售的同一套餐，历史订单有可能按年扣减。

**修复与验收**　下单时保存不可变的套餐版本与履约明细，退款按该单实际贡献重算。历史数据缺少依据时先标为待复核。覆盖下单后改套餐、支付后改套餐、覆盖式续费和叠加式续费。已成交订单不应随之后的商品编辑变化。

### 05　退款工单合计与订单已退金额可能不一致 · 代码

[退款模型](../services/gin-template/internal/model/refund.go#L13)规定累计退款不超过订单金额。[申请工单](../services/gin-template/internal/membership/refund.go#L56)只扣除了已完成金额，未把待处理金额纳入统计。[结果回填](../services/gin-template/internal/membership/refund.go#L143)重新锁定订单后直接累计，另有[渠道退款落账](../services/gin-template/internal/membership/order.go#L240)路径。多个处理中的工单或不同来源的回填可能让内部账、汇总和权益回收记录不一致。现金工单由运营另行在渠道办理，本项只涉及本地账务，未核验真实渠道的资金变动。

**修复与验收**　统一工单与渠道回执的入账逻辑，明确待处理金额的占用和释放规则。按订单核对成功工单合计、已退金额与实际回执，冲突进入人工核对。验收应覆盖分次退款、取消后重办和渠道回执先后到达，最终权益变更只记录一次。

### 06　不完整的账单可能覆盖原本完整的批次 · 代码

[上传处理](../services/gin-template/internal/membership/handler.go#L787)最多读取 8 MiB，没有判断文件是否还有剩余内容。[CSV 解析](../services/gin-template/internal/membership/reconcile.go#L106)跳过短行和金额解析失败的行，只要还有可读行就可能继续。[重复导入](../services/gin-template/internal/membership/reconcile.go#L201)会在同一事务中删除当天旧批次并写入新批次。事务能处理写入报错，无法识别一个被当作成功的残缺文件。

**修复与验收**　明确拒绝超限文件，输出解析失败的行号、原因和汇总差异。通过完整性校验后再切换生效批次，保留前一版本。超限文件、混入坏行的账单和汇总不符的账单都应保留原批次，不能显示导入成功。

## P2　订单、财务报表和任务调度

### 07　Apple 首次购买可能留下两张本地订单 · 代码

[创建预单](../services/gin-template/internal/membership/order.go#L73)时还没有渠道交易号。[查找订单](../services/gin-template/internal/membership/apple_service.go#L58)可以关联到预单，但[补建续订订单](../services/gin-template/internal/membership/apple_service.go#L91)仅在渠道交易号已相同时复用原单。正常首购可能另建一张标题带“续订”的已支付单，原单仍待支付，随后超时。按原订单号轮询的客户端看到的结果就与权益状态不一致。

**建议**　首购在事务内将渠道交易关联到对应预单，真正的下一周期才新建订单。分别验收客户端确认先到、通知先到和重复到达，确保首次购买只有一笔成交且原订单号可查到成功。

### 08　Apple 对账可能持续漏查历史订单，并延误其他定时任务 · 代码

[对账任务](../services/gin-template/internal/membership/apple_service.go#L463)仅检查近 120 天中最新的 200 笔已支付订单，没有翻页。单笔查询失败时记录日志后继续，最终可能仍向[管理端](../services/gin-template/internal/membership/handler.go#L625)返回成功。[定时循环](../services/gin-template/internal/membership/worker.go#L133)同步等待对账，超时关单、到期扫描和通知补偿都在同一循环。

**建议**　按稳定游标分批推进，记录扫描范围、成功、失败及待补查数量。将对账与其他任务独立调度。验收至少 201 笔订单、部分渠道超时和中途重启，检查首尾订单均被处理，关单仍按计划执行。

### 09　对账中的汇总、匹配和差异使用不同口径 · 代码

[比对逻辑](../services/gin-template/internal/membership/reconcile.go#L241)先累计金额，再按账单订单号去重。按渠道交易号匹配到本地记录后，没有同步标记对应的本地订单号，反向核对时可能又报“账单无此单”。此外，金额相同的未知或关闭状态可能落入默认的“匹配”。[批次表](../services/gin-template/internal/model/reconcile.go#L14)在临时库中只有独立的日期和渠道索引，没有实现注释描述的联合唯一性。

**建议**　分别跟踪源账单行和已匹配的本地订单 ID，单独分类退款、重复与未识别记录，明确原始总额和有效总额。对同日同渠道的并发导入做版本控制。每条明细应能解释汇总，不得既匹配又报缺失。

### 10　看板漏计部分退款的余额，并将积分用户算作付费用户 · SQL 复算

在隔离库事务内放入两笔虚构记录。甲支付 100 元后退回 25 元，乙只用积分兑换。使用[看板聚合条件](../services/gin-template/internal/service/dashboard_service.go#L104)得到收入 **0 元**、付费用户 **乙**。按人民币现金净额复算得到 **75 元**、现金用户 **甲**。两种口径恰好都是一位用户，单看人数无法发现错误。复算后已回滚。此处验证的是 SQL，未登录管理端。

[趋势和套餐排行](../services/gin-template/internal/service/dashboard_service.go#L158)及[会员概览](../services/gin-template/internal/membership/order.go#L435)也仅统计 `paid`，未按币种分组。建议拆分现金成交额、退款额、净额与积分兑换，标明统计日期按支付日还是退款日。不同币种分列展示，四处共用同一套统计定义。

### 11　返积分在订单事务中另取数据库连接 · 条件性

[支付事务](../services/gin-template/internal/membership/order.go#L227)将事务句柄传给返积分逻辑，但[读取积分规则](../services/gin-template/internal/points/service.go#L285)又用[全局连接池](../services/gin-template/internal/points/service.go#L48)。连接紧张时，持有连接的事务可能同时排队等待额外连接。未做线上负载测试。

**建议**　提供接收事务句柄的规则读取方法，在同一事务内完成查询与首次初始化。使用小连接池验证现金订单能在限定时间内完成，并监测连接等待时间和回滚数。

## P2　账户、消息、内容和交付

| 编号与证据 | 发现及影响 | 修复与验收 |
| --- | --- | --- |
| 12 · 代码 | [后台删除](../services/gin-template/internal/service/user_service.go#L195)分两次写入，未像[自助注销](../services/gin-template/internal/repository/account_repository.go#L136)那样在事务内清理手机号和绑定。[手机号唯一索引](../services/gin-template/pkg/database/database.go#L113)仍包含软删除记录。后台删除后同手机号可能无法重新注册，第二次写入失败还会留下半完成的数据。 | 明确两种删除是否都允许重新注册，按规则共用事务。验证正常删除、第二步失败回滚、重新注册和重启后数据。 |
| 13 · 代码 | [首次保存通知偏好](../services/gin-template/internal/repository/account_repository.go#L128)按结构体创建记录，[布尔字段](../services/gin-template/internal/model/user.go#L92)设置了 `default:true`。GORM 1.31.1 的 `callbacks/create.go` 第 340–343 行会把零值换成默认值。首次关闭可能仍为开启。[现有测试](../services/gin-template/internal/messagecenter/service_test.go#L108)是先建行再修改，未覆盖首次关闭。[套餐和权益](../services/gin-template/internal/membership/service.go#L183)的初始启用状态也有同一问题。 | 用能区分缺省与显式关闭的字段，或显式写入布尔值。通知批量更新先全部校验，再事务提交。验证第一次关闭后重新读取及投递结果，同时验证新建停用套餐不出现在售卖列表。 |
| 14 · 构建实测与配置核对 | 完整工作区能编译。仅复制当时已跟踪文件的工作区内容，构建在[渠道注册](../services/gin-template/internal/service/oauth_service.go#L68)报 `undefined: oauth.ProviderHuawei`，实现文件未跟踪。干净 HEAD 构建正常。[生产 Compose](../deploy/production/docker-compose.yml#L15)未传递快照中微信、QQ、华为登录所需配置，短信仅有腾讯云验证码配置，而[消息中心](../services/gin-template/internal/wire/service.go#L49)使用[另一套短信通知配置](../services/gin-template/pkg/sms/sms.go#L13)。 | 发布前从候选提交做干净构建，确认新增实现和测试已纳入。按需要启用的渠道补全配置映射，用模拟服务核对启用状态。未核查线上是否另有配置覆盖。 |
| 15 · 条件性 | COS 未配置时，[头像上传](../services/gin-template/internal/api/handler/account_handler.go#L398)将文件写入容器并把相对地址存入数据库。[部署配置](../deploy/production/docker-compose.yml#L87)没有持久化上传目录，[代理](../deploy/production/app-release/nginx.conf#L53)映射的前缀也与返回地址不同。容器重建后文件可能丢失。 | 正式环境明确选择持久化对象存储或持久卷，统一返回地址与网关路径。用重建前的原地址验收重建后仍可读。 |
| 16 · 代码 | [反馈处理](../services/gin-template/internal/service/feedback_service.go#L161)先读状态，再用[整行保存](../services/gin-template/internal/repository/feedback_repository.go#L95)写回。两位客服同时处理时，后提交者可能覆盖先提交者的备注。处理后再查询用户失败也可能出现已完成却返回错误。 | 以待处理状态为条件更新，核对影响行数。并行处理同一工单时只接受一次，另一方收到明确的已处理结果。 |
| 17 · 实测 | [分类名称](../services/gin-template/internal/model/article.go#L16)全表唯一，但删除采用软删除。在临时库将默认分类“产品动态”标为已删除，重启触发[种子逻辑](../services/gin-template/pkg/database/seed.go#L198)再次插入，报 `idx_article_categories_name`、`SQLSTATE 23505`。服务继续运行，保留 2 个有效分类和 1 个已删除分类。 | 确定同名重建或恢复策略。初始化要识别历史删除记录，尊重运营删除意图。连续重启两次，无重复写入、无唯一冲突。 |
| 18 · 条件性 | [容器配置](../services/gin-template/config/config.docker.yaml#L5)和 [HTTP 服务](../services/gin-template/cmd/server/main.go#L128)给响应设置 60 秒写超时。[AI 流式转发](../services/gin-template/internal/api/handler/ai_handler.go#L145)没有续期写截止时间，读写错误直接返回。长回答可能在持续出字时中断，应用日志难以区分正常结束和中断。 | 针对流式响应设独立的空闲与总时限，记录结束原因。用模拟上游持续输出超过 60 秒，再验证中途断开能及时释放资源。 |
| 19 · 条件性 | [消息投递任务](../services/gin-template/cmd/server/main.go#L108)启动后没有对应的退出等待。[投递结果](../services/gin-template/internal/messagecenter/delivery.go#L66)虽留了 5 秒写回时间，主进程仍可能提前退出。中断任务在 5 分钟后转入“待确认”，降低了重复发送概率，但缺少自动核对依据。 | 关停时停止领单，限时等待在途发送和结果写回，记录渠道受理标识。验证滚动重启后已接受的消息不重复发送，未知结果可核对。 |
| 20 · 实测 | 计入跨包覆盖后，`MarkPaidAndGrant`、`grantInTx`、`CreateRefund`、`FinishRefund`、`ImportBill`、`ReconcileApple`、`Spend`、`Refund` 仍是 0%。[CI](../.github/workflows/template-ci.yml#L65)只做常规构建、vet 和测试，直接推送触发分支只有 main、master，当前的 0.0.1 还可通过 PR 或手动触发。 | 先给 01–11 增加可重复的 PostgreSQL 集成回归，真实外部渠道使用独立的可选验收。给实际发布分支或候选提交增加构建、迁移、竞态和业务一致性检查。 |

## P3　功能和工程维护

| 编号与证据 | 发现及影响 | 修复与验收 |
| --- | --- | --- |
| 21 · 代码 | [积分流水](../services/gin-template/internal/points/service.go#L238)已更新内存中的余额，`Spend` 和 `Refund` 在第 266、281 行返回时再次加减。例如余额 100 扣 20 后写入 80，却返回 60。当前会员调用方忽略该返回值，未见数据库重复扣款。 | 统一返回已写入的余额。验证返回值、账户余额和最后一条流水的余额一致。 |
| 22 · 代码 | [规则模型](../services/gin-template/internal/model/points.go#L27)和[管理页](../apps/crane-admin/src/pages/Membership/points.tsx#L408)提供兑换比例及单笔最低使用积分，[兑换订单](../services/gin-template/internal/membership/order.go#L291)按固定积分价处理，只读取启用状态。 | 若只支持固定价兑换，标明比例和门槛的适用范围，隐藏尚未生效的配置。按实际产品定义验收，避免运营误以为保存已改变兑换规则。 |
| 23 · 条件性 | [扫描上限为 5000](../services/gin-template/internal/wire/infra.go#L24)。超过上限时，[统计逻辑](../services/gin-template/internal/presence/redis_store.go#L276)只修正总量，平台与版本分布仍是截断后的数量。[历史采样](../services/gin-template/internal/presence/service.go#L300)沿用该分布，Redis 异常时[业务看板](../services/gin-template/internal/service/dashboard_service.go#L53)还会显示零在线。 | 平台数量用完整索引统计，版本分布显式标注截断，把“暂不可用”和“当前为零”分开。验收上限前后及 Redis 暂停三种状态。 |
| 24 · 实测 | [初始化入口](../services/gin-template/pkg/database/database.go#L147)始终执行[示例反馈初始化](../services/gin-template/pkg/database/seed.go#L278)。隔离空库采用 release 模式后产生 6 条演示反馈，[AI 数据摘要](../services/gin-template/internal/api/handler/ai_handler.go#L63)和管理端统计会读取它们。仓库将当前部署定位为 Demo，正式项目复用时尤其要注意。 | 区分基础数据与演示数据。正式空库应有必要的版本策略和字典，真实反馈为 0。演示实例可显式启用样例。 |
| 25 · 实测与文档核对 | [Swagger 产物](../services/gin-template/openapi/swagger.json)只有 4 条路径、7 个操作，源码已有 74 条 `@Router` 注释，且部分模块使用独立注册。[部署文档](../deploy/production/README.md#L65)的宿主机端口仍写 8080，[Compose](../deploy/production/docker-compose.yml#L80)实际映射到 8090。 | 更新接口定义与部署说明，CI 检测生成物差异。分别注明宿主机、容器入口和 Go 进程端口。检查版本、消息中心和会员接口均有请求及响应样例。 |

## 交付复核

审查期间工作区新增了 Apple 登录实现，已单独重新取样。完整工作区的本机构建、Linux 发布构建、vet、109 个顶层用例和竞态检测均通过，仍跳过 1 个真实渠道用例。只复制已跟踪文件的**当前工作区内容**时，构建同时缺少 `oauth.ProviderApple` 和 `oauth.ProviderHuawei`。当时 `pkg/oauth/apple.go`、`pkg/oauth/huawei.go`、`pkg/oauth/huawei_test.go` 均未跟踪。已提交的 `961390d` 本身可单独编译。此次补验未接入 Apple 或华为的真实服务。

建议按以下顺序处理，先确认发布可恢复，再确认订单与履约一致。

1. **发布前**　处理 01、02、14。由干净检出构建候选版本，演练数据库不可用、备份失败和恢复。记录候选提交号、镜像版本和实际恢复结果。
2. **收费前**　处理 03–11。使用脱敏的合成订单，逐笔核对订单、渠道回执、退款、积分流水、权益和看板。把首购、续订、旧周期到期和部分退款作为固定回归场景。
3. **日常迭代**　先处理用户偏好、账户删除和上传持久化，再补后台任务、数据报表和文档。将上述验收条件纳入 20 的持续集成检查。

### 本地复查命令

在 `services/gin-template` 目录中执行。以下命令只运行现有测试和构建，输出写到临时目录。真实渠道测试保持关闭。前述临时数据库启停、分类重启和看板 SQL 复算属于独立的手工检查。

```sh
out="$(mktemp -d)"
export MEMBERSHIP_SMOKE=0
go mod verify
go build -mod=readonly ./...
go vet -mod=readonly ./...
go test -mod=readonly -count=1 -coverprofile="$out/cover.out" ./...
go tool cover -func="$out/cover.out" | tail -1
go test -mod=readonly -count=1 -coverpkg=./... -coverprofile="$out/cross.out" ./...
go tool cover -func="$out/cross.out" | tail -1
go test -mod=readonly -race -count=1 ./...
go test -mod=readonly -shuffle=on -count=3 ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly -trimpath -ldflags="-s -w" -o "$out/server" ./cmd/server
gofmt -l cmd internal pkg
```
