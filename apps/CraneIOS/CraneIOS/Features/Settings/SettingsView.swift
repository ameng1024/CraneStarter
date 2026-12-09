//
//  SettingsView.swift
//  CraneStarter
//

import SwiftUI

struct SettingsView: View {
    @Environment(AppContainer.self) private var container

    @State private var cacheSize: Int64 = 0
    @State private var showsClearedAlert = false
    @State private var updateNotice: String?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                SettingsCards(
                    settings: container.settings,
                    cacheSize: cacheSize,
                    onClearCache: clearCache
                )

                aboutSection

                #if DEBUG
                developerSection
                #endif
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 8)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("设置"))
        .navigationBarTitleDisplayMode(.inline)
        .task { await refreshCacheSize() }
        .alert(L("缓存已清除"), isPresented: $showsClearedAlert) {
            Button(L("好"), role: .cancel) {}
        }
    }

    private var aboutSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: L("其他"))

            CraneCard(padding: 0) {
                VStack(spacing: 0) {
                    NavigationLink {
                        AboutView()
                    } label: {
                        HStack(spacing: 12) {
                            SettingsRow(
                                icon: "info.circle",
                                title: L("关于我们")
                            )
                            Spacer(minLength: 8)
                            Image(systemName: "chevron.right")
                                .font(.system(size: 12, weight: .semibold))
                                .foregroundStyle(AppColor.textTertiary)
                        }
                        .padding(.horizontal, AppMetrics.cardPadding)
                        .padding(.vertical, 10)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)

                    Divider()
                        .overlay(AppColor.separator)
                        .padding(.leading, AppMetrics.cardPadding + 46)

                    Button(action: checkForUpdates) {
                        HStack(spacing: 12) {
                            SettingsRow(
                                icon: "arrow.triangle.2.circlepath",
                                title: L("检查更新"),
                                subtitle: container.updates.isChecking
                                    ? L("正在检查…")
                                    : container.config.versionDescription
                            )
                            if container.updates.isChecking {
                                ProgressView()
                                    .controlSize(.small)
                                    .tint(AppColor.textTertiary)
                            }
                        }
                        .padding(.horizontal, AppMetrics.cardPadding)
                        .padding(.vertical, 10)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .disabled(container.updates.isChecking)
                }
            }
        }
        .alert(
            L("检查更新"),
            isPresented: Binding(
                get: { updateNotice != nil },
                set: { if !$0 { updateNotice = nil } }
            )
        ) {
            Button(L("好"), role: .cancel) { updateNotice = nil }
        } message: {
            Text(updateNotice ?? "")
        }
    }

    #if DEBUG
    private var developerSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: L("开发者"))

            CraneCard {
                VStack(spacing: 13) {
                    InfoRow(title: L("运行环境"), value: container.config.environment.title)
                    Divider().overlay(AppColor.separator)
                    InfoRow(
                        title: L("API 地址"),
                        value: container.config.apiHostDescription,
                        isMonospaced: true
                    )
                    Divider().overlay(AppColor.separator)
                    InfoRow(
                        title: "Bundle ID",
                        value: container.config.bundleIdentifier,
                        isMonospaced: true
                    )
                }
            }
        }
    }
    #endif

    private func refreshCacheSize() async {
        cacheSize = await container.cache.sizeInBytes()
    }

    private func clearCache() {
        Task {
            await container.cache.clear()
            await refreshCacheSize()
            showsClearedAlert = true
        }
    }

    private func checkForUpdates() {
        Task {
            switch await container.updates.check(manual: true) {
            case .none:
                break
            case .upToDate:
                updateNotice = L("当前已是最新版本")
            case .failed(let message):
                updateNotice = message.isEmpty
                    ? L("检查更新失败，请稍后重试")
                    : message
            }
        }
    }
}

#Preview {
    NavigationStack {
        SettingsView()
            .environment(AppContainer())
    }
}
