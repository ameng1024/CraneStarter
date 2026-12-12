# CraneStarter

原生多端 App 工程模板。iOS、Android、HarmonyOS 三端共用一套目录约定、设计语言和接口契约，后端附带 Go + Gin 服务模板。

新应用从这份仓库克隆后，只需跑一次改名脚本，就能得到一个三端可编译、带基础能力的空壳，直接从业务功能开始写。

## 已内置

| 能力 | iOS | Android | HarmonyOS |
| --- | --- | --- | --- |
| 分层与依赖注入 | `AppContainer` | `AppContainer` | `AppContainer` + `GlobalContext` |
| 环境配置（Debug/Release） | `AppConfig` | `AppConfig` + BuildConfig | `AppConfig` |
| 网络层（统一 `code/message/data` 契约） | `APIClient` actor | `ApiClient` + OkHttp | `HttpClient` |
| Token 存储 | Keychain + `SessionStore` | DataStore + `SessionStore` | Preferences + `SessionStore` |
| 账号体系 | `Core/Auth` + `Features/Profile/LoginView`（仅登录） | `feature/auth`（登录 / 注册 / 重置密码 / 账号安全） | `core/AuthRepository` + `pages/LoginPage`（仅登录） |
| 401 统一处理 | `APIClient` 回调 → 清 Token + 顶部提示 | `ApiClient` 回调 → 清 DataStore + Snackbar | `HttpClient` 回调 → 清 Preferences + 我的页提示条 |
| 偏好设置 | `SettingsStore` | `SettingsStore` | `SettingsStore` |
| 外观（跟随系统/浅色/深色） | ✅ | ✅ | ✅ |
| 中英文资源 | String Catalog | `values` / `values-en` | `base` / `en_US` |
| 设计令牌与通用组件 | `DesignSystem/` | `core/design/` | `entry/components/` + 资源色板 |
| 导航骨架 | `TabView` + `NavigationStack`（能力/组件/业务/我的）+ 值类型路由 | 底部四个 Tab（能力/组件/业务/我的）+ 类型安全路由 | 底部四个 Tab（能力/组件/业务/我的）+ `NavPathStack` 路由 |
| 日志 | OSLog | `AppLog` | hilog |
| 单元测试 | Swift Testing | JUnit | 手动验收（测试框架待接） |

后台已接入[单机定时任务、异常告警、消息模板和反馈工单](docs/single-host-operations.md)。三端登录后可从「意见反馈 → 我的工单」查看客服回复并追问。

## Android 导航与页面

底部四个 Tab，前三个各管一段：能力、组件是示例区，业务、我的是能直接上线的业务区。

- 能力 `feature/playground`：对齐 Compose / Flutter / 鸿蒙三个参考项目后收下来的三章（核心、导航、拓展），每条都能点进一个可运行示例。
- 组件 `feature/components`：通用组件陈列位，暂时留空，接入组件库后按分类铺开。
- 业务 `feature/business`：产品主流程的落点，暂时留空，业务页面定下来直接接进这条导航。
- 我的 `feature/profile`：可直接上线的个人信息页。未登录点卡片去登录、下方还有注册入口（App 内注册页）；登录后展示服务端返回的昵称、邮箱和角色胶囊（普通用户 / 管理员），退出登录走 `/auth/logout` 后再清本机 Token；下面是设置、帮助中心、意见反馈、关于我们。
- 账号 `feature/auth`：登录相关的页面照 [CoolMallKotlin](https://github.com/Joker-x-dev/CoolMallKotlin) 的登录模块移植（MIT，许可文本在 `apps/CraneAndroid/licenses/`）。`LoginScreen` 是入口页，下面六页：`AccountLoginScreen` 账号密码登录走 `/auth/login`（用户名、邮箱、手机号都能登，手机号要放 `phone` 字段）；`SmsLoginScreen` 走 `/auth/phone/code` + `/auth/phone/login`；`RegisterScreen` 走 `/auth/phone/register`（注册即登录，不设密码）；`ResetPasswordScreen` 手机号走 `/auth/phone/password/reset`、邮箱走 `/auth/password/reset`；`AccountSecurityScreen` 走 `/account/overview`、改密码、绑定手机（改密后服务端会让所有登录态失效，页面直接清本机登录态）；`OAuthBindPhoneScreen` 是微信 / QQ 第一次登录时的绑定手机号页，走 `/auth/oauth/phone/code` + `/auth/oauth/bind`。注册和重置密码从 2026-12-12 起是 App 内页面，不再跳官网；iOS、鸿蒙仍然只做登录。协议是文字链接（「登录即代表您已阅读并同意」），没有勾选框。微信 / QQ 登录是真的：SDK 授权后把凭据交给后端核实（`POST /auth/oauth/login`），这个身份第一次使用时要先绑定手机号；密钥只在后端。AppID 用 Gradle 属性 `craneWeChatAppId` / `craneQqAppId` 配，没配的渠道点了提示暂未开放。微信 SDK 在 Maven Central 上；QQ 互联 SDK 不在，要把官网下载的 `open_sdk_lite.jar` 放进 `apps/CraneAndroid/app/libs/` 才会启用 QQ 登录代码（见同目录 README）。支付宝不做。iOS、鸿蒙的第三方登录还没接。校验口径与后端 binding 对齐，放在 `AuthValidation`，单测在 `AuthValidationTest` / `LoginPayloadTest`；Token 与账号摘要一起落 DataStore。
- 设置 `feature/settings`：账号与安全、外观与语言（夜间模式 / 主题颜色 / 语言，都从底部单选弹层里选）、通用三组卡片，协议文件统一放在「关于我们」。主题颜色是 Ant Design 的九个预设主色，取值在 `core/design/BrandPalettes.kt`。能力页拓展章用的 `SettingsCards` 是另一套把开关直接摆在卡片上的实现；调试包额外显示环境、API、Bundle ID。
- 引导页 `feature/guide`：首次启动先看四页引导（多端一致、常用页面、真实接口、外观），看完或跳过后记进 DataStore（`guide_completed`），以后不再出现；设置 → 通用 → 「应用引导」可以重看，重看时盖在当前页面上，看完回到原处。插图用 Compose 画，没有位图。
- 我的 → 帮助中心 `feature/help`：就地展开的常见问题 + 邮件联系（邮箱取 `AppConfig.supportEmail`）。
- 我的 → 意见反馈 `feature/feedback`：描述 + 联系方式，提交走 `POST /api/v1/feedback`，失败保留已填内容。输入区用 `core/design` 的 `CraneTextField`（填充式、不描边、12 圆角，标签在上方，与 iOS、鸿蒙同款）；键盘弹出时页面让位，提交按钮能滚到键盘上方。
- 我的 → 关于我们 `feature/about`：顶部是缓慢流动的极光动画，往上滚时淡出缩小、顶栏标题浮现（照青商城的关于页移植）；下面是支持入口和全部协议文件。极光由主界面画在最底层，所以能一直铺到状态栏底下；应用名称 / 版本号 / 版本代码那一块不在页面上重复展示，版本只在 Logo 下面写一行。
- 示例页 `feature/demo`：网络四态、分页、Room、本地存储、带参跳转、结果回传、登录拦截各一页。
- 能力：`core/state`（四态）、`core/paging`（分页器）、`core/database`（Room）、`core/storage`（DataStore + 文件缓存）、`core/navigation`（`@Serializable` 路由）。
- 底部导航只在四个一级页面出现，其余页面隐藏，返回手势与返回键仍走同一条返回栈。
- 中英文切换只替换组合里的 `Context`，不重建 Activity。

上线前要改的配置只有三处：`app/build.gradle.kts` 的 `applicationId` 与 `API_BASE_URL`、`core/AppConfig.kt` 里的 `supportEmail`，加上各端 `app_name` 与品牌图。

## iOS 导航与页面

与安卓端同一套四段式：能力、组件是示例区，业务、我的是能直接上线的业务区。

- 能力 `Features/Capabilities/CapabilitiesView`：核心（工程信息 + 网络四态、分页、本地存储、文件缓存）、导航（带参跳转、结果回传、登录）、拓展（`SettingsCards` 三张卡）。
- 组件 `Features/Components`：通用组件陈列位，暂时留空。
- 业务 `Features/Business`：产品主流程落点，暂时留空。
- 我的 `Features/Profile`：未登录卡片直接进登录页，登录后展示昵称、已登录状态与退出登录；下面是设置、帮助中心、意见反馈、关于我们。
- 账号 `Features/Profile/LoginView`：**原生端只做登录**，一页两段式（密码 / 验证码），底部「忘记密码」「注册新账号」直接用 `Link` 打开官网 `/forgot-password`、`/register`，App 内没有对应的原生页面。登录前必须勾选协议（未勾会弹窗确认，确认后自动勾选并继续）。校验规则在 `Core/Auth/AuthValidation`，表单组件（验证码冷却、错误条、提示条）在 `AuthFields`。
- 设置 `Features/Settings`：主题、语言、清缓存由 `SettingsCards` 提供，能力页拓展章节复用同一份实现；DEBUG 额外显示环境、API、Bundle ID。
- 帮助中心 `Features/Help`：就地展开的常见问题 + 邮件联系（邮箱取 `AppConfig.supportEmail`）。
- 意见反馈 `Features/Feedback`：描述 + 联系方式，提交走 `POST /api/v1/feedback`，失败保留已填内容。
- 示例页 `Features/Demo`：网络四态、分页、本地存储（Keychain + 偏好）、文件缓存、带参跳转、结果回传各一页。
- 路由用 `enum CapabilityRoute: Hashable` 走 `navigationDestination`，参数直接挂在枚举上。
- 底部导航只在四个一级页面出现，二级页 `.toolbar(.hidden, for: .tabBar)` 隐藏。

上线前要改的配置：`Config/Info.plist` 的 `SupportEmail`、构建配置里的 `API_BASE_URL` 与 `APP_ENVIRONMENT`，以及 `CFBundleDisplayName` 和品牌图。

## 鸿蒙导航与页面

三端同一套四段式，鸿蒙用 ArkUI V2 + `Navigation` + `NavPathStack` 落地：

- 能力 `pages/CapabilitiesPage`：核心（工程信息 + 网络四态、分页、本地存储）、导航（带参跳转、结果回传、登录）、拓展（`SettingsCards` 三张卡）。
- 组件 / 业务 `pages/ComponentsPage`、`pages/BusinessPage`：陈列位，暂时留空。
- 我的 `pages/ProfilePage`：未登录点卡片进登录页，登录后展示昵称、已登录状态与退出登录；下面是设置、帮助中心、意见反馈、关于我们。
- 账号 `pages/LoginPage`：**原生端只做登录**，密码 / 验证码两种方式；底部「忘记密码」「注册」通过 `WebLinks` 拉起浏览器打开官网，App 内没有注册页与找回页（路由表里也不再有 `register` / `resetPassword`）。登录前必须勾选协议（未勾会弹窗确认，确认后自动勾选并继续），接口与校验都在 `core/AuthRepository`；Token 落 Preferences，昵称单独存一份只用于展示。
- 设置 `pages/SettingsPage`：主题、语言、清缓存与能力页拓展章节共用 `components/SettingsCards`；调试包额外显示环境、API、Bundle ID。
- 帮助 `pages/HelpPage`：就地展开的常见问题 + 邮件联系（`mailto:` 拉起系统邮件，邮箱取 `AppConfig.supportEmail`）。
- 意见反馈 `pages/FeedbackPage`：描述 + 联系方式，提交走 `POST /api/v1/feedback`，失败保留已填内容。
- 示例页 `pages/demo/`：网络四态（含模拟空数据开关）、分页（滚到底自动续页）、本地存储（Preferences 计数 + FileCache 读写）、带参跳转、结果回传。
- 路由名与参数包集中在 `pages/Index.ets`：二级页用 `pushPathByName` 压栈，`NavDestination` 自带返回；结果回传走 `pushPathByName` 的 `onPop` 回调 + `pop(result)`。
- 登录态 `SessionStore` 改成 `@ObservedV2` + `@Trace`，登录/退出后能力页与我的页自动刷新；401 清完 Token 会在我的页顶部留一条「登录已失效」提示，点「知道了」收起。
- 底部 Tab 只在四个一级页面出现，二级页由 `NavDestination` 整页覆盖。

上线前要改的配置：`commons/common/src/main/ets/core/AppConfig.ets` 的 `bundleName`、`apiBaseUrl`、`supportEmail`，以及 `AppScope` 与 `entry` 里的应用名、图标。

## 目录

```
apps/CraneIOS          iOS（SwiftUI，iOS 27+）
apps/CraneAndroid      Android（Jetpack Compose + Material 3，minSdk 31）
apps/CraneHarmonyOS    HarmonyOS（ArkTS + ArkUI V2）
apps/crane-web         官网（Next.js 16 + Tailwind CSS）
apps/crane-admin       运营后台（Umi Max + Ant Design Pro）
services/gin-template  Go + Gin 后端模板（独立演进，按需接入）
assets/logo            品牌图标源文件
docs/                  架构、设计系统、新增功能说明
scripts/bootstrap.sh   克隆后一键改名
```

## 从模板创建新应用

```bash
# 1. 复制仓库（不要保留原仓库的 .git）
cp -R CraneStarter MyApp && cd MyApp && rm -rf .git

# 2. 先看改名计划，不改任何文件
./scripts/bootstrap.sh MyApp com.example.myapp --domain example.com --dry-run

# 3. 确认后执行；不给 --icon 会生成首字母占位图
./scripts/bootstrap.sh MyApp com.example.myapp --domain example.com --icon ~/app-icon.png --yes

# 4. 三端分别打开构建
```

应用名使用大驼峰（生成 `MyAppIOS`、`MyAppAndroid`、`MyAppHarmonyOS`），包名同时用作 iOS Bundle ID、Android `applicationId` 和鸿蒙 `bundleName`。

一次改名覆盖的范围：

- **目录**：三端 App、官网 `apps/myapp-web`、后台 `apps/myapp-admin`（含 `src/services/crane` → `src/services/myapp`）、Android 源码包目录。
- **文本**：Bundle ID、Xcode target/scheme、Gradle namespace、鸿蒙模块引用与 `vendor`、Go module 路径（`aurvis.cn/crane-starter` → 你的域名倒序）、线上域名、仓库地址、深链 scheme、本地存储键与库表前缀、类名前缀（`CraneCard` → `MyAppCard`，文件一起改名）。
- **图标**：iOS 1024、Android 五档 mipmap 与自适应图标、鸿蒙 `app_icon` / `brand_mark`、`assets/logo`；传 `--icon` 用品牌图，不传按首字母生成占位图。
- **文档**：移除原项目业务文档，生成 `docs/after-bootstrap.md` 列出剩余人工项。
- **不碰**：`deploy/`（本地生产配置，不随仓库分发）、`.git`、各端构建产物。

| 选项 | 说明 |
| --- | --- |
| `--slug` | 前端与资源前缀，默认应用名小写 |
| `--module` | Go module 根路径，默认 Bundle ID 倒序 + slug |
| `--domain` | 线上域名，默认 `example.com` |
| `--repo` | 代码托管地址，默认 `github.com/your-org/<slug>` |
| `--company` | 法务文本里的运营主体，默认「你的公司主体」 |
| `--icon` | 1024×1024 PNG |
| `--keep-docs` | 保留 `docs/` 下原项目文档 |
| `--no-icons` | 跳过图标生成 |
| `--dry-run` | 只打印计划与替换量 |

执行结束会扫一遍残留的 `aurvis` / `Crane*` 并逐条列出，改完再提交。

## 构建

iOS：

```bash
xcodebuild -project apps/CraneIOS/CraneIOS.xcodeproj \
  -scheme CraneIOS \
  -destination 'platform=iOS Simulator,name=iPhone 17,OS=27.0' build
```

Android：

```bash
cd apps/CraneAndroid
./gradlew :app:assembleDebug
```

官网 / Admin：

```bash
cd apps/crane-web && npm install && npm run dev   # http://localhost:3000

cd apps/crane-admin && npm install && npm run dev # http://localhost:8000/admin/
```

官网账号体系（注册 / 登录 / 找回密码）：**注册与找回密码只在这里提供，原生 App 不再实现这两类页面，登录页只放外链跳过来。**

| 页面 | 说明 |
|---|---|
| `/login` | 用户名或邮箱 + 密码登录，登录态写 httpOnly Cookie（`crane_session`，24h） |
| `/register` | 用户名（6–20 位、不含空格）、邮箱 + 邮箱验证码（60s 冷却）、密码（≥8 位含字母数字）、协议勾选，注册即登录 |
| `/forgot-password` | 邮箱验证码找回：6 位码 10 分钟有效，单邮箱 60s 冷却、每小时 5 次、最多试 5 次 |
| `/account` | 账号资料、角色、注册时间，退出登录 |

对应接口：`POST /api/v1/auth/register`（必须带 `code`）、`POST /api/v1/auth/login`（`audience=web` 允许普通用户）、`POST /api/v1/auth/password/code`（`scene=register|reset`）、`POST /api/v1/auth/password/reset`。同一 IP + 账号 10 分钟内密码错 5 次会封 10 分钟，发码/注册按 IP 每小时 20 次。生产注册与找回密码需要配置 `MAIL_*`（SMTP），未配置时接口返回“邮件服务未配置”。

登录态可吊销：JWT 里带 `ver`，每次请求与 `users.token_version` 比对。改密、重置密码、注销、禁用、强制下线都会让旧 token 立即失效（401「登录已失效，请重新登录」），禁用账号的请求直接 403。

后台用户管理（`/admin/system/users`）支持关键词搜索、角色筛选、按注册时间/最近登录/用户名排序、导出 CSV（最多 2000 条），行内「更多」可重置密码、禁用/启用、强制下线、删除；列表展示最近登录时间与 IP。对应接口：`POST /api/v1/users/:id/password`、`PATCH /api/v1/users/:id/status`、`POST /api/v1/users/:id/logout-all`。

HarmonyOS：用 DevEco Studio 打开 `apps/CraneHarmonyOS` 运行；命令行构建需要本机 DevEco SDK：

```bash
cd apps/CraneHarmonyOS
ohpm install --all
export DEVECO_SDK_HOME=/Applications/DevEco-Studio.app/Contents/sdk
export NODE_HOME=/Applications/DevEco-Studio.app/Contents/tools/node
export PATH="$NODE_HOME/bin:$PATH"
/Applications/DevEco-Studio.app/Contents/tools/hvigor/bin/hvigorw assembleHap \
  --mode module -p product=default -p buildMode=debug --no-daemon
```

鸿蒙真机安装需要签名，模板默认不携带任何个人证书。首次在 DevEco 打开项目后：

1. `File → Project Structure → Signing Configs`
2. 勾选「自动生成签名文件」，选择自己的华为开发者团队
3. `Apply → OK`，DevEco 会生成本机调试证书并写回 `build-profile.json5`
4. 重新构建，产物为 `entry/build/default/outputs/default/entry-default-signed.hap`
5. `hdc install -r entry-default-signed.hap`

自动生成的签名配置含本机绝对路径，提交前不要把 `build-profile.json5` 里的 `signingConfigs` 一起提交。

## 线上地址

- 官网：<https://crane.aurvis.com.cn>
- Admin：<https://crane.aurvis.com.cn/admin/>
- GitHub：<https://github.com/ameng1024/CraneStarter>

生产部署配置只保留在本地，不随仓库分发。

## 接口契约

三端网络层都按 `services/gin-template` 的响应格式实现：

```json
{ "code": 0, "message": "success", "data": {} }
```

`code == 0` 为成功，其余按业务错误处理。换后端时只改各端 `AppConfig` 里的 base URL 和 `APIError` 映射，不动 UI。

## 下一步

- 新增业务功能的三端对照步骤见 [docs/new-feature.md](docs/new-feature.md)
- 分层、配置、错误处理约定见 [docs/architecture.md](docs/architecture.md)
- 颜色、字体、间距、组件用法见 [docs/design-system.md](docs/design-system.md)

## 已知约束

- Android 使用 AGP 9.4.1，Kotlin 支持已内置，不要再 apply `org.jetbrains.kotlin.android`，否则会报 `extension 'kotlin' already registered`。
- iOS 的自定义 Info.plist 键必须走显式 `INFOPLIST_FILE`；`INFOPLIST_KEY_*` 只对系统已知键生效。
- 鸿蒙命令行构建依赖 DevEco 内置 SDK 与 Node，并先执行 `ohpm install --all`；系统 `~/Library/Huawei/Sdk` 缺 API 包时会报 `00303312`。
- 鸿蒙模板默认不写 `signingConfigs`，CLI 直接构建只会得到 `entry-default-unsigned.hap`；真机安装前先在 DevEco 里自动生成签名。
- iOS 27 的 deployment target 只能跑 iOS 27 模拟器；`iPhone 17 Pro` 若还是 iOS 26.5，请改用 `iPhone 17` 或 `iPhone 18 Pro Max`。
