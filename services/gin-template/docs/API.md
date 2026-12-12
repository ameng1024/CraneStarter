# API 接口文档

本文档列出常用接口与联调示例。已注解接口的请求参数和响应结构见 [Swagger](../openapi/swagger.json)。

## 基础信息

- **Base URL**: `http://localhost:8080`
- **API Version**: v1
- **API Prefix**: `/api/v1`

## 通用响应格式

大部分业务接口使用以下 JSON 格式。客户端需要同时检查 HTTP 状态和业务码。

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

- `code`: 状态码，0 表示成功，其他值表示错误
- `message`: 响应消息
- `data`: 响应数据，可选

## 错误码说明

| Code | 含义 |
|------|------|
| 0 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源未找到 |
| 429 | 请求过于频繁 |
| 500 | 服务器内部错误 |

## 接口列表

### 1. 健康检查

检查服务是否正常运行。

**请求:**

```
GET /health
```

**响应:**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "status": "ok"
  }
}
```

---

### 2. 用户注册

创建新用户。

**请求:**

```
POST /api/v1/users
Content-Type: application/json
```

**请求体:**

```json
{
  "username": "string (required, min=6, max=20, no spaces)",
  "email": "string (required, email format)",
  "password": "string (required, min=6)",
  "age": "integer (optional, 0-130)"
}
```

**响应:**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "uuid",
    "username": "testuser",
    "email": "test@example.com",
    "age": 25,
    "created_at": "2023-01-01 12:00:00",
    "updated_at": "2023-01-01 12:00:00"
  }
}
```

**错误响应:**

```json
{
  "code": 400,
  "message": "user already exists"
}
```

---

### 3. 用户登录

用户登录并获取 JWT token。

**请求:**

```
POST /api/v1/auth/login
Content-Type: application/json
```

**请求体:**

```json
{
  "username": "string (required)",
  "password": "string (required)"
}
```

**响应:**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user_id": "uuid",
    "username": "testuser"
  }
}
```

**错误响应:**

```json
{
  "code": 400,
  "message": "invalid username or password"
}
```

---

### 4. 获取用户列表

获取用户列表（分页）。

**请求:**

```
GET /api/v1/users?page=1&page_size=10
```

**查询参数:**

- `page`: 页码，默认 1
- `page_size`: 每页数量，默认 10，最大 100

**响应:**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "page": 1,
    "page_size": 10,
    "list": [
      {
        "id": "uuid",
        "username": "user1",
        "email": "user1@example.com",
        "age": 25,
        "created_at": "2023-01-01 12:00:00",
        "updated_at": "2023-01-01 12:00:00"
      }
    ]
  }
}
```

---

### 5. 获取用户详情

根据用户 ID 获取用户信息。

**请求:**

```
GET /api/v1/users/:id
```

**路径参数:**

- `id`: 用户 ID (uuid)

**响应:**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "uuid",
    "username": "testuser",
    "email": "test@example.com",
    "age": 25,
    "created_at": "2023-01-01 12:00:00",
    "updated_at": "2023-01-01 12:00:00"
  }
}
```

**错误响应:**

```json
{
  "code": 404,
  "message": "user not found"
}
```

---

### 6. 更新用户信息

更新用户信息（需要认证）。

**请求:**

```
PUT /api/v1/users/:id
Authorization: Bearer <token>
Content-Type: application/json
```

**路径参数:**

- `id`: 用户 ID (uuid)

**请求头:**

- `Authorization`: Bearer token

**请求体:**

```json
{
  "username": "string (optional, 6-20 when changed)",
  "email": "string (optional, email format)",
  "age": "integer (optional, 0-130)"
}
```

**响应:**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "uuid",
    "username": "newusername",
    "email": "newemail@example.com",
    "age": 26,
    "created_at": "2023-01-01 12:00:00",
    "updated_at": "2023-01-02 12:00:00"
  }
}
```

**错误响应:**

```json
{
  "code": 401,
  "message": "unauthorized"
}
```

---

### 7. 删除用户

删除用户（需要认证和管理员权限）。

**请求:**

```
DELETE /api/v1/users/:id
Authorization: Bearer <token>
```

**路径参数:**

- `id`: 用户 ID (uuid)

**请求头:**

- `Authorization`: Bearer token

**响应:**

```json
{
  "code": 0,
  "message": "success"
}
```

**错误响应:**

```json
{
  "code": 401,
  "message": "unauthorized"
}
```

```json
{
  "code": 403,
  "message": "forbidden"
}
```

---

## 认证与账户接口（官网 / App）

### 发送邮箱验证码

```
POST /api/v1/auth/password/code
```

请求体：

```json
{ "email": "user@example.com", "scene": "register" }
```

`scene` 取 `register`（注册）或 `reset`（找回密码）；注册场景下邮箱已存在会直接报错。
同一个 IP 每小时最多 20 次，超限返回 429。本地未配置 SMTP 时响应里带 `debug_code` 便于联调。

### 注册（必须带验证码）

```
POST /api/v1/auth/register
```

```json
{
  "username": "string (6-20, no spaces)",
  "email": "user@example.com",
  "code": "6 位数字验证码",
  "password": "string (8-64, 字母+数字)",
  "agree": true
}
```

验证码一次有效、10 分钟过期；注册成功直接返回 token 与用户信息，自动登录。

### 找回密码

```
POST /api/v1/auth/password/reset
```

```json
{ "email": "user@example.com", "code": "123456", "new_password": "string (8-64)" }
```

重置成功后该账号所有历史 token 立即失效（token 版本号 +1），需重新登录。

### 手机号验证码（登录 / 注册 / 重置密码共用）

登录、注册、重置密码、绑定手机号共用腾讯云短信模板 `2797623`：
`验证码为：{1}，您正在使用，若非本人操作，请勿泄露。`

```
POST /api/v1/auth/phone/code
```

```json
{ "phone": "13800138000", "scene": "login" }
```

`scene` 取 `login` / `register` / `reset`：

- `register`：手机号已注册直接返回「该手机号已注册」。
- `login` / `reset`：未注册手机号也返回成功结构，但不落库、不发短信，避免账号枚举。
- 同一手机号同一场景 60 秒冷却，一小时最多 5 条；验证码 5 分钟有效，错 5 次作废。
- 未配置腾讯云短信时：开发环境返回 `debug_code`，生产环境返回 503「短信服务未配置」。

### 手机号登录

```
POST /api/v1/auth/phone/login
```

```json
{ "phone": "13800138000", "code": "123456" }
```

验证码一次有效；登录成功返回与账号密码登录一致的 `token / user_id / username / role`。

### 手机号注册

```
POST /api/v1/auth/phone/register
```

```json
{ "phone": "13800138000", "code": "123456", "nickname": "可选", "agree": true }
```

注册即登录。手机号账号默认没有密码，需要密码登录时走下面的重置密码设置。

### 手机号重置密码

```
POST /api/v1/auth/phone/password/reset
```

```json
{ "phone": "13800138000", "code": "123456", "password": "string (8-64, 字母+数字)" }
```

重置成功后旧 token 全部失效；设置过密码后可以用 `POST /api/v1/auth/login`
传 `{"phone":"...","password":"..."}` 密码登录。

### 第三方登录（微信 / QQ / 华为）

客户端 SDK 授权完成后把凭据交给服务端，由服务端向平台核实；密钥只在服务端。

```
POST /api/v1/auth/oauth/login
```

```json
{ "provider": "wechat", "code": "微信 SDK 返回的授权码" }
{ "provider": "huawei", "code": "Account Kit 返回的 authorizationCode" }
{ "provider": "qq", "access_token": "QQ SDK 返回的 token", "open_id": "QQ SDK 返回的 openid" }
```

华为登录需在后端设置 `OAUTH_HUAWEI_CLIENT_ID` 和 `OAUTH_HUAWEI_CLIENT_SECRET`。客户端只填公开 ID。服务端使用[华为授权码换取凭证](https://developer.huawei.com/consumer/cn/doc/harmonyos-references-V5/account-api-obtain-user-token-V5/)后，再[解析凭证](https://developer.huawei.com/consumer/cn/doc/harmonyos-references/account-api-get-token-info/)获取身份。

- 这个第三方身份已绑定过手机号：直接返回登录态（`token / user_id / username / nickname / phone / role`）。
- 第一次登录：返回 `bind_required: true`、`ticket`（10 分钟有效）和第三方昵称 `nickname`，客户端接着走下面两步。

```
POST /api/v1/auth/oauth/phone/code
```

```json
{ "ticket": "上一步拿到的 ticket", "phone": "13800138000" }
```

发送规则与 `/auth/phone/code` 一致（60 秒冷却、一小时最多 5 条、5 分钟有效），未配置短信时开发环境返回 `debug_code`。没有有效 ticket 不发短信。

```
POST /api/v1/auth/oauth/bind
```

```json
{ "ticket": "...", "phone": "13800138000", "code": "123456", "agree": true }
```

绑定即登录，返回登录态。手机号已有账号时，第三方身份绑到这个账号上；两边都没有时新建账号（没有密码）。

不会自动合并账号：这个第三方身份已经属于账号 A 时，只能用 A 的手机号完成绑定，否则返回「该第三方账号已绑定了其他手机号」。

错误：渠道未配置返回 503「该登录方式暂未开放」；凭据失效返回 400「授权已失效，请重新授权」；平台不可用返回 503；ticket 过期返回 400「授权信息已过期，请重新登录」。

微信按 openid 找账号，找不到再按 unionid：开放平台同一主体下的 Android、iOS 应用 openid 不同、unionid 相同，能落到同一个账号上。

### 后台手机验证码登录

`POST /api/v1/auth/sms-code` 只对绑定过手机号的系统账号下发验证码；
`POST /api/v1/auth/login` 传 `{"type":"mobile","phone":"...","code":"..."}` 完成登录。
短信通道与上面的 C 端验证码共用。

### 后台用户运维接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/users?keyword=&role=&sort=&order=&page=&page_size=` | 列表；`role` 取 `admin/user`，`sort` 取 `created_at/username/last_login_at/email`，`order` 取 `asc/desc` |
| POST | `/api/v1/users/:id/password` | 管理员重置密码，body `{"password":"..."}`，同时强制该用户全部设备下线 |
| PATCH | `/api/v1/users/:id/status` | 启用/禁用，body `{"disabled":true}`；禁用后已登录的请求立刻 403 |
| POST | `/api/v1/users/:id/logout-all` | 强制下线，空 body；该用户旧 token 立刻 401 |

以上接口均要求系统管理员 token。禁用、重置密码、改密、注销、强制下线都会让旧 token 失效：
中间件每次请求校验 token 里的 `ver` 与库中 `token_version` 是否一致，不一致返回 401「登录已失效，请重新登录」。

---

## 认证说明

需要认证的接口需要在请求头中包含 JWT token：

```
Authorization: Bearer <your_token>
```

token 可以通过登录接口获取，默认有效期 24 小时（可在配置文件中修改）。服务端会校验 token 版本号，账号被禁用、改密、重置密码或强制下线后旧 token 立即失效。

## 限流说明

部分接口启用了限流保护：

- 限制：每秒 100 个请求
- 突发：200 个请求
- 超出限制将返回 429 状态码

## 使用示例

### cURL 示例

```bash
# 注册用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}'

# 登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'

# 获取用户列表
curl http://localhost:8080/api/v1/users

# 更新用户（需要替换 token 和 user_id）
curl -X PUT http://localhost:8080/api/v1/users/{user_id} \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{"username":"newusername"}'
```

### JavaScript 示例

```javascript
// 注册用户
const register = async () => {
  const response = await fetch('http://localhost:8080/api/v1/users', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      username: 'testuser',
      email: 'test@example.com',
      password: 'password123',
      age: 25
    })
  });
  return await response.json();
};

// 登录
const login = async () => {
  const response = await fetch('http://localhost:8080/api/v1/auth/login', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      username: 'testuser',
      password: 'password123'
    })
  });
  const data = await response.json();
  return data.data.token;
};

// 获取用户信息（需要 token）
const getUser = async (userId, token) => {
  const response = await fetch(`http://localhost:8080/api/v1/users/${userId}`, {
    headers: {
      'Authorization': `Bearer ${token}`
    }
  });
  return await response.json();
};
```

## 更新日志

- **v1.0.0** (2024-01-01)
  - 初始版本
  - 用户注册、登录、CRUD 功能
  - JWT 认证
  - 基本中间件支持

## 运行状态与客户端联调

本地默认入口为 `http://localhost:8080`。合并部署时宿主机回环端口为 8090，容器 Nginx 入口为 8080，Go 服务监听 9000。`GET /health` 只做存活检查，`GET /ready` 会在两秒内查询主数据库。不可用时返回 HTTP 503，正常时返回以下内容。

```json
{"code":0,"message":"success","data":{"status":"ready"}}
```

### Android 版本检查

`GET /api/v1/app/version/check?platform=android&version=1.0.0` 在默认策略下返回以下内容。

```json
{"code":0,"message":"success","data":{"platform":"android","current_version":"1.0.0","configured":true,"enabled":false,"force_update":false,"has_update":false,"min_version":"1.0.0","latest_version":"1.0.0","download_url":"","release_note":""}}
```

### 消息中心

登录后请求 `GET /api/v1/messages?summary=true&page=1&page_size=20`。以下为空收件箱示例。

```json
{"code":0,"message":"success","data":{"items":[],"total":0,"unread":0}}
```

摘要仅填充 ID、标题、创建和已读时间。详情用 `GET /api/v1/messages/{id}` 单独读取，已读操作用 `PATCH /api/v1/messages/{id}/read`。读取详情本身不会修改已读状态。

### 会员与对账

管理端 `GET /api/v1/system/refunds` 和 `GET /api/v1/system/refunds/{refund_no}` 返回原订单的 `currency`。找不到原订单时该值为空，需人工核对。`GET /api/v1/system/refunds/summary` 的 `refunded_by_currency` 按币种汇总成功的现金退款，以百分之一货币单位计，空键表示币种未知。`refunded_amount` 只计人民币。积分退款只计入 `refunded_count`，不计入现金金额。

`GET /api/v1/membership/plans?channel=apple` 仅列出当前渠道在售套餐。尚未配置时返回以下内容。

```json
{"code":0,"message":"success","data":{"list":[]}}
```

登录后用 `POST /api/v1/membership/orders` 传入 `{"plan_key":"monthly","channel":"points"}`。下面是固定积分价 20 的订单示例。价格由服务端读取。

```json
{"code":0,"message":"success","data":{"order_no":"M20261213010000123456","plan_key":"monthly","title":"月卡","channel":"points","amount":0,"points":20,"currency":"CNY","status":"paid","expire_at":"2026-12-13T01:15:00+08:00","created_at":"2026-12-13T01:00:00+08:00"}}
```

管理端通过 `POST /api/v1/system/reconcile/batches` 提交 multipart 表单，字段为 `channel`、`bill_date`、`file`。仅接收微信或支付宝账单，日期按北京时间填写。原始金额 `total_amount` 汇总所有有效源行，`matched_amount` 仅汇总对平行，均以分为单位。两者均不代表净收入。历史批次缺少对平金额时返回 null。差异数还包含本地已付但账单缺失的订单。重复行、坏行、汇总不符和超过 8 MiB 的文件会被拒绝，原有批次继续生效。

### 生成接口说明

在 `services/gin-template` 下执行以下命令。CI 会检查生成结果是否与仓库一致。

```sh
go install github.com/swaggo/swag/cmd/swag@v1.16.3
make swagger
git diff --exit-code -- openapi
```
