# 新增一个业务功能

以「任务列表」为例，三端按相同顺序落地：模型 → 接口 → 状态 → 页面 → 路由。

## 1. iOS

1. 模型：`CraneIOS/Core/Models/Task.swift`，遵循 `Codable`、`Identifiable`。
2. 接口：在 `Core/Networking/Endpoint.swift` 增加 `case tasks`，实现 `path` 与 `method`。
3. 状态：`Features/Tasks/TasksViewModel.swift`，`@MainActor @Observable`，持有 `load()`、`tasks`、`errorMessage`。
4. 页面：`Features/Tasks/TasksView.swift`，用 `CraneCard`、`StateViews` 组装空态/错误态。
5. 路由：在 `App/RootView.swift` 增加 `Tab` 或在设置页加 `NavigationLink`。
6. 取依赖：`@Environment(AppContainer.self)`，调用 `container.api.get(...)`。

新增 Swift 文件会被 Xcode 的同步目录自动纳入编译，不需要改 `project.pbxproj`。

## 2. Android

1. 模型：`core/model/Task.kt`，`@Serializable`。
2. 接口：在对应 feature 的 repository 中调用 `container.api.get("/tasks", Task.serializer())`。
3. 状态：`feature/tasks/TasksViewModel.kt`，`StateFlow<TasksUiState>`。
4. 页面：`feature/tasks/TasksScreen.kt`，用 `CraneCard`、`SectionHeader` 组装；加载/空/错误/成功交给 `StateContainer` + `UiState`。
5. 路由：在 `core/navigation/Routes.kt` 增加一个 `@Serializable` 路由类（参数写在类里），再在 `app/CraneApp.kt` 的 `NavHost` 注册 `composable<新路由> { }`。
6. 文案：`res/values/strings.xml` 与 `res/values-en/strings.xml` 同步增加。

## 3. HarmonyOS

1. 模型：`commons/common/src/main/ets/core/models/Task.ets`，导出 `interface Task`。
2. 接口：页面或 ViewModel 调用 `AppContainer.get().api.get<Task[]>('/tasks')`。
3. 状态：`@ObservedV2` 类 + `@Trace` 字段，或在页面内用 `@Local`。
4. 页面：`entry/src/main/ets/pages/TasksPage.ets`，复用 `components/Common.ets`。
5. 路由：`pages/Index.ets` 的 `destination(name)` 增加分支，用 `pathStack.pushPathByName('tasks', null)` 打开。
6. 文案：`entry/src/main/resources/base/element/string.json` 与 `en_US/element/string.json` 同步增加。

## 检查清单

- [ ] 三端接口路径、字段名一致
- [ ] 空态、错误态、加载态都有
- [ ] 深浅色下对比度正常
- [ ] 中英文都不溢出
- [ ] Token 失效时能回到未登录状态
- [ ] 新增文案没有硬编码
