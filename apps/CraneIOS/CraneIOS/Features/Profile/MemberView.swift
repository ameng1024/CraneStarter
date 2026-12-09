//
//  MemberView.swift
//  CraneStarter
//

import SwiftUI

/// 需要登录才能进的示例页。入口在能力页的「导航」章，未登录时会被改道到登录页，
/// 登录完成后回到能力页再点一次即可进来——和安卓端的路由拦截是同一套行为。
struct MemberView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                CraneCard {
                    VStack(alignment: .leading, spacing: 14) {
                        HStack(spacing: 10) {
                            Image(systemName: "lock.open")
                                .font(.system(size: 15, weight: .medium))
                                .foregroundStyle(AppColor.success)
                                .frame(width: 34, height: 34)
                                .background(
                                    AppColor.success.opacity(0.12),
                                    in: RoundedRectangle(cornerRadius: 10, style: .continuous)
                                )
                            Text(L("会员专区"))
                                .font(AppFont.headline(size: 18))
                                .foregroundStyle(AppColor.textPrimary)
                            Spacer(minLength: 8)
                            StatusPill(title: L("已登录"), tint: AppColor.success)
                        }

                        Text(L("这一页只有带 Token 的用户能进。拦截发生在跳转前，不是进页后再弹回。"))
                            .font(AppFont.body(size: 15))
                            .foregroundStyle(AppColor.textSecondary)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }

                CraneCard {
                    VStack(alignment: .leading, spacing: 13) {
                        Text(L("当前会话"))
                            .font(AppFont.headline())
                            .foregroundStyle(AppColor.textPrimary)

                        InfoRow(
                            title: "Token",
                            value: container.session.token.map { String($0.prefix(16)) + "…" } ?? "—",
                            isMonospaced: true
                        )
                        Divider().overlay(AppColor.separator)
                        InfoRow(
                            title: L("存储位置"),
                            value: "Keychain",
                            isMonospaced: true
                        )
                    }
                }

                QuietButton(title: L("退出登录"), isDestructive: true) {
                    Task { await container.signOut() }
                    dismiss()
                }
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 16)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("会员示例"))
        .navigationBarTitleDisplayMode(.inline)
    }
}

#Preview {
    NavigationStack {
        MemberView()
            .environment(AppContainer())
    }
}
