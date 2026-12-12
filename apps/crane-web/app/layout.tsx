import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./globals.css";

const title = "CraneStarter · 原生多端 App 工程模板";
const description =
    "使用 SwiftUI、Jetpack Compose 和 ArkUI 开发 iOS、Android 与 HarmonyOS 原生应用。CraneStarter 提供 Go 服务、Web 官网和运营后台，内置账号、消息、会员与积分模块。";

export const metadata: Metadata = {
    title,
    description,
    icons: { icon: "/crane-icon.png", apple: "/crane-icon.png" },
    openGraph: { title, description, type: "website", locale: "zh_CN", siteName: "CraneStarter" },
};

export default function RootLayout({ children }: Readonly<{ children: ReactNode }>) {
    return (
        <html lang="zh-CN">
            <body>{children}</body>
        </html>
    );
}
