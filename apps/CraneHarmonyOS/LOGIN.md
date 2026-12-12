# 鸿蒙第三方登录

登录页使用华为 Account Kit、微信 OpenSDK 和 QQ 互联。开发包默认不附带业务应用 ID，便于在未开通平台服务时调试账号和短信登录。

在 `entry/src/main/module.json5` 中填写本应用的公开标识。平台登记的包名和签名须匹配安装包。不要把任何应用密钥放进客户端。

| 渠道 | 模块 metadata | 其他配置 |
| --- | --- | --- |
| 华为 | `client_id` | 在华为开发者中心开通华为账号服务，服务端配置同一客户端的 `OAUTH_HUAWEI_CLIENT_ID` 和 `OAUTH_HUAWEI_CLIENT_SECRET` |
| 微信 | `wechat_app_id` | 在微信开放平台配置鸿蒙应用，服务端配置 `OAUTH_WECHAT_APP_ID` 和 `OAUTH_WECHAT_APP_SECRET` |
| QQ | `qq_app_id` | 将 EntryAbility 的 `qqopenapi` 回调 host 从 0 改为同一个数字 ID，服务端配置 `OAUTH_QQ_APP_ID` |

现有后端每个渠道只支持一组应用配置。与安卓共用后端时，先核对平台是否共用 ID。两端 ID 不同时需要扩展后端客户端配置，不能直接覆盖安卓的配置。

## 华为账号一键登录

登录首页优先使用 Account Kit 的纯文本一键登录按钮。应用需开通一键登录所需权限，配置真实 Client ID。匿名取号使用 `quickLoginAnonymousPhone` 和 `forceAuthorization = false`，仅展示返回的脱敏号码。预取号失败、超时或缺少配置时回退到普通华为账号按钮。未勾选协议不会提交登录请求。

一键登录页提供华为账号用户认证协议、用户协议和隐私政策。点击其他方式可切换至密码、验证码、微信和 QQ，切换时清空勾选。首次授权仍走现有短信验证绑定流程，服务端不使用脱敏号码绑定用户。

[华为登录设计指南](https://developer.huawei.com/consumer/cn/doc/design-guides/id-0000001880001344/) · [一键登录开发指南](https://developer.huawei.com/consumer/cn/doc/harmonyos-guides/account-phone-unionid-login/)

## 验收

1. 部署支持华为渠道的后端，完成平台配置后重新签名安装。
2. 未勾选协议时三个按钮都不会发起授权。勾选后分别检查取消授权、授权失败与成功回调。
3. 首次登录进入手机号绑定，手动勾选协议后方可获取验证码。绑定成功后退出，再次授权应进入原账号。
4. 进程被回收后需重新发起授权。取消或超时的旧回调不得继续登录。

[华为账号接入说明](https://developer.huawei.com/consumer/cn/doc/harmonyos-faqs/account-kit-faq-0001/) · [后端接口](../../services/gin-template/docs/API.md)
