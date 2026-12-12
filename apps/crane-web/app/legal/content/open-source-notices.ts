import type { LegalContent } from "../types";

export const openSourceNotices: LegalContent = {
  summary:
    "CraneStarter 各端使用的主要开源组件、许可证类型与获取完整清单的方式；本清单随版本更新。",
  updatedAt: "2026-12-13",
  effectiveAt: "2026-12-09",
  sections: [
    {
      heading: "说明",
      blocks: [
        {
          type: "p",
          text: "CraneStarter 客户端、服务端与官网在开发中使用了若干开源软件。我们尊重并感谢这些项目的作者与贡献者，并按各自许可证的要求保留版权声明与许可条款。",
        },
        {
          type: "note",
          text: "本页列出各端的主要直接依赖。完整的传递依赖清单与许可证原文可通过 support@aurvis.com.cn 索取，或在项目开源仓库中查看。",
        },
      ],
    },
    {
      heading: "Android 客户端",
      blocks: [
        {
          type: "table",
          head: ["组件", "版本", "许可证", "用途"],
          rows: [
            ["Kotlin 标准库、kotlinx.coroutines", "2.2.10 / 1.9.0", "Apache-2.0", "语言运行时与协程"],
            ["kotlinx.serialization", "1.8.1", "Apache-2.0", "JSON 序列化"],
            ["AndroidX Core / AppCompat / Lifecycle / Navigation / DataStore", "见版本目录", "Apache-2.0", "基础组件、生命周期、导航、本地存储"],
            ["Jetpack Compose（UI / Material3）", "BOM 2026.09.00", "Apache-2.0", "声明式界面"],
            ["CoolMallKotlin", "见仓库许可文件", "MIT", "登录、注册和关于页面的部分实现参考"],
            ["OkHttp", "5.5.0", "Apache-2.0", "HTTP 客户端"],
            ["Room", "2.8.5", "Apache-2.0", "本地数据库"],
            ["JUnit / AndroidX Test / Espresso", "4.13.2 / 1.3.0 / 3.7.0", "EPL-1.0 / Apache-2.0", "仅测试使用，不随应用分发"],
          ],
        },
      ],
    },
    {
      heading: "HarmonyOS 与 iOS 客户端",
      blocks: [
        {
          type: "table",
          head: ["组件", "版本", "许可证", "用途"],
          rows: [
            ["ArkTS / ArkUI 系统能力", "随系统 SDK", "系统 SDK 许可", "鸿蒙客户端界面与能力调用"],
            ["@ohos/hypium", "1.0.21", "Apache-2.0", "鸿蒙单元测试，仅开发期使用"],
            ["SwiftUI / Foundation", "随系统 SDK", "Apple SDK 许可", "iOS 客户端界面与系统能力调用"],
          ],
        },
      ],
    },
    {
      heading: "服务端",
      blocks: [
        {
          type: "table",
          head: ["组件", "许可证", "用途"],
          rows: [
            ["Gin", "MIT", "HTTP 框架与路由"],
            ["GORM 及驱动", "MIT", "数据访问"],
            ["Casbin、gorm-adapter", "Apache-2.0", "权限模型"],
            ["go-playground/validator", "MIT", "请求参数校验"],
            ["golang-jwt/jwt", "MIT", "登录令牌"],
            ["Viper、zap、Wire", "MIT / MIT / Apache-2.0", "配置、日志、依赖注入"],
            ["gorilla/websocket、google/uuid", "BSD-3-Clause", "长连接与标识生成"],
            ["aliyun SDK、go-pay", "Apache-2.0", "对象存储与支付接入"],
            ["sentry-go", "MIT", "错误上报（默认关闭）"],
          ],
        },
      ],
    },
    {
      heading: "官网与后台",
      blocks: [
        {
          type: "table",
          head: ["组件", "许可证", "用途"],
          rows: [
            ["Next.js、React、React DOM、Tailwind CSS", "MIT", "官网框架、视图与样式"],
            ["Lucide React", "ISC / MIT", "官网界面图标"],
            ["Simple Icons", "CC0-1.0", "平台与技术栈图标"],
            ["Umi Max、Ant Design Pro、Ant Design", "MIT", "后台管理框架与组件"],
            ["dayjs 等构建与运行依赖", "MIT", "日期处理、构建工具链"],
          ],
        },
        {
          type: "p",
          text: "官网未内嵌第三方网络字体，中文与西文均使用系统字体渲染。",
        },
      ],
    },
    {
      heading: "许可证类型说明",
      blocks: [
        {
          type: "list",
          items: [
            "Apache-2.0：允许商用与修改，需保留版权与许可声明，并对修改过的文件作出说明。",
            "MIT：允许商用与修改，需保留版权与许可声明。",
            "BSD-3-Clause：允许商用与修改，需保留版权声明，且不得用作者名义为衍生产品背书。",
            "EPL-1.0：仅用于测试依赖，不随应用分发。",
          ],
        },
        {
          type: "p",
          text: "上述许可证均不要求我们公开自有业务代码。",
        },
      ],
    },
    {
      heading: "商标与致谢",
      blocks: [
        {
          type: "p",
          text: "文中出现的 Android、Google Play 为 Google LLC 的商标，iOS、App Store 为 Apple Inc. 的商标，HarmonyOS、AppGallery 为华为技术有限公司的商标，其余产品或公司名称均为其各自所有者的商标。",
        },
        {
          type: "p",
          text: "如你是某个开源项目的作者，认为本页的署名或许可声明有误，请通过下方邮箱联系我们，我们会在核实后更正。",
        },
      ],
    },
    {
      heading: "获取完整清单",
      blocks: [
        {
          type: "list",
          items: [
            "邮件索取：support@aurvis.com.cn（说明需要的平台与版本）",
            "项目仓库：随代码提供依赖清单与许可证文件",
            "客户端内：设置与关于页面标注当前版本号，便于定位对应清单",
          ],
        },
      ],
    },
  ],
};
