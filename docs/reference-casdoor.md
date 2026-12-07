# 参考：Casdoor

> 状态：2026-12-07 评估后决定**不引入**。本文只记录结论和可借鉴的设计点，不作为实施方案。

## 为什么不采用

- **形态不匹配**：beego `main` 包 + 内嵌 React 控制台 + 独立库表 + 启动自动迁移，只能作为独立服务运行，无法编译进业务进程。
- **同步成本**：上游两周发 5 个版本（v4.30 → v4.34）。改源码 = 每次升级都要合并并重新删一遍功能；不改源码 = "砍功能"只能靠配置和网关，不能真删。
- **与既定方案重复**：采用原生登录 + BFF 自签 token 之后，它剩下的价值只有用户表、发码、第三方换票和管理台，不足以多养一个服务。
- **附带负担**：支付/订阅、LDAP/RADIUS/SCIM、权限引擎都没有模块级开关，不配置也会留在控制台里。

## 可借鉴的设计点

| 设计点 | 参考位置 | 借鉴什么 |
| --- | --- | --- |
| 授权类型取舍 | `docs/how-to-connect/oauth` | 授权码 + PKCE、密码模式、验证码模式各自适用边界；验证码模式为何拒绝 MFA 用户 |
| Token 设计 | 同上 | claims 结构；refresh 与 client_secret 的绑定关系；PKCE 下免 secret 的公共客户端如何刷新 |
| 领域模型 | `object/` | organization / application / provider / cert 的层次划分，一个应用对应多个回调地址 |
| 管理台信息架构 | `web/src/pages` | 用户列表、会话、审计记录、Webhook 的字段与操作组织方式 |
| 登录页配置项 | 应用级 UI 定制 | 主题、字段显隐、注册项、provider 排序——可当自研"登录页配置"的需求清单 |
| 薄客户端 SDK | `casdoor-go-sdk` | 只依赖 `net/http` + jwt + oauth2，接口薄、无框架绑定，适合当适配层范本 |

## 参考时的边界

- 抄设计可以；直接复制代码需保留 Apache-2.0 声明。
- 别把它的 `User` 结构体整体搬进业务模型——那是 IAM 视角（owner、organization、balance、permission），不是业务视角。
- 需要 MFA / Passkey / SCIM / SAML 时，先看它怎么设计流程，再决定自研还是接第三方，别从零发明。

## 链接

- 仓库：https://github.com/casdoor/casdoor
- 文档：https://casdoor.ai/zh/docs/overview
- Go SDK：https://github.com/casdoor/casdoor-go-sdk
