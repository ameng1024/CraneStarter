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
        @Bindable var settings = container.settings
        List {
            Section {
                Picker(selection: $settings.appearance) {
                    ForEach(AppAppearance.allCases) { Text($0.title).tag($0) }
                } label: {
                    ProfileRow(icon: .theme, title: L("主题"))
                }
                Picker(selection: $settings.language) {
                    ForEach(AppLanguage.allCases) { Text($0.title).tag($0) }
                } label: {
                    ProfileRow(icon: .language, title: L("界面语言"))
                }
                Button(action: clearCache) {
                    LabeledContent {
                        Text(ByteCountFormatter.string(fromByteCount: cacheSize, countStyle: .file))
                    } label: {
                        ProfileRow(icon: .cache, title: L("清除缓存"), subtitle: L("接口响应与临时文件"))
                    }
                }
            }
            .pickerStyle(.menu)

            Section(L("其他")) {
                NavigationLink { AboutView() } label: {
                    ProfileRow(icon: .about, title: L("关于我们"))
                }
                Button(action: checkForUpdates) {
                    LabeledContent {
                        if container.updates.isChecking {
                            ProgressView().controlSize(.small).accessibilityLabel(L("正在检查…"))
                        }
                        Text(container.config.version)
                    } label: {
                        ProfileRow(icon: .update, title: L("检查更新"))
                    }
                }
                .disabled(container.updates.isChecking)
            }
            #if DEBUG
            Section(L("开发者")) {
                LabeledContent(L("运行环境"), value: container.config.environment.title)
                LabeledContent(L("API 地址"), value: container.config.apiHostDescription)
                LabeledContent("Bundle ID", value: container.config.bundleIdentifier)
            }
            #endif
        }
        .listStyle(.insetGrouped)
        .navigationTitle(L("设置"))
        .navigationBarTitleDisplayMode(.inline)
        .task { await refreshCacheSize() }
        .alert(L("缓存已清除"), isPresented: $showsClearedAlert) {
            Button(L("好"), role: .cancel) {}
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
