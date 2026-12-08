//
//  ProfileDetailView.swift
//  CraneStarter
//

import SwiftUI

/// 个人信息详情。账号体系接入前只展示占位资料。
struct ProfileDetailView: View {
    @Environment(AppContainer.self) private var container

    private var isSignedIn: Bool {
        container.session.isSignedIn
    }

    var body: some View {
        ScrollView {
            VStack(spacing: 20) {
                VStack(spacing: 12) {
                    BrandMarkAvatar(size: 88, cornerRadius: 24, showsShadow: true)
                        .padding(.top, 20)

                    Text(isSignedIn ? "CraneStarter 用户" : "未登录")
                        .font(AppFont.title(size: 24))
                        .foregroundStyle(AppColor.textPrimary)

                    Text(isSignedIn ? "账号资料已同步" : "登录后可同步头像、昵称和账号信息")
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)
                }

                CraneCard {
                    VStack(spacing: 13) {
                        InfoRow(title: "账号", value: isSignedIn ? "已登录" : "—")
                        Divider().overlay(AppColor.separator)
                        InfoRow(title: "用户 ID", value: "—")
                        Divider().overlay(AppColor.separator)
                        InfoRow(title: "手机号", value: "未绑定")
                        Divider().overlay(AppColor.separator)
                        InfoRow(title: "邮箱", value: "未绑定")
                    }
                }

                Text("账号体系接入后，这里会显示真实资料并提供编辑入口。")
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 16)
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.bottom, 32)
        }
        .background(BrandBackground())
        .navigationTitle("个人信息")
        .navigationBarTitleDisplayMode(.inline)
    }
}

#Preview {
    NavigationStack {
        ProfileDetailView()
            .environment(AppContainer())
    }
}
