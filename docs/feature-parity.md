# 三端功能盘点（Android / iOS / HarmonyOS）

> 依据：三端代码（提交 `7d3f0ce`，分支 `0.0.1`），逐文件核对，不是按文档推测。
> 图例：✅ 三端一致 · ⚠️ 有实现但形态/口径不同 · ❌ 某端缺失 · — 不适用

## 0. 页面总表

| 页面 | Android | iOS | HarmonyOS | 说明 |
| --- | --- | --- | --- | --- |
| 能力（一级） | ✅ `PlaygroundScreen` | ✅ `CapabilitiesView` | ✅ `CapabilitiesPage` | 三端都是四 Tab 第一页 |
| 组件（一级） | ✅ `ComponentsScreen` | ✅ `ComponentsView` | ✅ `ComponentsPage` | 都是空态占位 |
| 业务（一级） | ✅ `BusinessScreen` | ✅ `BusinessView` | ✅ `BusinessPage` | 都是空态占位 |
| 我的（一级） | ✅ `ProfileScreen` | ✅ `ProfileView` | ✅ `ProfilePage` | 三端结构基本对齐 |
| 设置 | ✅ | ✅ | ✅ | 控件形态不同 |
| 帮助 | ✅ | ✅ | ✅ | FAQ 各 3 条 |
| 反馈 | ✅ | ✅ | ✅ | 同一接口 |
| 关于 | ✅ | ✅ | ✅ | 三端都是 4 行信息 |
| 网络示例 | ✅ | ✅ | ✅ | 状态机粒度不同 |
| 分页示例 | ✅ | ✅ | ✅ | 失败注入不同 |
| 本地存储示例 | ✅ | ✅ | ✅ | 内容项不同 |
| 数据库示例 | ✅ Room | ✅ SwiftData | ✅ RDB（relationalStore） | 三端都有，实现各随平台 |
| 文件缓存示例 | ⚠️ 并入存储 | ⚠️ 单独一行 | ⚠️ 并入存储 | 入口层级不同 |
| 带参跳转 | ✅ | ✅ | ✅ | 参数模型不同 |
| 结果回传 | ✅ | ✅ | ✅ | 回传机制不同 |
| 登录 | ✅ | ✅ | ✅ | 校验规则不同 |
| 会员页（登录后） | ✅ `MemberDemoScreen` | ✅ `MemberView` | ✅ `MemberPage` | 三端都有 |

## 1. 导航与骨架

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 1.1 | 一级导航形态 | ✅ 底部 `NavigationBar` 4 项 | ✅ `TabView` 4 个 Tab | ✅ `Tabs` barPosition End |
| 1.2 | 二级页面承载 | ✅ 单 `NavHost` 共享返回栈 | ⚠️ 每个 Tab 各自 `NavigationStack` | ✅ 单 `NavPathStack` |
| 1.3 | 二级页是否隐藏 Tab 栏 | ✅ `showBottomBar` 控制 | ✅ `.toolbar(.hidden, for: .tabBar)` | ✅ `NavDestination` 整页覆盖 |
| 1.4 | 返回方式 | ✅ 系统返回键/手势 | ✅ 系统侧滑 + 返回箭头 | ✅ NavDestination 返回箭头 + 系统返回 |
| 1.5 | Tab 切换保状态 | ✅ `saveState/restoreState` | ⚠️ TabView 默认，未显式处理 | ⚠️ 未显式处理 |
| 1.6 | Tab 图标 | ✅ Material：List / Build / ShoppingCart / Person（业务图标已从 Home 改掉） | ✅ SF 四件套 | ✅ 符号四件套 |
| 1.7 | 业务 Tab 语义 | ✅ `ShoppingCart`（已从 Home 改掉） | ✅ `shippingbox` | ✅ `briefcase` |
| 1.8 | Tab 栏分隔线 | ✅ 已加发丝线 | ✅ 系统自带 | ✅ 已加 |
| 1.9 | Tab 选中态 | ✅ indicator 胶囊 + 主色文字 | ✅ tint 主色 | ⚠️ 仅颜色 + Medium（无胶囊） |
| 1.10 | Tab 标签本地化 | ✅ 资源 | ⚠️ 源码字面量（跟随系统语言，不跟 App 语言） | ✅ 资源 |
| 1.11 | 大标题 | ⚠️ 32sp 静态 | ⚠️ 34pt 系统大标题（可收起） | ✅ 已改 32 粗体 |
| 1.12 | 页面横向内边距 | 20 | 20 | 20 |
| 1.13 | 页面纵向内边距 | ⚠️ top 16 / bottom 28 | ⚠️ 依赖 NavigationStack 安全区 | ✅ top 8 / bottom 24 |
| 1.14 | 深链 / Universal Link | ❌ 未配置 | ❌ 未配置 | ❌ 未配置 |

## 2. 能力页

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 2.1 | 品牌头（logo+标题+副标题） | ✅ logo 52 / 圆角 15 | ✅ `BrandMarkAvatar` 带阴影 | ⚠️ logo 48 / 圆角 14 |
| 2.2 | 环境胶囊 | ✅ debug/release | ✅ | ✅ |
| 2.3 | 核心信息行 | ✅ 版本 / Bundle ID / API 地址 / 缓存 | ✅ 版本 / Bundle ID / API 地址 / 缓存 | ✅ 版本 / Bundle ID / API 地址 / 占用大小 |
| 2.4 | 核心示例条目数 | 4（网络 / 分页 / 数据库 / 存储） | 5（网络 / 分页 / 数据库 / 存储 / 文件缓存） | 4（网络 / 分页 / 数据库 / 存储） |
| 2.5 | 导航示例条目 | ✅ 带参 / 回传 / 登录 | ✅ 带参 / 回传 / 登录 | ✅ 带参 / 回传 / 登录 |
| 2.6 | 回传结果展示 | ✅ 有结果显示「最近结果：X」 | ✅ 同 | ✅ 同 |
| 2.7 | 登录条目副标题 | ✅ 已登录/未登录 | ✅ | ✅ |
| 2.8 | 拓展章（主题/语言/清缓存） | ✅ 与设置页共用 | ✅ 与设置页共用 | ✅ 与设置页共用 |
| 2.9 | 分区标题样式 | ⚠️ 13sp，无字距 | ⚠️ caption medium | ⚠️ 12 + 字距 0.4 |
| 2.10 | 拓展章「屏幕适配」示例入口 | ✅ 拓展章首行，四档断点 | ✅ 同 | ✅ 同 |

## 3. 示例页

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 3.1 | 网络状态覆盖 | ✅ 四态（Loading / Success / Empty / Error，进页即转圈） | ✅ 五态（多一个 idle 初始态） | ✅ 四态（同 Android） |
| 3.2 | 演示控件形态 | ⚠️ 成功/失败两个按钮 | ⚠️ 失败/空数据两个开关 + 主按钮 | ⚠️ 成功/失败按钮 + 空数据开关 |
| 3.3 | 模拟空数据 | ✅ 开关「模拟空数据」 | ✅ 开关「模拟空数据」 | ✅ 开关「模拟空数据」 |
| 3.4 | 分页页大小 | 20 | 20 | 20 |
| 3.5 | 分页失败注入 | ✅ 开关「模拟加载失败」，滚到底触发 | ✅ 开关，滚动即失败 | ✅ 开关「模拟加载失败」，滚到底触发 |
| 3.6 | 分页到底提示 | ✅ | ✅ | ✅ |
| 3.7 | 存储：计数器 | ✅ DataStore | ✅ `@AppStorage` | ✅ Preferences |
| 3.8 | 存储：登录态展示 | ✅（含去登录/退出） | ✅ | ✅ |
| 3.9 | 存储：文件缓存读写 | ✅ 写/读/清 + 体积 | ✅ 写/读/清 + 体积 | ✅ 写/读/清 + 体积 |
| 3.10 | 数据库示例 | ✅ Room：列表/新增/删除 | ✅ SwiftData：同 | ✅ RDB：同 + 清空 |
| 3.11 | 带参跳转 | ✅ 类型安全 route（source+step） | ✅ 枚举 + 值 | ✅ `NavArgsParam`（step） |
| 3.12 | 带参页「再加一层」 | ✅ 可继续 push | ✅ 可继续 push | ✅ 可继续 push |
| 3.13 | 结果回传机制 | ⚠️ 存到上层 state + pop | ⚠️ Binding/callback | ⚠️ `pushPathByName` + PopInfo |
| 3.14 | 登录拦截 | ✅ 路由级拦截（未登录改道） | ✅ 登录行按状态进 login/member | ✅ 按登录态进 login/member |
| 3.15 | 会员页 | ✅ | ✅ `MemberView` | ✅ |

## 4. 设置

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 4.1 | 主题三选 | ✅ SegmentedButton 三段 | ✅ Segmented Picker | ⚠️ 自绘 chips 三段 |
| 4.2 | 主题即时生效 | ✅ | ✅ `preferredColorScheme` | ✅ `setColorMode` |
| 4.3 | 语言三选 | ✅ 下拉菜单 | ✅ Picker 菜单 | ⚠️ Select |
| 4.4 | 语言生效方式 | ✅ 即时（切 Context，不重建） | ✅ 即时（改用 `L()` 从对应 lproj 取词 + 各 Tab 重建） | ⚠️ 需重启（系统 API 限制，Toast 有提示） |
| 4.5 | 清缓存 | ✅ + Toast | ✅ + 体积 | ✅ + Toast |
| 4.6 | 关于入口 | ✅ | ✅ | ✅ |
| 4.7 | 开发者信息卡 | ✅ debug 才显示 | ✅ 同 | ✅ 同 |
| 4.8 | 分区标题重复 | ✅ 已改「其他」 | ✅ 已改「其他」 | ✅ 已改「其他」 |
| 4.9 | 主题卡标题层级 | ⚠️ 仅 14 标签 | ⚠️ 仅「主题」标签 | ✅ 16 标题 + 12 提示 |

## 5. 我的 / 登录

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 5.1 | 账号卡头像 | ✅ 品牌图 64 | ✅ 品牌图 64 | ✅ 品牌图 56 |
| 5.2 | 未登录文案 | 登录 / 注册 + 提示 | 同 | 同 |
| 5.3 | 已登录展示 | 用户名 + 已登录胶囊 | 同 | 同 |
| 5.4 | 页面副标题 | ❌ 无 | ❌ 无 | ⚠️ 新增「账号、服务与版本」 |
| 5.5 | 服务四项 | ✅ 设置/帮助/反馈/关于 | ✅ 同 | ✅ 同 |
| 5.6 | 服务图标配色 | ⚠️ 各端 tint 不同 | ⚠️ | ✅ 已跟 iOS（设置主色/帮助警示/反馈成功/关于次级） |
| 5.7 | 退出登录 | ✅ 独立卡 | ✅ 独立卡 | ✅ 独立卡 |
| 5.8 | 版本 footer | ✅ | ✅ | ✅ |
| 5.9 | 登录字段样式 | ⚠️ OutlinedTextField 浮动标签 | ⚠️ 无边框 + placeholder | ⚠️ 填充底 + label + placeholder |
| 5.10 | 登录按钮可用条件 | ✅ 账号非空 且 密码 ≥ 6 | ✅ 同 | ✅ 同 |
| 5.11 | 密码输入安全 | ✅ 掩码 + 密码键盘 + 少于 6 位报错 | ✅ SecureField 圆点，无密码规则提示 | ✅ `InputType.Password` 掩码，无可见性切换、无规则提示 |
| 5.12 | Token 形态 | `demo-token`（固定） | `demo-{UUID}` | `demo-{timestamp}` |
| 5.13 | 登录态存储 | DataStore | Keychain | Preferences |
| 5.14 | 协议文案 | ✅ | ✅ | ✅ |

## 6. 帮助 / 反馈 / 关于

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 6.1 | FAQ 条数 | 3 | 3 | 3 |
| 6.2 | FAQ 展开方式 | ✅ 就地展开 + 箭头翻转 | ✅ 同 | ✅ 同 |
| 6.3 | 邮件联系 | ✅ 拉起邮件 + 失败 Toast | ✅ | ✅ |
| 6.4 | 反馈字段 | 描述 + 联系方式 | ✅ | ✅ |
| 6.5 | 反馈接口 | `POST /api/v1/feedback` | 同 | 同 |
| 6.6 | 失败保留内容 | ✅ | ✅ | ✅ |
| 6.7 | 提交成功态 | ✅ 成功卡 + 再填一条 | ✅ | ✅ |
| 6.8 | 提交按钮禁用逻辑 | 内容非空 | 同 | 同 |
| 6.9 | 关于页信息行 | ✅ 4 行 | ✅ 4 行 | ✅ 4 行 |
| 6.10 | 关于页版权 | ✅ | ✅ | ✅ |

## 7. 组件 / 业务页

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 7.1 | 组件页 | ✅ 标题+副标题+空态卡 | ✅ | ✅ |
| 7.2 | 业务页 | ✅ | ✅ | ✅ |
| 7.3 | 空态样式 | ⚠️ 图标无底圆 | ⚠️ 样式不同 | ⚠️ 60 圆底 + 说明次级色 |
| 7.4 | 空态文案断行 | — | — | ✅ 本轮已压到一行 |

## 8. 设计系统

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 8.1 | 颜色组织 | ⚠️ 具名调色板 + Material Scheme | ✅ 15 个语义色（动态） | ✅ 16 个 color 资源 |
| 8.2 | 主色 | `#B03A2E` / 暗 `#E8836B` | 同 | 同 |
| 8.3 | 次级强调 | `#4C7A78` | 同 | 同 |
| 8.4 | 文字三级色 | ✅ 用 `#6C675D`（无独立三级色） | ✅ 已改 `#75705F` / 暗 `#8C877F` | ✅ `#75705F` |
| 8.5 | 分割线 | ✅ `#DDD2C0` / 暗 `#3A3D43` | ✅ 同 | ✅ 同 |
| 8.6 | 暗色三级字 | ✅ `#A7A29A`（次级） | ✅ `#8C877F` | ✅ `#8C877F` |
| 8.7 | 标题字族 | ✅ Serif（display/title 三级） | ✅ serif | ⚠️ 无衬线，三端里唯一不同 |
| 8.8 | 字号阶梯 | 32/24/22/17/16/14/12/11 | 34/24/17/16/14/12/13(mono) | 28/16/14/13/12/10 |
| 8.9 | 卡片圆角 | 20 | 20 | ✅ 20 |
| 8.10 | 按钮圆角 | 14 | 14 | ✅ 14 |
| 8.11 | 卡片内边距 | 18 | 18 | 18 |
| 8.12 | 分区间距 | 28 | 28 | ✅ 28 |
| 8.13 | 分割线缩进 | ⚠️ 按行类型各写 | ⚠️ 同 | ✅ 统一 40/68 |
| 8.14 | 图标体系 | Material Icons | SF Symbols | `sys.symbol` |
| 8.15 | 空态组件 | ✅ 64 圆底 | ✅ 64 圆底 | ✅ 已改 64 圆底 |
| 8.16 | 状态胶囊 | ✅ | ✅ | ✅ |
| 8.17 | 按压反馈 | ✅ Material ripple | ✅ 系统高亮 | ✅ 行/按钮按下变淡 |

## 9. 深色 / 国际化 / 无障碍

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 9.1 | 暗色支持 | ✅ 全量 | ✅ 全量 | ✅ 全量 |
| 9.2 | 跟随系统 | ✅ | ✅ | ✅ |
| 9.3 | 中/英双语 | ✅ 149 条 ×2 | ✅ 181 条（en 无缺失） | ✅ 217 条 ×2 |
| 9.4 | 英文长文案适配 | ⚠️ 未逐页核对 | ⚠️ 未逐页核对 | ✅ 已核对（副标题/示例副标题已压一行） |
| 9.5 | 动态字体/字号缩放 | ⚠️ sp 跟随系统 | ⚠️ 固定 size，未用 Dynamic Type | ⚠️ fp 跟随系统 |
| 9.6 | 无障碍标注 | ⚠️ 仅 2 处带文案，其余 16 个图标标 `null` | ⚠️ 2 处 `accessibilityLabel` | ⚠️ 0 处 `accessibilityText`，仅 2 处整组朗读 |
| 9.7 | 触感反馈 | ❌ | ❌ | ❌ |

## 10. 工程与平台

| # | 项目 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- | --- |
| 10.1 | 包名 | `com.aurvis.crane` | ⚠️ `com.aurvis.crane.CraneIOS` | `com.aurvis.crane` |
| 10.2 | 版本 | 1.0 (1) | 1.0 (1) | ✅ 1.0 (1) |
| 10.3 | 最低系统 | minSdk 31 / target 37 | iOS 27.0 | API 20（target 24） |
| 10.4 | 签名 / 真机 | ✅ 已装真机 | ✅ Team 49W9K989BJ，已装真机 | ❌ 未签名，只能装模拟器 |
| 10.5 | 应用图标 | ✅ 自适应图标 | ✅ 1024 图 | ✅ app_icon |
| 10.6 | 启动图 | ✅ 主题背景 | ⚠️ 默认 | ✅ startWindow 背景色 |
| 10.7 | 权限声明 | 仅 INTERNET | 无特殊权限 | 无特殊权限 |
| 10.8 | 单元测试 | ✅ 模板 2 个 | ✅ 单测 + UI 测试 | ❌ 无 |
| 10.9 | 日志 | ✅ `AppLog` | ✅ OSLog | ✅ `AppLog` |
| 10.10 | 网络层 | ✅ 信封 + 错误映射 | ✅ 同 + `Endpoint` | ✅ 同 |
| 10.11 | 存储层 | DataStore + FileCache + Room | Keychain + FileCache + AppStorage | Preferences + FileCache |
| 10.12 | 依赖注入 | ✅ `AppContainer` | ✅ `AppContainer`（Environment） | ✅ `AppContainer` 单例 |
| 10.13 | 本地化资源规模 | 149 键（中英各 149） | 181 键 | 217 键（中英各 217） |

## 11. 差异汇总（按优先级）

### P0 · 功能缺失，用户能直接看出

1. ~~数据库示例只有 Android 有~~ → 三端都补齐（Room / SwiftData / RDB）。
2. ~~会员页只有两端有~~ → iOS 补了 `MemberView` + 登录行按状态分流。
3. ~~关于页 iOS 只有 1 行~~ → 补成 4 行。
4. ~~演示控件与可触发状态不齐~~ → 三端都能触发空态与分页失败（Android/Harmony 用开关，iOS 用开关）。

### P1 · 同一功能三种形态，看着不像一套产品

5. **设置控件**：Android 分段按钮、iOS 分段 Picker、Harmony 自绘 chips；语言：下拉 / 菜单 / Select。
6. **语言切换生效方式**：Android / iOS 即时、Harmony 需重启（系统 API 限制）。
7. ~~登录页口径不一~~ → Android 补掩码/密码键盘/≥6 位校验；三端都有协议文案。
8. ~~账号卡头像~~ → 三端都是品牌图。
9. ~~服务图标配色~~ → Harmony 已对齐主色。
10. **大标题**：Android 32 静态 / iOS 34 系统大标题（可收起）/ Harmony 32 静态；收起行为按平台习惯保留。

### P2 · 视觉细节不齐

11. ~~圆角~~ → 三端卡片 20、按钮 14。
12. ~~分区间距~~ → 三端 28。
13. ~~三级色与分割线~~ → iOS 提对比到 `#75705F`，分割线三端 `#DDD2C0`。
14. ~~空态样式~~ → 三端统一 64 圆底。
15. ~~按压反馈~~ → Harmony 补齐按下态。
16. 无障碍标注：Android 2 处带文案（其余图标标 `null`）/ iOS 2 处 / Harmony 0 处，三端都还差逐项标注。
17. ~~版本号展示口径~~ → 统一 `1.0 (1)`。
18. ~~Tab 分隔线~~ → 三端都有。
19. ~~「关于」分区标题与行重复~~ → 统一改「其他」。

### P3 · 工程侧

20. Harmony 无任何自动化测试；iOS 有单测 + UI 测试；Android 有 14 条单元测试（信封 / 环境 / 分页器 / 示例数据源），缺 UI 测试。
21. 包名不统一（iOS 多一级 `.CraneIOS`）。
22. 三端改动已本地提交（`7d3f0ce`，未 push）；Harmony 仍是 `signingConfigs: []` 的 unsigned HAP，装不了真机。

### 本轮已一致化（功能口径）

| 项 | Android | iOS | HarmonyOS |
| --- | --- | --- | --- |
| 数据库示例 | Room | SwiftData | RDB（relationalStore） |
| 会员页 + 登录拦截 | 有 | 新增 `MemberView`，登录行按登录态分流 | 有 |
| 关于页 4 行信息 | 有 | 补齐包名 / API / 环境 | 有 |
| 网络空数据 | 新增开关 | 有 | 有 |
| 分页失败 | 新增开关（下次拉取失败） | 有 | 改成真抛错，失败分支可达 |
| 密码安全 | 掩码 + 密码键盘 + ≥6 位提示 | SecureField | 掩码 + 眼睛图标 |
| 存储登录态行 | 新增（去登录 / 退出） | 有 | 有 |
| 账号卡头像 / 服务图标 | 品牌图 / 主色 | 品牌图 / 主色 | 已对齐 |
| 版本号口径 | 1.0 (1) | 1.0 (1) | 已改 1.0 (1) |
| 设置页分区标题 | 其他 | 其他 | 其他 |

第二轮又把视觉层对齐了：卡片圆角 20、按钮 14、分区间距 28、分割线 `#DDD2C0`/`#3A3D43`、iOS 文字三级色提到 `#75705F`、空态 64 圆底、Tab 分隔线、Android 业务图标、Harmony 按压反馈与 32 号标题、iOS 语言即时生效。

保留的差异（按各端原生做法，不强行统一）：Tab 图标体系、设置控件形态（分段按钮 / Picker / chips）、主题与语言切换的生效方式、字号阶梯与大标题收起行为、存档实现（DataStore / Keychain / Preferences）、导航栈组织（单 NavHost / 每 Tab 一个 Stack / NavPathStack）。

## 12. 验收记录（本轮实跑）

| 端 | 构建 | 装机 | 验证方式与结论 |
| --- | --- | --- | --- |
| iOS | `xcodebuild build` 通过 | iPhone 17 模拟器 + XCUITest | 新增 `testDatabaseMemberAndAbout` 单条用例 **TEST SUCCEEDED**（51s）：数据库新增一条并断言出现 → 未登录进登录页 → 登录后能力页显示「已登录，可进会员页」→ 会员页「会员专区」→ 退出 → 我的→关于四行齐全。截图由 `xcresulttool export attachments` 导出核对。英文态 `defaults write ... settings.language english` 后重启，整界面即时切换，截图留证 |
| HarmonyOS | `assembleHap` 通过 | Mate 90 Pro 模拟器（127.0.0.1:5557） | 逐页截图：能力页出现「本地数据库」、DB 页插入 `hello crane` 后列表与「共 1 条记录」正常、分页失败滚到底出现「加载失败 + 重试」、我的页品牌头像 + 主色设置图标 + `CraneStarter 1.0 (1)` |
| Android | `assembleDebug` 通过 | AVD（Pixel 6 Pro / Small Phone） | 能力页：业务 Tab 已换购物车图标、底栏顶部有分隔线、版本 `1.0 (1)`；网络页：新增「Simulate empty」开关，打开后点 Succeed 正确显示空态（64 圆底图标 + No content）。AVD 在连续截图时 QEMU 线程 hang 崩了两次，分页失败开关 / 密码掩码 / 存储登录态卡 / 数据库页未在模拟器上逐步点完，仅由编译通过 + 代码核对确认 |

三端自动化测试现状：iOS 有单测（含本地化取词用例）+ UI 测试；Android 有 14 条单元测试（`CoreBasicsTest` 3 条、`PaginatorTest` 5 条、`DemoRepositoryTest` 6 条，`testDebugUnitTest` 全绿），仍缺 UI 测试；HarmonyOS 工程无 `test` / `ohosTest` 源集，`hvigorw tasks` 里没有任何测试任务，要补必须新增 hypium 依赖与 ohosTest 脚手架（属于工程结构改动，未动）。
