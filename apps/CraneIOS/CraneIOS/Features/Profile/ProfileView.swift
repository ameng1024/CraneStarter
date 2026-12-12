import SwiftUI

private nonisolated struct ProfileAccount: Decodable, Sendable {
    let username, nickname, email, phone, role: String?
}

struct ProfileView: View {
    @Environment(AppContainer.self) private var container
    @State private var account: ProfileAccount?
    @State private var unread = 0
    @State private var confirmExit = false
    @State private var failed = false

    private var signedIn: Bool { container.session.isSignedIn }

    var body: some View {
        NavigationStack {
            List {
                Section {
                    NavigationLink {
                        if signedIn {
                            NicknameEditor(account: $account)
                        } else {
                            LoginView()
                        }
                    } label: {
                        identity
                    }
                    if failed && signedIn {
                        Button(L("刷新失败，点此重试")) { Task { await refresh() } }
                    }
                }
                Section(L("服务")) {
                    NavigationLink { SettingsView() } label: {
                        ProfileRow(icon: .settings, title: L("设置"))
                    }
                    NavigationLink { HelpView() } label: {
                        ProfileRow(icon: .help, title: L("帮助中心"))
                    }
                    NavigationLink { FeedbackView() } label: {
                        ProfileRow(icon: .feedback, title: L("意见反馈"))
                    }
                    NavigationLink { AboutView() } label: {
                        ProfileRow(icon: .about, title: L("关于我们"))
                    }
                }
                if signedIn {
                    Section {
                        Button(role: .destructive) { confirmExit = true } label: {
                            Text(L("退出登录")).frame(maxWidth: .infinity)
                        }
                    }
                }
                Text("\(container.config.displayName) \(container.config.version)")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                    .frame(maxWidth: .infinity)
                    .listRowBackground(Color.clear)
            }
            .listStyle(.insetGrouped)
            .navigationTitle(L("我的"))
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    NavigationLink {
                        if signedIn { ProfileInbox() } else { LoginView() }
                    } label: {
                        Image(systemName: "bell")
                            .overlay(alignment: .topTrailing) {
                                if signedIn && unread > 0 {
                                    Text(unread > 99 ? "99+" : String(unread))
                                        .font(.caption2.bold())
                                        .foregroundStyle(.white)
                                        .padding(.horizontal, 4)
                                        .frame(minWidth: 16, minHeight: 16)
                                        .background(.red, in: Capsule())
                                        .offset(x: 7, y: -6)
                                }
                            }
                    }
                    .accessibilityLabel(L("消息中心"))
                    .accessibilityValue(signedIn && unread > 0 ? L("\(unread) 条未读") : "")
                }
            }
            .confirmationDialog(L("退出登录"), isPresented: $confirmExit, titleVisibility: .visible) {
                Button(L("退出"), role: .destructive) { Task { await container.signOut() } }
                Button(L("取消"), role: .cancel) {}
            } message: {
                Text(L("退出后本机登录态会被清除，下次使用需要重新登录。"))
            }
            .refreshable { await refresh() }
            .task(id: container.session.token) { await refresh() }
        }
        .onChange(of: container.session.token) { _, _ in
            account = nil
            unread = 0
            failed = false
        }
    }

    private var identity: some View {
        let name = [account?.nickname, account?.username, container.session.displayName]
            .compactMap { $0 }.first { !$0.isEmpty } ?? L("当前账号")
        let contact = [account?.email, account?.phone].compactMap { $0 }
            .first { !$0.isEmpty } ?? L("个人账号")
        return HStack(spacing: 14) {
            BrandMarkAvatar(size: 68, showsBorder: true)
            VStack(alignment: .leading, spacing: 5) {
                Text(signedIn ? name : L("登录 / 注册")).font(.headline)
                Text(signedIn ? contact : L("登录后可同步个人数据"))
                    .font(.subheadline).foregroundStyle(.secondary)
                if signedIn, let role = account?.role {
                    Text(role.lowercased() == "admin" ? L("管理员") : L("普通用户"))
                        .font(.caption.weight(.medium)).foregroundStyle(.tint)
                }
            }
            .lineLimit(2)
        }
        .padding(.vertical, 6)
    }

    private func refresh() async {
        guard let token = container.session.token else { return }
        async let profile = try? container.api.send(.get("/api/v1/account/profile"), as: ProfileAccount.self)
        async let count = try? container.api.send(
            .get("/api/v1/messages", query: ["page_size": "1", "summary": "true"]), as: InboxCount.self)
        let (result, badge) = await (profile, count)
        guard !Task.isCancelled, token == container.session.token else { return }
        if let result { account = result }
        if let badge { unread = badge.unread }
        failed = result == nil || badge == nil
    }
}

private nonisolated struct InboxCount: Decodable, Sendable {
    let unread: Int
}

private struct NicknameEditor: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss
    @Binding var account: ProfileAccount?
    @State private var nickname = ""
    @State private var saving = false
    @State private var failed = false

    var body: some View {
        let value = nickname.trimmingCharacters(in: .whitespacesAndNewlines)
        Form {
            Section {
                TextField(L("昵称"), text: $nickname).disabled(saving)
            } header: { Text(L("编辑昵称")) } footer: {
                Text(L("请输入 1–50 个字符的昵称"))
            }
            if failed { Text(L("保存失败，请重试")).foregroundStyle(.red) }
        }
        .navigationTitle(L("编辑个人资料"))
        .navigationBarTitleDisplayMode(.inline)
        .onAppear { nickname = account?.nickname ?? account?.username ?? "" }
        .toolbar {
            ToolbarItem(placement: .confirmationAction) {
                Button(L("保存")) {
                    saving = true
                    Task {
                        defer { saving = false }
                        do {
                            account = try await container.api.send(
                                .put("/api/v1/account/profile", body: ["nickname": value]), as: ProfileAccount.self)
                            dismiss()
                        } catch { failed = true }
                    }
                }
                .disabled(saving || !(1...50).contains(value.unicodeScalars.count))
            }
        }
    }
}
