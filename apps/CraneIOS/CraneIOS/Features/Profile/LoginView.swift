//
//  LoginView.swift
//  CraneStarter
//

import SwiftUI

/// 登录示例：账号密码走本地校验，成功后把 token 写进 SessionStore。
/// 换成真实接口时，只把 `signIn()` 里的赋值换成 network 调用。
struct LoginView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss

    @State private var account = ""
    @State private var password = ""
    @State private var isSubmitting = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                if container.session.isSignedIn {
                    signedInCard
                } else {
                    formCard
                    Text(L("登录即表示同意《用户协议》与《隐私政策》"))
                        .font(AppFont.caption(size: 11))
                        .foregroundStyle(AppColor.textTertiary)
                        .multilineTextAlignment(.center)
                        .frame(maxWidth: .infinity)
                }
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 16)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("登录"))
        .navigationBarTitleDisplayMode(.inline)
    }

    private var formCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 14) {
                Text(L("账号"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)

                TextField(L("手机号或邮箱"), text: $account)
                    .accessibilityIdentifier("login.account")
                    .textContentType(.username)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .font(AppFont.body(size: 15))
                    .padding(.horizontal, 14)
                    .frame(height: 48)
                    .background(
                        RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                            .fill(AppColor.surfaceMuted)
                    )

                Text(L("密码"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .padding(.top, 2)

                SecureField(L("至少 6 位"), text: $password)
                    .accessibilityIdentifier("login.password")
                    .textContentType(.password)
                    .font(AppFont.body(size: 15))
                    .padding(.horizontal, 14)
                    .frame(height: 48)
                    .background(
                        RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                            .fill(AppColor.surfaceMuted)
                    )

                PrimaryButton(
                    title: L("登录"),
                    isLoading: isSubmitting,
                    isEnabled: canSubmit
                ) {
                    signIn()
                }
                .padding(.top, 4)
            }
        }
    }

    private var signedInCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 14) {
                HStack(spacing: 10) {
                    Text(L("CraneStarter 用户"))
                        .font(AppFont.headline(size: 19))
                        .foregroundStyle(AppColor.textPrimary)
                    StatusPill(title: L("已登录"), tint: AppColor.success)
                }

                Text(L("当前账号已登录，可直接退出"))
                    .font(AppFont.callout())
                    .foregroundStyle(AppColor.textSecondary)

                Divider().overlay(AppColor.separator)

                InfoRow(
                    title: "Token",
                    value: container.session.token.map { String($0.prefix(12)) + "…" } ?? "—",
                    isMonospaced: true
                )

                QuietButton(title: L("退出登录"), isDestructive: true) {
                    container.session.signOut()
                }
            }
        }
    }

    private var canSubmit: Bool {
        !account.trimmingCharacters(in: .whitespaces).isEmpty &&
            password.count >= 6
    }

    private func signIn() {
        isSubmitting = true
        Task {
            try? await Task.sleep(for: .milliseconds(500))
            container.session.signIn(token: "demo-\(UUID().uuidString)")
            isSubmitting = false
        }
    }
}

#Preview {
    NavigationStack {
        LoginView()
            .environment(AppContainer())
    }
}
