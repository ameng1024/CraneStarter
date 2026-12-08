# 架构约定

三端不是共享代码，而是共享同一套**分层、命名和契约**。每一端都用原生技术栈实现相同职责，克隆模板后按端替换业务层即可。

## 分层

```
App / 入口
├── AppContainer        依赖容器：Config、Settings、Session、API、Cache
├── Features            业务页面（三端一致：能力、组件、业务、我的 + 设置/帮助/反馈/关于/示例页）
├── DesignSystem        设计令牌与通用组件
└── Core
    ├── Config          环境、版本、Bundle ID、API 地址
    ├── Networking      HTTP 客户端、统一响应、错误模型
    ├── Storage         Keychain / DataStore / Preferences、文件缓存
    ├── Session         登录态与 Token
    ├── Settings        外观、语言
    └── Log             统一日志出口
```

| 职责 | iOS | Android | HarmonyOS |
| --- | --- | --- | --- |
| 入口 | `CraneIOSApp.swift` | `CraneApplication.kt` / `MainActivity.kt` | `EntryAbility.ets` |
| 容器 | `App/AppContainer.swift` | `app/AppContainer.kt` | `commons/common/.../AppContainer.ets` |
| 配置 | `Core/AppConfig.swift` | `core/AppConfig.kt` + `BuildConfig` | `core/AppConfig.ets` |
| 网络 | `Core/Networking/APIClient.swift` | `core/network/ApiClient.kt` | `core/HttpClient.ets` |
| Token | `Core/Session/SessionStore.swift` | `core/storage/SessionStore.kt` | `core/SessionStore.ets` |
| 设置 | `Core/Settings/AppSettings.swift` | `core/settings/SettingsStore.kt` | `core/SettingsStore.ets` |
| 缓存 | `Core/Storage/FileCache.swift` | `core/storage/FileCache.kt` | `core/FileCache.ets` |
| 日志 | `Core/AppLog.swift`（OSLog） | `core/AppLog.kt`（Logcat） | `core/AppLog.ets`（hilog） |

## 启动顺序

1. 创建平台上下文（`UIApplication` / `Application` / `UIAbility`）。
2. 初始化配置与持久化。
3. 读取 Token、外观、语言。
4. 构造 `AppContainer`，注入网络层的 Token provider。
5. 渲染根视图（三端一致：能力 / 组件 / 业务 / 我的四个 Tab）。

Token 只由 `SessionStore` 读写，网络层通过闭包取当前 Token，不直接接触存储。

## 配置

- iOS：`Config/Info.plist` 使用 `APIBaseURL=$(API_BASE_URL)`、`AppEnvironment=$(APP_ENVIRONMENT)`，Debug/Release 在 `project.pbxproj` 中赋值。新增环境变量时同时改这两处。
- Android：`app/build.gradle.kts` 的 `buildConfigField` 写入 `API_BASE_URL` 与 `APP_ENVIRONMENT`，运行时代码读 `BuildConfig`。
- HarmonyOS：`AppConfig.ets` 中的静态常量；需要多环境时在 `build-profile.json5` 增加 product 并配合 `BuildProfile` 注入。

改后端地址时，三端各改一处，不要把 URL 散落到页面。

## 网络契约

后端统一返回：

```json
{ "code": 0, "message": "success", "data": {} }
```

- HTTP 非 2xx：映射为传输错误，5xx 标记可重试。
- `code != 0`：业务错误，`message` 直接用于提示。
- `data` 缺失：视为协议错误。
- 401：清空登录态并回到登录流程（模板暂未接入登录页）。

三端客户端都提供 `get/post/put/delete`，泛型只约束 `data` 的类型。

## 状态与并发

- iOS `APIClient`、`FileCache` 是 `actor`；UI 状态用 `@Observable` + `@MainActor`。
- Android ViewModel 持有 `viewModelScope`；IO 走 `Dispatchers.IO`；UI 只收集 `StateFlow`。
- HarmonyOS 页面用 ArkUI V2 的 `@Local/@Param/@Event`；跨页共享的设置在 `@ObservedV2` 类中用 `@Trace` 标记。

## 约定

- 新页面放 `Features/<Feature>`（iOS）、`feature/<feature>`（Android）、`pages/`（鸿蒙）。
- 不让页面直接 new 网络客户端，统一从容器取。
- 错误在客户端收敛成 `APIError` / `ApiError`，页面只负责展示和重试。
- 所有用户可见文案进资源文件，不写死在布局里。
