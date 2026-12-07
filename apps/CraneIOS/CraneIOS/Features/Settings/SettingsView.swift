//
//  SettingsView.swift
//  CraneKit
//

import SwiftUI

struct SettingsView: View {
    @Environment(AppContainer.self) private var container

    @State private var cacheSize: Int64 = 0
    @State private var isClearing = false
    @State private var showsClearedAlert = false

    var body: some View {
        @Bindable var settings = container.settings

        NavigationStack {
            List {
                Section {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("主题")
                            .font(AppFont.callout(size: 15))
                            .foregroundStyle(AppColor.textSecondary)

                        Picker("主题", selection: $settings.appearance) {
                            ForEach(AppAppearance.allCases) { appearance in
                                Text(appearance.title).tag(appearance)
                            }
                        }
                        .pickerStyle(.segmented)
                        .labelsHidden()
                    }
                    .padding(.vertical, 6)
                } header: {
                    Text("外观")
                }

                Section {
                    HStack(spacing: 12) {
                        SettingsRow(icon: "globe", title: "界面语言")

                        Spacer(minLength: 8)

                        Picker("界面语言", selection: $settings.language) {
                            ForEach(AppLanguage.allCases) { language in
                                Text(language.title).tag(language)
                            }
                        }
                        .labelsHidden()
                        .tint(AppColor.accent)
                    }
                } header: {
                    Text("语言")
                }

                Section {
                    Button {
                        clearCache()
                    } label: {
                        HStack {
                            SettingsRow(
                                icon: "trash",
                                title: "清除缓存",
                                subtitle: "接口响应与临时文件",
                                tint: AppColor.warning
                            )
                            Spacer(minLength: 8)
                            Text(cacheSizeText)
                                .font(AppFont.caption())
                                .foregroundStyle(AppColor.textTertiary)
                        }
                    }
                    .disabled(isClearing)
                } header: {
                    Text("通用")
                }

                Section {
                    NavigationLink {
                        AboutView()
                    } label: {
                        SettingsRow(
                            icon: "info.circle",
                            title: "关于",
                            subtitle: container.config.versionDescription
                        )
                    }
                } header: {
                    Text("关于")
                }

                #if DEBUG
                Section {
                    InfoRow(title: "环境", value: container.config.environment.title)
                    InfoRow(title: "API 地址", value: container.config.apiHostDescription, isMonospaced: true)
                    InfoRow(title: "Bundle ID", value: container.config.bundleIdentifier, isMonospaced: true)
                } header: {
                    Text("开发者")
                }
                #endif
            }
            .listStyle(.insetGrouped)
            .scrollContentBackground(.hidden)
            .background(BrandBackground())
            .navigationTitle("设置")
            .task {
                await refreshCacheSize()
            }
            .alert("缓存已清除", isPresented: $showsClearedAlert) {
                Button("好", role: .cancel) {}
            }
        }
    }

    private var cacheSizeText: String {
        ByteCountFormatter.string(fromByteCount: cacheSize, countStyle: .file)
    }

    private func refreshCacheSize() async {
        cacheSize = await container.cache.sizeInBytes()
    }

    private func clearCache() {
        isClearing = true
        Task {
            await container.cache.clear()
            await refreshCacheSize()
            isClearing = false
            showsClearedAlert = true
        }
    }
}

#Preview {
    SettingsView()
        .environment(AppContainer())
}
