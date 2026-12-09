//
//  StorageDemoView.swift
//  CraneStarter
//

import SwiftUI

/// 本地存储示例：偏好走 UserDefaults，登录态走 Keychain。
/// 两者都只通过封装读写，页面不直接碰存储细节。
struct StorageDemoView: View {
    @Environment(AppContainer.self) private var container
    @AppStorage("demo.counter") private var counter = 0

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                CraneCard {
                    VStack(alignment: .leading, spacing: 14) {
                        HStack {
                            Text(L("本地计数"))
                                .font(AppFont.headline())
                                .foregroundStyle(AppColor.textPrimary)
                            Spacer()
                            StatusPill(title: "UserDefaults", tint: AppColor.success)
                        }

                        Text("\(counter)")
                            .font(AppFont.display(size: 40))
                            .foregroundStyle(AppColor.textPrimary)
                            .contentTransition(.numericText())

                        HStack(spacing: 10) {
                            Button {
                                withAnimation { counter += 1 }
                            } label: {
                                Text(L("加一"))
                                    .font(AppFont.headline(size: 15))
                                    .foregroundStyle(AppColor.onAccent)
                                    .frame(maxWidth: .infinity)
                                    .frame(height: 44)
                                    .background(
                                        RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                                            .fill(AppColor.accent)
                                    )
                            }
                            .buttonStyle(.plain)

                            QuietButton(title: L("清零"), isDestructive: true) {
                                withAnimation { counter = 0 }
                            }
                            .frame(maxWidth: 120)
                        }
                    }
                }

                CraneCard {
                    VStack(alignment: .leading, spacing: 13) {
                        HStack {
                            Text(L("登录态"))
                                .font(AppFont.headline())
                                .foregroundStyle(AppColor.textPrimary)
                            Spacer()
                            StatusPill(title: "Keychain", tint: AppColor.secondary)
                        }

                        InfoRow(
                            title: L("当前状态"),
                            value: container.session.isSignedIn
                                ? L("已登录")
                                : L("未登录")
                        )
                        Divider().overlay(AppColor.separator)
                        InfoRow(
                            title: "Token",
                            value: container.session.token.map { String($0.prefix(12)) + "…" } ?? "—",
                            isMonospaced: true
                        )

                        if container.session.isSignedIn {
                            QuietButton(title: L("退出登录"), isDestructive: true) {
                                Task { await container.signOut() }
                            }
                        } else {
                            QuietButton(title: L("去登录")) {
                                container.session.signIn(token: "demo-\(UUID().uuidString)")
                            }
                        }
                    }
                }

                Text(L("重启应用后计数和登录态都会保留，卸载才会清除。"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .padding(.horizontal, 4)
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("本地存储"))
        .navigationBarTitleDisplayMode(.inline)
    }
}

/// 文件缓存示例：写入、读取、清理，和设置页的缓存大小是同一份数据。
struct CacheDemoView: View {
    @Environment(AppContainer.self) private var container

    @State private var content: String?
    @State private var sizeText = "—"
    @State private var justWrote = false

    private let key = "demo/note.txt"

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                CraneCard {
                    VStack(alignment: .leading, spacing: 12) {
                        HStack {
                            Text(L("磁盘缓存"))
                                .font(AppFont.headline())
                                .foregroundStyle(AppColor.textPrimary)
                            Spacer()
                            StatusPill(title: sizeText, tint: AppColor.secondary)
                        }

                        Text(L("FileCache 按 key 存临时文件，图片、导出文件、接口响应都能放。"))
                            .font(AppFont.callout())
                            .foregroundStyle(AppColor.textSecondary)

                        PrimaryButton(title: justWrote ? L("已写入") : L("写入文件"), systemImage: "square.and.arrow.down") {
                            write()
                        }
                        QuietButton(title: L("读取文件")) { Task { await read() } }
                        QuietButton(title: L("清除缓存"), isDestructive: true) {
                            Task {
                                await container.cache.clear()
                                content = nil
                                justWrote = false
                                await refreshSize()
                            }
                        }
                    }
                }

                CraneCard {
                    VStack(alignment: .leading, spacing: 8) {
                        Text(L("缓存内容"))
                            .font(AppFont.caption())
                            .foregroundStyle(AppColor.textTertiary)

                        if let content {
                            Text(content)
                                .font(AppFont.monospaced())
                                .foregroundStyle(AppColor.textPrimary)
                                .textSelection(.enabled)
                        } else {
                            Text(L("还没有写入内容"))
                                .font(AppFont.callout())
                                .foregroundStyle(AppColor.textTertiary)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("文件缓存"))
        .navigationBarTitleDisplayMode(.inline)
        .task { await refreshSize() }
    }

    private func write() {
        let text = "written at \(Date().formatted(date: .omitted, time: .standard))"
        if let data = text.data(using: .utf8) {
            Task {
                await container.cache.store(data, for: key)
                content = text
                justWrote = true
                await refreshSize()
            }
        }
    }

    private func read() async {
        if let data = await container.cache.data(for: key) {
            content = String(decoding: data, as: UTF8.self)
        } else {
            content = nil
        }
        await refreshSize()
    }

    private func refreshSize() async {
        let bytes = await container.cache.sizeInBytes()
        sizeText = ByteCountFormatter.string(fromByteCount: bytes, countStyle: .file)
    }
}

#Preview(L("本地存储")) {
    NavigationStack {
        StorageDemoView()
            .environment(AppContainer())
    }
}

#Preview(L("文件缓存")) {
    NavigationStack {
        CacheDemoView()
            .environment(AppContainer())
    }
}
