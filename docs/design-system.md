# 设计系统

三端共享组件语义，但视觉按各自平台的官方规范实现：iOS 走 Apple HIG，Android 走 Material 3，鸿蒙用系统资源。iOS 的强调色取自 Ant Design 默认科技蓝 `#1677FF`，中性色用 UIKit 的系统语义色，两者的分工是——骨架像原生 iOS，品牌感来自一颗蓝。

## iOS 端色彩

全部定义在 `DesignSystem/AppColor.swift`。背景、文字、分割线、填充使用 UIKit 语义色，深浅模式和“增强对比度”由系统负责；只有品牌蓝是自定义色。

| 语义 | 浅色 | 深色 | 来源与用途 |
| --- | --- | --- | --- |
| `accent` | `#1677FF` | `#4096FF` | Ant blue-6 / blue-5，图标、选中态、Tab 强调 |
| `accentFill` | `#0E6CE8` | `#0E6CE8` | 实底按钮，白字 4.85:1 |
| `accentText` | `#0958D9` | `#4096FF` | 蓝色文字与链接，白底 6.16:1 |
| `accentPressed` | `#0958D9` | `#1677FF` | Ant blue-7，按下态 |
| `onAccent` | `#FFFFFF` | `#FFFFFF` | 主色上的文字与图标 |
| `accentSoft` | `#E6F4FF` | `#111A2C` | Ant blue-1 / 深色主色底，页面顶部氛围 |
| `accentBorder` | `#91CAFF` | `#15325B` | Ant blue-3 / 深色描边 |
| `background` | `systemGroupedBackground` | 同左 | 页面底 |
| `surface` | `secondarySystemGroupedBackground` | 同左 | 卡片 |
| `surfaceMuted` | `tertiarySystemFill` | 同左 | 输入框、次级块 |
| `fillTertiary` | `tertiarySystemFill` | 同左 | 禁用按钮填充 |
| `textPrimary` | `label` | 同左 | 正文 |
| `textSecondary` | `label` 73% | `secondaryLabel` | 说明文字，浅色 5.07:1 |
| `textTertiary` | `tertiaryLabel` | 同左 | 箭头等装饰元素，不承载信息 |
| `separator` | `separator` | 同左 | 分割线 |
| `success` | `#237804` | `#73D13D` | Ant green-8 / green-5，成功 |
| `warning` | `#8C5A00` | `#FFC53D` | Ant gold-9 / gold-5，警告 |
| `danger` | `#A8071A` | `#FF7875` | Ant red-8 / red-4，错误与危险操作 |
| `secondary` | `#2F54EB` | `#597EF7` | Ant geekblue，次级强调与图标 |
| `secondarySoft` | `#F0F5FF` | `#1D2538` | Ant geekblue-1，图标底 |

对比度按 WCAG AA 校验，关键值：白字/主按钮 `4.85:1`、蓝字/白底 `6.16:1`、次级字/白底 `5.07:1`、次级字/分组底 `4.54:1`、警告字/白底 `5.87:1`。`textTertiary` 只用于箭头、图标等非文本信息，不用于说明文字。

`AccentColor` 资源同步为 `#1677FF` / `#4096FF`，保证 Tab 选中、开关、分段控件等系统控件与代码色一致。

## iOS 端字体

统一 SF Pro，定义在 `DesignSystem/AppTypography.swift`。字号会就近吸附到系统的 Dynamic Type 文本样式，系统字号调大时整页跟着缩放，行高与容器一起长高。

- `display` 34 Bold → Large Title
- `title` 28 Bold → Title
- `headline` 17 Semibold → Headline
- `body` 17 Regular → Body
- `callout` 16 Regular → Callout
- `subheadline` 15 Regular → Subheadline
- `footnote` 13 Regular → Footnote（分组标题）
- `caption` 12 Regular → Caption 1
- 等宽信息（Bundle ID、URL）用 SF Mono，13pt 起。

页面不直接写 `font(size:)`；一级标题靠 `navigationTitle` 的 large 模式出。信息行、页头、验证码行在辅助功能字号下自动改为上下堆叠，避免把文字挤成一列。

## iOS 端间距与圆角

8pt 网格，全部走 `AppMetrics`：

| 令牌 | 值 | 用途 |
| --- | --- | --- |
| `screenPadding` | 16 | 页面左右边距 |
| `cardPadding` | 16 | 卡片内边距 |
| `itemSpacing` | 12 | 行内元素间距 |
| `sectionSpacing` | 28 | 分组之间 |
| `minTapHeight` | 44 | 最小点击高度 |
| `cardRadius` | 16 | 卡片，continuous |
| `controlRadius` | 12 | 按钮、输入框，continuous |
| `tileRadius` | 10 | 34pt 图标块，continuous |

卡片按 Apple 分组列表的做法：白面 + 连续圆角，不加描边。图片类统一用 continuous 圆角（squircle）：`BrandMarkAvatar` 默认按 Apple 应用图标比例 `size × 22.37%` 换算。App 图标保持 1024 直角满幅、无透明通道，由系统裁切；深色与着色版本交给系统自动生成。

## iOS 端交互约定

- Tab 图标用填充式 SF Symbols；推入二级页时标签栏保持可见，只有模态页才覆盖它。
- 主按钮有按下态（换 blue-7 并轻微缩放）、加载态和禁用态；禁用态用系统三级填充 + 三级文字。
- 蓝色只表达“可交互”：`accentText` 给文字与链接，`accent` 给图标与选中态，`accentFill` 给白字实底按钮，避免同一颜色既当装饰又当操作。

## 其他端

- Android：颜色取 Ant Design 默认色系（antd 6 `theme.getDesignToken()` 的取值）填入 Material 角色，定义在 `core/design/Theme.kt`，业务代码走 `MaterialTheme.colorScheme`；形状与边框按 Material 3 规格，阶梯在 `core/design/Shape.kt`（卡片 medium、图标底 small、菜单 extraSmall、按钮胶囊）。卡片是白色容器加 12 圆角，不描边。关键取值：主色 `#1677FF` / 暗 `#1668DC`，页面 `#F5F5F5` / `#000000`，卡片 `#FFFFFF` / `#141414`，文字 `rgba(0,0,0,0.88)` / `rgba(255,255,255,0.85)`，描边 `#D9D9D9` / `#424242`，分割线 `#F0F0F0` / `#303030`，成功 `#52C41A` / `#49AA19`，警告 `#FAAD14` / `#D89614`，错误 `#FF4D4F` / `#DC4446`；success / warning 在 `core/design/Color.kt`。设置里可以把主色换成 Ant Design 的另外八个预设主色（极客蓝、紫、洋红、青、绿、金、橙、红），每个主色按同一套规则生成品牌角色，取值在 `core/design/BrandPalettes.kt`：青、绿、金、橙的按钮文字换成深色，当正文色用的 `secondary` 退到更深的一阶，保证白底上看得清。登录页的输入框是只有底线的样式，拿到焦点时底线变主色；卡片里的表单输入区（`core/design/TextFields.kt` 的 `CraneTextField`）是填充式，和 iOS、鸿蒙一致：`surfaceContainerHighest` 底色、medium 圆角、不描边，标签在输入区上方，拿到焦点时底部出现一条主色线。
- HarmonyOS：`entry/src/main/resources/base/element/color.json` 与 `dark/element/color.json`，用 `$r('app.color.xxx')`。

## 通用组件

| 组件 | iOS | Android | HarmonyOS |
| --- | --- | --- | --- |
| 页面背景 | `BrandBackground` | `CraneBackground` | 页面 `backgroundColor` |
| 卡片 | `CraneCard` | `CraneCard` | `CraneCard` |
| 信息行 | `InfoRow` | `InfoRow` | `InfoRow` |
| 设置行 | `SettingsRow` / `SymbolTile` | `SettingsRow` | `SettingsRow` |
| 状态胶囊 | `StatusPill` | `StatusPill` | `StatusPill` |
| 空态/错误态 | `EmptyStateView` / `ErrorStateView` | `EmptyState` | 页面内组合 |

新增组件时先看三端是否已有同语义实现；没有就三端一起加，避免各端视觉漂移。
