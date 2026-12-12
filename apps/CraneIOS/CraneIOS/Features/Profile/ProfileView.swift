//
//  ProfileView.swift
//  CraneStarter
//

import SwiftUI

/// 「我的」：可直接上线的个人信息页。
/// 未登录点卡片直接去登录，登录后同位置展示昵称与状态；服务入口只放真实可用的页面。
struct ProfileView: View {
    @Environment(AppContainer.self) private var container

    private var isSignedIn: Bool {
        container.session.isSignedIn
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                    accountCard
                    servicesCard

                    if isSignedIn {
                        signOutCard
                    }

                    versionFooter
                }
                .padding(.horizontal, AppMetrics.screenPadding)
                .padding(.bottom, 110)
            }
            .scrollIndicators(.hidden)
            .background(BrandBackground())
            .navigationTitle(L("我的"))
            .navigationBarTitleDisplayMode(.large)
        }
    }

    @ViewBuilder
    private var accountCard: some View {
        if isSignedIn {
            cardBody
        } else {
            NavigationLink {
                LoginView()
                    .toolbar(.hidden, for: .tabBar)
            } label: {
                cardBody
            }
            .buttonStyle(.plain)
            .accessibilityLabel(L("登录或注册"))
        }
    }

    private var cardBody: some View {
        CraneCard(padding: 0) {
            HStack(spacing: 15) {
                BrandMarkAvatar(size: 64, cornerRadius: 18, showsShadow: true)

                VStack(alignment: .leading, spacing: 5) {
                    HStack(spacing: 8) {
                        Group {
                            if isSignedIn {
                                Text(container.session.displayName ?? L("当前账号"))
                            } else {
                                Text(L("登录 / 注册"))
                            }
                        }
                        .font(AppFont.headline(size: 19))
                        .foregroundStyle(AppColor.textPrimary)
                        .lineLimit(1)

                        if isSignedIn {
                            StatusPill(title: L("已登录"), tint: AppColor.success)
                        }
                    }

                    Group {
                        if isSignedIn {
                            Text(L("个人账号"))
                        } else {
                            Text(L("登录后可同步个人数据"))
                        }
                    }
                    .font(AppFont.callout())
                    .foregroundStyle(AppColor.textSecondary)
                }

                Spacer(minLength: 8)

                if !isSignedIn {
                    Image(systemName: "chevron.right")
                        .font(.system(size: 13, weight: .semibold))
                        .foregroundStyle(AppColor.textTertiary)
                }
            }
            .padding(AppMetrics.cardPadding)
            .contentShape(Rectangle())
        }
    }

    private var servicesCard: some View {
        CraneCard(padding: 0) {
            VStack(spacing: 0) {
                NavigationLink {
                    SettingsView()
                        .toolbar(.hidden, for: .tabBar)
                } label: {
                    MineEntryRow(icon: "gearshape.fill", title: L("设置"), tint: AppColor.accent)
                }
                .buttonStyle(.plain)

                entryDivider

                NavigationLink {
                    HelpView()
                        .toolbar(.hidden, for: .tabBar)
                } label: {
                    MineEntryRow(icon: "questionmark.circle.fill", title: L("帮助中心"), tint: AppColor.warning)
                }
                .buttonStyle(.plain)

                entryDivider

                NavigationLink {
                    FeedbackView()
                        .toolbar(.hidden, for: .tabBar)
                } label: {
                    MineEntryRow(icon: "envelope.fill", title: L("意见反馈"), tint: AppColor.success)
                }
                .buttonStyle(.plain)

                entryDivider

                NavigationLink {
                    AboutView()
                        .toolbar(.hidden, for: .tabBar)
                } label: {
                    MineEntryRow(icon: "info.circle.fill", title: L("关于我们"), tint: AppColor.secondary)
                }
                .buttonStyle(.plain)
            }
            .padding(.vertical, 5)
        }
    }

    private var signOutCard: some View {
        CraneCard(padding: 0) {
            Button {
                Task { await container.signOut() }
            } label: {
                HStack(spacing: 13) {
                    RoundedRectangle(cornerRadius: 10, style: .continuous)
                        .fill(
                            LinearGradient(
                                colors: [AppColor.warning.opacity(0.92), AppColor.warning.opacity(0.55)],
                                startPoint: .topLeading,
                                endPoint: .bottomTrailing
                            )
                        )
                        .frame(width: 36, height: 36)
                        .overlay {
                            Image(systemName: "rectangle.portrait.and.arrow.right")
                                .font(.system(size: 15, weight: .semibold))
                                .foregroundStyle(.white)
                        }

                    Text(L("退出登录"))
                        .font(AppFont.body(size: 16))
                        .foregroundStyle(AppColor.textPrimary)

                    Spacer(minLength: 8)
                }
                .padding(.horizontal, AppMetrics.cardPadding)
                .padding(.vertical, 12)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
        }
    }

    private var entryDivider: some View {
        Divider()
            .overlay(AppColor.separator)
            .padding(.leading, 65)
    }

    /// 页脚只留版本名与版权，构建号属于调试信息，不上页面。
    private var versionFooter: some View {
        VStack(spacing: 4) {
            Text("\(container.config.displayName) \(container.config.version)")
            Text("© 2026 \(container.config.displayName)")
        }
        .font(AppFont.caption())
        .foregroundStyle(AppColor.textTertiary)
        .frame(maxWidth: .infinity)
        .padding(.top, 4)
    }
}

struct MineEntryRow: View {
    let icon: String
    let title: String
    let tint: Color

    var body: some View {
        HStack(spacing: 13) {
            RoundedRectangle(cornerRadius: 10, style: .continuous)
                .fill(
                    LinearGradient(
                        colors: [tint.opacity(0.92), tint.opacity(0.55)],
                        startPoint: .topLeading,
                        endPoint: .bottomTrailing
                    )
                )
                .frame(width: 36, height: 36)
                .overlay {
                    Image(systemName: icon)
                        .font(.system(size: 16, weight: .semibold))
                        .foregroundStyle(.white)
                }
                .shadow(color: tint.opacity(0.18), radius: 3, x: 0, y: 1)
                .accessibilityHidden(true)

            Text(title)
                .font(AppFont.body(size: 16))
                .foregroundStyle(AppColor.textPrimary)

            Spacer(minLength: 8)

            Image(systemName: "chevron.right")
                .font(.system(size: 12, weight: .semibold))
                .foregroundStyle(AppColor.textTertiary)
        }
        .padding(.horizontal, AppMetrics.cardPadding)
        .padding(.vertical, 12)
        .contentShape(Rectangle())
    }
}

#Preview {
    ProfileView()
        .environment(AppContainer())
}
