//
//  ProfileView.swift
//  CraneStarter
//

import SwiftUI

/// 「我的」：个人信息 + 设置 / 帮助 / 反馈 / 关于。
struct ProfileView: View {
    @Environment(AppContainer.self) private var container

    private var isSignedIn: Bool {
        container.session.isSignedIn
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 22) {
                    profileCard
                    servicesCard
                    versionFooter
                }
                .padding(.horizontal, AppMetrics.screenPadding)
                .padding(.top, 8)
                .padding(.bottom, 110)
            }
            .scrollIndicators(.hidden)
            .background(BrandBackground())
            .navigationTitle("我的")
            .navigationBarTitleDisplayMode(.large)
        }
    }

    private var profileCard: some View {
        NavigationLink {
            ProfileDetailView()
        } label: {
            CraneCard(padding: 0) {
                VStack(spacing: 0) {
                    HStack(spacing: 15) {
                        BrandMarkAvatar(size: 64, cornerRadius: 18, showsShadow: true)

                        VStack(alignment: .leading, spacing: 5) {
                            HStack(spacing: 8) {
                                Text(isSignedIn ? "CraneStarter 用户" : "未登录")
                                    .font(AppFont.headline(size: 19))
                                    .foregroundStyle(AppColor.textPrimary)

                                StatusPill(
                                    title: LocalizedStringKey(isSignedIn ? "已登录" : "访客"),
                                    tint: isSignedIn ? AppColor.success : AppColor.warning
                                )
                            }

                            Text(isSignedIn ? "查看账号资料" : "点击查看个人信息")
                                .font(AppFont.callout())
                                .foregroundStyle(AppColor.textSecondary)
                        }

                        Spacer(minLength: 8)

                        Image(systemName: "chevron.right")
                            .font(.system(size: 13, weight: .semibold))
                            .foregroundStyle(AppColor.textTertiary)
                    }
                    .padding(AppMetrics.cardPadding)

                    Divider()
                        .overlay(AppColor.separator)

                    HStack(spacing: 0) {
                        profileMetric(title: "账号", value: isSignedIn ? "已登录" : "—")
                        Divider()
                            .frame(height: 30)
                            .overlay(AppColor.separator)
                        profileMetric(title: "手机号", value: "未绑定")
                    }
                    .padding(.horizontal, AppMetrics.cardPadding)
                    .padding(.vertical, 14)
                }
            }
        }
        .buttonStyle(.plain)
        .accessibilityLabel("个人信息")
    }

    private var servicesCard: some View {
        CraneCard(padding: 0) {
            VStack(spacing: 0) {
                NavigationLink {
                    SettingsView()
                } label: {
                    MineEntryRow(icon: "gearshape.fill", title: "设置", tint: AppColor.accent)
                }
                .buttonStyle(.plain)

                entryDivider

                NavigationLink {
                    MinePlaceholderView(
                        title: "帮助中心",
                        message: "帮助内容正在整理中，后续会在这里提供常见问题与使用说明。",
                        systemImage: "questionmark.circle"
                    )
                } label: {
                    MineEntryRow(icon: "questionmark.circle.fill", title: "帮助中心", tint: AppColor.warning)
                }
                .buttonStyle(.plain)

                entryDivider

                NavigationLink {
                    MinePlaceholderView(
                        title: "意见反馈",
                        message: "反馈入口正在接入中，后续可直接提交问题与建议。",
                        systemImage: "envelope"
                    )
                } label: {
                    MineEntryRow(icon: "envelope.fill", title: "意见反馈", tint: AppColor.success)
                }
                .buttonStyle(.plain)

                entryDivider

                NavigationLink {
                    AboutView()
                } label: {
                    MineEntryRow(icon: "info.circle.fill", title: "关于我们", tint: AppColor.secondary)
                }
                .buttonStyle(.plain)
            }
            .padding(.vertical, 5)
        }
    }

    private var entryDivider: some View {
        Divider()
            .overlay(AppColor.separator)
            .padding(.leading, 65)
    }

    private var versionFooter: some View {
        VStack(spacing: 5) {
            Text("CraneStarter \(container.config.versionDescription)")
            Text("© 2026 CraneStarter")
        }
        .font(AppFont.caption())
        .foregroundStyle(AppColor.textTertiary)
        .frame(maxWidth: .infinity)
        .padding(.top, 4)
    }

    private func profileMetric(title: LocalizedStringKey, value: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(title)
                .font(AppFont.caption())
                .foregroundStyle(AppColor.textTertiary)
            Text(value)
                .font(AppFont.callout(size: 15))
                .foregroundStyle(AppColor.textPrimary)
                .lineLimit(1)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 4)
    }
}

private struct MineEntryRow: View {
    let icon: String
    let title: LocalizedStringKey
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
