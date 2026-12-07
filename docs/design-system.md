# 设计系统

模板的视觉基调来自品牌 logo：宣纸底、朱砂红、远山青、墨色文字。三端使用同一组语义色和字号角色，不直接写十六进制颜色。

## 色彩

| 语义 | 浅色 | 深色 | 用途 |
| --- | --- | --- | --- |
| `background` | `#F6F2E9` | `#131416` | 页面底色 |
| `surface` | `#FFFDF8` | `#1C1E22` | 卡片 |
| `surfaceMuted` | `#EDE7DB` | `#26292E` | 胶囊、次级块 |
| `textPrimary` | `#1B1D20` | `#F2EEE4` | 标题、正文 |
| `textSecondary` | `#6C675D` | `#A7A29A` | 说明文字 |
| `textTertiary` | `#9A9488` | `#74706A` | 辅助信息 |
| `accent` | `#B03A2E` | `#E8836B` | 主按钮、选中态 |
| `onAccent` | `#FFFBF4` | `#1A1210` | 主色上的文字 |
| `secondary` | `#4C7A78` | `#83B5B0` | 次级强调、图标 |
| `secondarySoft` | `#DDE9E4` | `#243433` | 图标底 |
| `success` | `#3F7A5E` | `#7BC3A0` | 成功 |
| `warning` | `#B17523` | `#E0B167` | 警告 |
| `divider` | `#E2DACB` | `#32353A` | 分割线 |

各端入口：

- iOS：`DesignSystem/AppColor.swift`，通过 `Color(light:dark:)` 动态适配。
- Android：`core/design/Color.kt` + `Theme.kt`，`MaterialTheme.colorScheme`。
- HarmonyOS：`entry/src/main/resources/base/element/color.json` 与 `dark/element/color.json`，用 `$r('app.color.xxx')`。

## 字体

- 品牌标题用衬线体：iOS `.system(.largeTitle, design: .serif)`；Android `FontFamily.Serif`；鸿蒙 `HarmonyOS Sans`（系统未内置衬线时回退）。
- 正文使用系统无衬线；等宽信息（Bundle ID、URL）用 monospace。
- 字号角色：`display 34`、`title 28`、`headline 22`、`body 16`、`caption 12`。
- 不写死字号，统一走 `AppTypography`（iOS）、`MaterialTheme.typography`（Android）、资源与组件参数（鸿蒙）。

## 间距与圆角

| 令牌 | 值 |
| --- | --- |
| `screen` | 20 |
| `section` | 16 |
| `item` | 12 |
| `tight` | 8 |
| 卡片圆角 | 20 |
| 控件圆角 | 10–12 |
| 胶囊圆角 | 999 |

## 通用组件

| 组件 | iOS | Android | HarmonyOS |
| --- | --- | --- | --- |
| 页面背景 | `BrandBackground` | `CraneBackground` | 页面 `backgroundColor` |
| 卡片 | `CraneCard` | `CraneCard` | `CraneCard` |
| 信息行 | `InfoRow` | `InfoRow` | `InfoRow` |
| 设置行 | `SettingsRow` | `SettingsRow` | `SettingsRow` |
| 状态胶囊 | `StatusPill` | `StatusPill` | `StatusPill` |
| 空态/错误态 | `EmptyState` / `ErrorState` | `EmptyState` | 页面内组合 |

新增组件时先看三端是否已有同语义实现；没有就三端一起加，避免各端视觉漂移。
