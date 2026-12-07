//
//  HomeView.swift
//  CraneKit
//

import SwiftUI

struct HomeView: View {
    @Environment(AppContainer.self) private var container

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                    hero
                    overviewCard
                    capabilitiesSection
                    nextStepsSection
                }
                .padding(.horizontal, AppMetrics.screenPadding)
                .padding(.top, 16)
                .padding(.bottom, 110)
            }
            .scrollIndicators(.hidden)
            .background(BrandBackground())
            .toolbar(.hidden, for: .navigationBar)
        }
    }

    private var hero: some View {
        VStack(alignment: .leading, spacing: 16) {
            HStack(spacing: 14) {
                Image("BrandMark")
                    .resizable()
                    .scaledToFill()
                    .frame(width: 56, height: 56)
                    .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
                    .overlay(
                        RoundedRectangle(cornerRadius: 16, style: .continuous)
                            .strokeBorder(AppColor.separator.opacity(0.6))
                    )

                VStack(alignment: .leading, spacing: 3) {
                    Text(container.config.displayName)
                        .font(AppFont.display(size: 30))
                        .foregroundStyle(AppColor.textPrimary)
                    Text("原生多端应用模板")
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)
                }
            }

            HStack(spacing: 8) {
                StatusPill(title: "iOS · SwiftUI", tint: AppColor.accent)
                StatusPill(title: "Android · Compose", tint: AppColor.secondary)
                StatusPill(title: "HarmonyOS · ArkUI", tint: AppColor.warning)
            }
        }
    }

    private var overviewCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 14) {
                HStack {
                    Text("当前工程")
                        .font(AppFont.headline())
                        .foregroundStyle(AppColor.textPrimary)
                    Spacer()
                    StatusPill(title: LocalizedStringKey(container.config.environment.title), tint: AppColor.success)
                }

                Divider().overlay(AppColor.separator)

                InfoRow(title: "版本", value: container.config.versionDescription)
                InfoRow(title: "Bundle ID", value: container.config.bundleIdentifier, isMonospaced: true)
                InfoRow(title: "API 地址", value: container.config.apiHostDescription, isMonospaced: true)
            }
        }
    }

    private var capabilitiesSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: "已内置能力")

            CraneCard(padding: 0) {
                VStack(spacing: 0) {
                    ForEach(Array(Capability.all.enumerated()), id: \.offset) { index, item in
                        CapabilityRow(capability: item)
                        if index < Capability.all.count - 1 {
                            Divider()
                                .overlay(AppColor.separator)
                                .padding(.leading, 62)
                        }
                    }
                }
                .padding(.vertical, 4)
            }
        }
    }

    private var nextStepsSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: "开始改造")

            CraneCard {
                VStack(alignment: .leading, spacing: 12) {
                    Text("这个工程只保留基础设施，业务从空页面开始。")
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)

                    VStack(alignment: .leading, spacing: 10) {
                        StepRow(index: 1, title: "改配置", detail: "AppConfig 与 Info.plist 的 APIBaseURL")
                        StepRow(index: 2, title: "写功能", detail: "复制 Features 下的目录结构")
                        StepRow(index: 3, title: "跑脚本", detail: "三端命名一次同步，见 scripts/bootstrap.sh")
                    }
                }
            }
        }
    }

    fileprivate struct Capability: Identifiable {
        let id = UUID()
        let icon: String
        let title: LocalizedStringKey
        let detail: LocalizedStringKey
        let tint: Color

        static let all: [Capability] = [
            Capability(
                icon: "slider.horizontal.3",
                title: "配置中心",
                detail: "环境、版本与 API 地址集中管理",
                tint: AppColor.accent
            ),
            Capability(
                icon: "network",
                title: "网络层",
                detail: "统一信封、错误映射、Token 注入",
                tint: AppColor.secondary
            ),
            Capability(
                icon: "externaldrive",
                title: "本地存储",
                detail: "Keychain、偏好设置、磁盘缓存",
                tint: AppColor.accent
            ),
            Capability(
                icon: "paintpalette",
                title: "设计系统",
                detail: "动态色、字体角色、通用组件",
                tint: AppColor.warning
            ),
            Capability(
                icon: "globe",
                title: "多语言与主题",
                detail: "中英文资源，深浅色跟随或手动切换",
                tint: AppColor.success
            ),
            Capability(
                icon: "doc.text.magnifyingglass",
                title: "可观测性",
                detail: "OSLog 分类日志，按 subsystem 过滤",
                tint: AppColor.textSecondary
            ),
        ]
    }
}

private struct CapabilityRow: View {
    let capability: HomeView.Capability

    var body: some View {
        HStack(spacing: 14) {
            Image(systemName: capability.icon)
                .font(.system(size: 16, weight: .medium))
                .foregroundStyle(capability.tint)
                .frame(width: 34, height: 34)
                .background(capability.tint.opacity(0.12), in: RoundedRectangle(cornerRadius: 10, style: .continuous))

            VStack(alignment: .leading, spacing: 2) {
                Text(capability.title)
                    .font(AppFont.body(size: 15))
                    .foregroundStyle(AppColor.textPrimary)
                Text(capability.detail)
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
            }

            Spacer(minLength: 0)
        }
        .padding(.horizontal, AppMetrics.cardPadding)
        .padding(.vertical, 11)
    }
}

private struct StepRow: View {
    let index: Int
    let title: LocalizedStringKey
    let detail: LocalizedStringKey

    var body: some View {
        HStack(alignment: .top, spacing: 10) {
            Text("\(index)")
                .font(AppFont.caption(size: 11))
                .foregroundStyle(AppColor.onAccent)
                .frame(width: 20, height: 20)
                .background(AppColor.accent, in: Circle())

            VStack(alignment: .leading, spacing: 1) {
                Text(title)
                    .font(AppFont.callout(size: 14))
                    .foregroundStyle(AppColor.textPrimary)
                Text(detail)
                    .font(AppFont.caption(size: 11))
                    .foregroundStyle(AppColor.textTertiary)
            }
        }
    }
}

#Preview {
    HomeView()
        .environment(AppContainer())
}
