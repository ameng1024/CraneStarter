import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./globals.css";

export const metadata: Metadata = {
  title: "CraneStarter · 原生多端 App 工程模板",
  description:
    "CraneStarter 把 iOS、Android、HarmonyOS 三端原生工程收敛成一套目录约定、设计语言和接口契约。克隆、改名，直接开始写业务。",
  keywords: [
    "CraneStarter",
    "原生多端",
    "iOS",
    "Android",
    "HarmonyOS",
    "SwiftUI",
    "Jetpack Compose",
    "ArkTS",
    "Go",
    "Gin",
  ],
  icons: {
    icon: "/crane-icon.png",
    apple: "/crane-icon.png",
  },
  openGraph: {
    title: "CraneStarter · 原生多端 App 工程模板",
    description:
      "iOS、Android、HarmonyOS 三端原生，共享一套目录约定、设计语言与接口契约。",
    type: "website",
    locale: "zh_CN",
    siteName: "CraneStarter",
  },
};

export default function RootLayout({
  children,
}: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="zh-CN" className="h-full antialiased">
      <body className="min-h-full">{children}</body>
    </html>
  );
}
