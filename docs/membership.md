# 会员权益模块（membership）

借鉴 RevenueCat 的「权益（Entitlement）为中心、渠道只是供货来源」模型，落地在国内支付链路：微信支付、支付宝、Apple 内购，加上卡密与后台手动发放。代码在 `services/gin-template/internal/membership/`。

## 核心概念

| 概念 | 说明 |
| --- | --- |
| `membership_entitlements` | 权益定义，客户端只认 `key`（如 `premium`），不认商店商品 ID |
| `membership_plans` | 售卖套餐，绑定权益 + 有效天数 + 各渠道商品 ID，可远程上下架与改价 |
| `membership_user_entitlements` | 用户当前生效权益，`user_id + entitlement_key` 唯一，一条记录聚合续期结果 |
| `membership_orders` | 统一订单，`order_no` 与渠道交易号双索引，回调幂等的锚点 |
| `membership_entitlement_logs` | 权益变更流水，发放 / 续期 / 收回 / 冻结 / 到期全部留痕 |
| `membership_voucher_cards` | 卡密，线下与社群发放 |
| `membership_apple_notifications` | 苹果服务端通知落库，支持重试与去重 |

## 数据表（GORM AutoMigrate 自动创建）

服务启动时 `pkg/database` 会迁移下列表，并额外创建一条部分唯一索引：

```sql
CREATE UNIQUE INDEX IF NOT EXISTS idx_membership_orders_channel_trade
    ON membership_orders (channel, channel_trade_no)
    WHERE channel_trade_no <> '';
```

等价的 PostgreSQL DDL 参考：

```sql
CREATE TABLE membership_entitlements (
    id BIGSERIAL PRIMARY KEY,
    key VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(128) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE TABLE membership_plans (
    id BIGSERIAL PRIMARY KEY,
    plan_key VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(128) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    original_price BIGINT NOT NULL DEFAULT 0,
    sale_price BIGINT NOT NULL DEFAULT 0,
    type VARCHAR(32) NOT NULL DEFAULT 'one_time',
    duration_days INT NOT NULL DEFAULT 0,
    stack_strategy VARCHAR(32) NOT NULL DEFAULT 'append',
    available_channels JSONB NOT NULL DEFAULT '[]',
    entitlement_keys JSONB NOT NULL DEFAULT '[]',
    channel_skus JSONB NOT NULL DEFAULT '{}',
    sort INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE TABLE membership_user_entitlements (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    entitlement_key VARCHAR(64) NOT NULL,
    start_at TIMESTAMPTZ NOT NULL,
    expire_at TIMESTAMPTZ,
    source_channel VARCHAR(32) NOT NULL DEFAULT '',
    source_order_id BIGINT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    CONSTRAINT idx_membership_user_entitlement UNIQUE (user_id, entitlement_key)
);

CREATE TABLE membership_orders (
    id BIGSERIAL PRIMARY KEY,
    order_no VARCHAR(64) NOT NULL UNIQUE,
    user_id VARCHAR(36) NOT NULL,
    plan_key VARCHAR(64) NOT NULL,
    title VARCHAR(200) NOT NULL DEFAULT '',
    channel VARCHAR(32) NOT NULL,
    channel_trade_no VARCHAR(128),
    amount BIGINT NOT NULL DEFAULT 0,
    currency VARCHAR(8) NOT NULL DEFAULT 'CNY',
    status VARCHAR(32) NOT NULL,
    app_account_token VARCHAR(64),
    raw_callback JSONB,
    paid_at TIMESTAMPTZ,
    refund_at TIMESTAMPTZ,
    expire_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE TABLE membership_entitlement_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    entitlement_key VARCHAR(64) NOT NULL,
    action VARCHAR(32) NOT NULL,
    old_expire_at TIMESTAMPTZ,
    new_expire_at TIMESTAMPTZ,
    source_channel VARCHAR(32) NOT NULL DEFAULT '',
    source_order_id BIGINT,
    operator_id VARCHAR(36) NOT NULL DEFAULT '',
    remark TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ
);

CREATE TABLE membership_voucher_cards (
    id BIGSERIAL PRIMARY KEY,
    card_code VARCHAR(64) NOT NULL UNIQUE,
    plan_key VARCHAR(64) NOT NULL,
    batch_no VARCHAR(64) NOT NULL DEFAULT '',
    status VARCHAR(16) NOT NULL DEFAULT 'unused',
    used_user_id VARCHAR(36) NOT NULL DEFAULT '',
    used_at TIMESTAMPTZ,
    expire_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE TABLE membership_apple_notifications (
    id BIGSERIAL PRIMARY KEY,
    notification_id VARCHAR(64) NOT NULL UNIQUE,
    type VARCHAR(64) NOT NULL DEFAULT '',
    subtype VARCHAR(64) NOT NULL DEFAULT '',
    transaction_id VARCHAR(64) NOT NULL DEFAULT '',
    environment VARCHAR(16) NOT NULL DEFAULT '',
    status VARCHAR(16) NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    signed_payload TEXT NOT NULL,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
```

## 接口

统一响应 `{ "code": 0, "message": "success", "data": ... }`。

### 公开

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/membership/plans?channel=apple` | 付费墙套餐，只返回该渠道商品 ID |
| POST | `/api/v1/membership/callbacks/wechat` | 微信支付结果通知 |
| POST | `/api/v1/membership/callbacks/alipay` | 支付宝异步通知 |
| POST | `/api/v1/membership/callbacks/apple` | 苹果服务端通知 V2 |

### 登录用户

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/membership/customer-info` | 权益快照与 `active_keys` |
| POST | `/api/v1/membership/orders` | 下单 `{plan_key, channel}`，金额由后端取 |
| GET | `/api/v1/membership/orders` | 我的订单 |
| GET | `/api/v1/membership/orders/:order_no` | 订单状态轮询 |
| POST | `/api/v1/membership/apple/verify` | 上报 `transaction_id`，服务端向苹果核验 |
| POST | `/api/v1/membership/vouchers/redeem` | 卡密核销 |

### 管理端（`/api/v1/system/membership`）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET/POST | `/plans` | 套餐列表 / 新建 |
| PUT/DELETE | `/plans/:id` | 更新 / 下架 |
| GET/POST | `/entitlements` | 权益定义列表 / 新建 |
| PUT/DELETE | `/entitlements/:id` | 更新 / 停用 |
| GET | `/orders`、`/orders/:order_no` | 订单查询 |
| POST | `/orders/:order_no/refund` | 登记退款（商户后台发起后同步本地并回收权益） |
| GET | `/users/:user_id/entitlements` | 用户权益 |
| POST | `/users/:user_id/entitlements/grant` | 手动发放（记录操作人） |
| POST | `/users/:user_id/entitlements/revoke` | 收回权益 |
| PATCH | `/users/:user_id/entitlements/:key` | 冻结 / 解冻 |
| GET | `/entitlement-logs` | 权益变更流水 |
| GET/POST | `/vouchers`、`/vouchers/batch` | 卡密查询 / 批量生成 |
| GET | `/stats` | 运营概览 |
| POST | `/reconcile/apple` | 手动触发苹果对账 |

## 关键规则

1. **金额只来自后端套餐**：`POST /orders` 只接受 `plan_key` 与 `channel`，前端传价格无效。
2. **回调幂等**：订单行锁 + 状态判断 + 渠道交易号唯一索引，重复回调不会重复发放；金额不一致直接拒绝。
3. **叠加策略**：`append` 在剩余有效期上累加，`replace` 覆盖；永久权益叠加后仍为永久；苹果交易以 `expiresDate` 为权威到期时间。
4. **苹果校验是权威源**：客户端只上报 `transaction_id`，服务端调 App Store Server API 查询，并用 JWS 证书链验签到 Apple Root CA G3；根证书不可用时拒绝校验，不降级放行。
5. **退款回收**：按「这笔订单实际发放过的权益」逐项扣减套餐时长（不早于当前时间），叠加购买时也能扣对；永久权益不自动缩短，需人工处理。微信 / 支付宝退款不会主动回调本站，需在商户后台发起后用 `POST /orders/:order_no/refund` 登记；苹果退款走服务端通知，`revoke_on_refund=false` 时只记日志不回收。
6. **到期与关单**：每分钟关闭超时未支付订单，每 10 分钟扫描到期权益并写 `expire` 流水。
7. **苹果通知不丢**：先验签落库再入内存队列，失败按指数退避重试 6 次，重启后自动恢复 `pending` 通知；队列满或进程中断时，每 2 分钟补偿扫描 `pending/failed` 重新入队；另有每日对账兜底。
8. **管理端审计**：手动发放 / 收回 / 冻结都必须写 `operator_id`，返回给客户端的 `customer-info` 不含订单与渠道流水。
9. **宽限期不误回收**：`DID_FAIL_TO_RENEW` 只有不在 `GRACE_PERIOD` 且交易已过期时才失效权益，扣款重试期内用户仍可用；`EXPIRED` / `GRACE_PERIOD_EXPIRED` 立即失效。
10. **交易归属校验**：客户端上报的交易号若已绑定其他账号直接拒绝；无本地订单且没带 `appAccountToken` 的交易一律拒绝，避免他人交易号被认领。

## 配置

`config/config.yaml` 新增 `payment` 与 `apple` 两段，留空即视为未启用对应渠道（只影响该渠道，不影响服务启动）。

```yaml
payment:
  wechat:
    app_id: ""
    mch_id: ""
    serial_no: ""
    api_v3_key: ""
    private_key_path: ""
    notify_url: ""
  alipay:
    app_id: ""
    private_key: ""
    public_key: ""
    notify_url: ""
    return_url: ""
    is_prod: false

apple:
  bundle_id: ""
  issuer_id: ""
  key_id: ""
  private_key_path: ""
  environment: production
  root_ca_path: ""
  revoke_on_refund: true
  reconcile_enabled: true
```

回调地址需与外网网关一致：

生产环境 nginx 把 `/admin/api/` 反代到后端 `/api/`，因此对外地址带 `/admin` 前缀（与 `.env.example` 一致）：

- `https://crane.aurvis.com.cn/admin/api/v1/membership/callbacks/wechat`
- `https://crane.aurvis.com.cn/admin/api/v1/membership/callbacks/alipay`
- `https://crane.aurvis.com.cn/admin/api/v1/membership/callbacks/apple`（填入 App Store Connect 的 App Store Server Notifications V2）

自建其他环境时按同样规则拼：`https://<域名>/<网关前缀>/api/v1/membership/callbacks/*`，前缀不一致会导致渠道回调 404、订单永远停在「待支付」。

## 客户端接入顺序

1. `GET /membership/plans?channel=<wechat|alipay|apple>` 渲染付费墙。
2. `POST /membership/orders` 拿到支付参数：
   - `wechat_native`：`code_url` 生成二维码；
   - `alipay_page`：跳转 `pay_url`；
   - `apple_iap`：用 `product_id` 发起 StoreKit 购买，并把 `app_account_token` 原样传入（StoreKit 2 的 `appAccountToken`）。
3. 支付完成后：
   - 微信 / 支付宝：等回调，客户端轮询 `GET /orders/:order_no`；
   - 苹果：把 `transaction_id` POST 到 `/membership/apple/verify`。
4. `GET /membership/customer-info` 拿 `active_keys` 控制功能开关，App 启动与进入会员页各拉一次。

## 管理端页面

`apps/crane-admin/src/pages/membership/`，一级菜单「会员管理」，与系统管理平级：

| 页面 | 能力 |
| --- | --- |
| `plans.tsx` | 套餐列表、新建 / 编辑（价格、天数、叠加策略、售卖渠道、渠道商品 ID、绑定权益）、下架 |
| `orders.tsx` | 订单筛选（状态 / 渠道 / 订单号）、收入与会员概览 |
| `users.tsx` | 按用户 ID 查权益、按套餐或权益发放、冻结 / 解冻、收回 |

## 边界

- 消耗型资产（积分、次数）不进入 `membership_user_entitlements`，应走独立资产流水表。
- 国内安卓商店内购（华为 / 小米 / OPPO / vivo）尚未接入，模型已预留 `channel`，新增适配器即可。
- 苹果退款按「扣减套餐时长」回收；永久权益不自动缩短，需人工确认。
- 微信 / 支付宝目前只做 Native 扫码与电脑网站支付，移动端 APP 支付（`V3TransactionApp` / `alipay.trade.app.pay`）未实现，App 内安卓走网页支付需自行评估。
- 微信 / 支付宝退款无回调通知，需运营在商户后台退款后到管理端登记，否则权益不会回收；建议后续接退款查询任务做自动核对。
- 敏感配置（支付宝应用私钥、微信 API v3 密钥、Apple `.p8`）目前走环境变量，能出现在 `docker inspect` 输出里；长期应改为只挂载文件（微信私钥与 Apple 密钥已是文件挂载）。
- 生产容器以 root 运行，建议后续加非 root 用户与只读根文件系统。
- `membership_apple_notifications` 无清理策略，量大后需按 `created_at` 归档（保留 90 天即可）。
- 管理端只有角色级 `canAdmin`，没有细分权限，也没有套餐增删改的独立审计表（权益变更已有流水）。

## 渠道自检（真实凭据）

`internal/membership/channel_smoke_test.go` 提供了三渠道连通性自检，默认跳过，只在显式开启时跑：

```bash
cd services/gin-template
MEMBERSHIP_SMOKE=1 \
PAYMENT_WECHAT_APP_ID=... PAYMENT_WECHAT_MCH_ID=... PAYMENT_WECHAT_SERIAL_NO=... \
PAYMENT_WECHAT_API_V3_KEY=... PAYMENT_WECHAT_PRIVATE_KEY_PATH=/path/wechat_apiclient_key.pem \
PAYMENT_ALIPAY_APP_ID=... PAYMENT_ALIPAY_PRIVATE_KEY=... PAYMENT_ALIPAY_PUBLIC_KEY=... \
APPLE_BUNDLE_ID=... APPLE_ISSUER_ID=... APPLE_KEY_ID=... \
APPLE_PRIVATE_KEY_PATH=/path/apple_authkey.p8 APPLE_ROOT_CA_PATH=/path/AppleRootCA-G3.pem \
go test ./internal/membership -run TestChannelSmoke -v
```

- 微信：真实创建一笔 1 分 Native 订单并立即关闭，返回 `weixin://` 即通。
- 支付宝：生成电脑网站支付链接后真实请求网关，网关接受签名（不出现「验签错误」）即通。
- 苹果：用不存在的交易号探测，返回 404 / `Invalid transaction id` 说明 JWT 鉴权通过；返回 401 说明 issuer / key id / 私钥不匹配。

微信回调有两种验签模式：商户平台申请了「平台证书」时走证书下载；只申请了「微信支付公钥」时，必须配 `PAYMENT_WECHAT_PUBLIC_KEY_ID` + `PAYMENT_WECHAT_PUBLIC_KEY`，否则下载证书会返回 `RESOURCE_NOT_EXISTS`、回调永远 500、订单停在待支付（2026-12-10 生产实测踩到）。

生产（2026-12-10）现用泡泡题库同一微信商户号与支付宝应用调通：`APPLE_*` 暂不启用，避免别的 App 的交易被认领成本站权益；CraneStarter 有自己的 App 与商品后再填。
