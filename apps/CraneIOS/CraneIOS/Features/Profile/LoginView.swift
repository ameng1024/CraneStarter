//
//  LoginView.swift
//  CraneStarter
//

import SwiftUI

/// 登录页：账密直接走 /api/v1/auth/login，成功后把 Token 写进 SessionStore。
/// 手机端固定 audience=web，普通用户也能登录（后台的系统账号校验不适用）。
struct LoginView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss

    @State private var account = ""
    @State private var password = ""
    @State private var isSubmitting = false
    @State private var errorMessage: String?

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
        .alert(
            L("登录失败"),
            isPresented: Binding(
                get: { errorMessage != nil },
                set: { if !$0 { errorMessage = nil } }
            )
        ) {
            Button(L("好"), role: .cancel) { errorMessage = nil }
        } message: {
            Text(errorMessage ?? "")
        }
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
                    Task { await container.signOut() }
                }
            }
        }
    }

    private var canSubmit: Bool {
        !account.trimmingCharacters(in: .whitespaces).isEmpty &&
            password.count >= 6
    }

    private func signIn() {
        guard canSubmit, !isSubmitting else { return }
        isSubmitting = true
        errorMessage = nil
        Task {
            do {
                let result = try await container.auth.login(account: account, password: password)
                container.session.signIn(token: result.token)
                // 登录后立刻补一次心跳，不等下一个 30s
                await container.presence.beat()
            } catch {
                errorMessage = error.localizedDescription
            }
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
