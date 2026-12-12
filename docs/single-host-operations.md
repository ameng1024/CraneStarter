# 单机任务、告警、消息和反馈工单

适用范围为一个 Go API 进程和现有 PostgreSQL。服务启动时自动迁移六张表并初始化任务、告警策略、工单通知模板。发布时先更新服务端，再更新管理后台和原生 App。不要同时运行多个启用调度的 API 副本。旧客户端仍能提交反馈。

| 管理入口 | 查看权限 | 修改权限 |
| --- | --- | --- |
| 系统 → 定时任务、异常告警 | system.settings.read | system.settings.write |
| 用户运营 → 反馈工单 | system.settings.read | system.settings.write |
| 用户运营 → 消息中心 | messages.read | messages.write |

## 定时任务

Go 进程每 10 秒检查一次到期任务。周期以最近一次启动时间为准，支持 1 至 1440 分钟。初次启动立即调度。重启时恢复配置，过期的任务执行一次，不补跑每一个错过的周期。中断的任务在下次启动后重新调度。任务处理函数需要能安全地重复执行并响应上下文取消。

| 标识 | 默认间隔 | 用途 |
| --- | --- | --- |
| orders | 1 分钟 | 关闭超时待付款订单 |
| entitlements | 10 分钟 | 扫描到期权益并记录流水 |
| apple | 2 分钟 | 将未处理完的苹果通知重新入队，未配置苹果渠道时跳过 |
| presence | 5 分钟 | 清理在线会话索引，依赖原有 Redis |
| retention | 24 小时 | 清理超过 30 天的执行记录和已恢复告警 |

同一任务不重叠执行。失败后等待 3 秒重试，默认重试一次，可配置为 0 至 3 次。每次尝试提供 10 分钟的上下文时限。暂停只影响自动执行，手动执行会重置周期。暂停订单或权益检查会延迟业务状态更新。新增任务在服务端 `internal/api/handler/operations.go` 用固定标识注册。消息投递、苹果通知消费、苹果每日对账与在线人数采样仍使用原有后台循环。

## 异常告警

每 15 秒检查主机采样、服务端错误、数据库、任务结果和外部投递状态。CPU、内存和根分区默认分别在连续 3 次达到 90% 时告警，可调整。容器中磁盘数据取当前进程可见的根分区。5 分钟内至少 10 次服务端错误、10 分钟内至少 3 条投递失败或待确认、任务重试耗尽都会触发告警。异常持续时只产生一次通知，条件解除后标记恢复。

默认仅在后台记录。需要主动通知时配置现有 SMTP，再到告警设置填写接收邮箱。数据库不可用时依赖进程上一次读到的策略发信，恢复连接后补记事件。整机断电或进程退出需要独立的外部可用性检测。

## 消息与工单

在消息中心维护模板，发布时选择模板并替换文案中的占位符。短信和邮件沿用固定的外部提醒文案，实际内容在站内查看。短信与邮件页按渠道和状态筛选站内消息的外部提醒，汇总最近 24 小时的提醒。已提交表示供应商接口接受请求，实际到达状态取决于渠道。验证码、系统告警邮件不计入该统计。

登录用户从「意见反馈 → 我的工单」查看本人提交的问题。客服在反馈工单中回复，用户可以继续追问。回复、站内提醒和可选外部投递记录在同一事务中写入。「工单回复提醒」为自动发送模板，默认仅发站内信。外部渠道仅在明确启用后使用，并遵循用户通知偏好。内部备注与公开回复分开，客服有未发送草稿时须先发送或清空再结单。已处理的工单只读。游客提交仍通过预留联系方式处理。

## 接口速查

路径均相对于 `/api/v1`，成功时业务码为 0。

| 请求 | 用途 |
| --- | --- |
| GET /system/operations/jobs | 已注册的任务 |
| PUT /system/operations/jobs/:key | 保存 enabled、minutes、retries |
| POST /system/operations/jobs/:key/run | 手动启动，结果查执行记录 |
| GET /system/operations/runs | 按 key、failed 筛选最近 200 条 |
| GET /system/operations/alerts | 策略与最近 200 条事件，未恢复优先 |
| PUT /system/operations/alerts | 保存 cpu、memory、disk、samples、email |
| GET、POST /system/messages/templates | 查询、新建模板 |
| PUT、DELETE /system/messages/templates/:id | 编辑、删除模板，内置工单模板不可删除 |
| GET /system/messages/deliveries | 按 page、channel、status、message_id 查询外部提醒 |
| POST /feedback | 已有反馈提交接口 |
| GET /tickets | 本人列表，page 从 1 开始，每页 20 条，more 表示可继续翻页 |
| GET、POST /tickets/:id/replies | 本人对话与追问，content 为 1 至 1000 字 |
| GET、POST /system/feedbacks/:id/replies | 客服查看与公开回复 |
| PATCH /system/feedbacks/:id | 原结单接口，status 为 done，admin_note 仅供内部查看 |
