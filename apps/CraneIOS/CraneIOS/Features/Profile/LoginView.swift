//
//  LoginView.swift
//  CraneStarter
//

import SwiftUI

/// 登录页：密码登录走 `/auth/login`，手机号验证码登录走 `/auth/phone/code` + `/auth/phone/login`。
/// 手机端固定 audience=web，普通用户也能登录（后台的系统账号校验不适用）。
struct LoginView: View {
    @Environment(AppContainer.self) private var container

    @State private var mode: LoginMode = .password
    @State private var account = ""
    @State private var password = ""
    @State private var phone = ""
    @State private var code = ""
    @State private var isSubmitting = false
    @State private var errorMessage: String?
    @State private var codeState = AuthCodeState()
    @State private var agreed = false
    @State private var showsAgreementPrompt = false
    @State private var webSheet: WebSheetItem?

    private enum LoginMode: String, CaseIterable, Identifiable {
        case password
        case phone

        var id: String { rawValue }

        var title: String {
            switch self {
            case .password: L("密码登录")
            case .phone: L("验证码登录")
            }
        }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                if container.session.isSignedIn {
                    signedInCard
                } else {
                    modePicker
                    formCard
                    linksRow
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
        .alert(L("请先勾选协议"), isPresented: $showsAgreementPrompt) {
            Button(L("同意并继续")) {
                agreed = true
                submit()
            }
            Button(L("取消"), role: .cancel) {}
        } message: {
            Text(L("登录前需要勾选并同意《用户协议》与《隐私政策》。"))
        }
    }

    private var modePicker: some View {
        Picker(L("登录方式"), selection: $mode) {
            ForEach(LoginMode.allCases) { item in
                Text(item.title).tag(item)
            }
        }
        .pickerStyle(.segmented)
        .onChange(of: mode) { _, _ in
            errorMessage = nil
            codeState.reset()
            code = ""
        }
    }

    private var formCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 14) {
                if mode == .password {
                    passwordFields
                } else {
                    phoneFields
                }

                if let errorMessage {
                    AuthErrorText(message: errorMessage)
                }

                AuthAgreementRow(isAgreed: $agreed)

                PrimaryButton(
                    title: mode == .phone ? L("验证码登录") : L("登录"),
                    isLoading: isSubmitting,
                    isEnabled: canSubmit
                ) {
                    submit()
                }
                .padding(.top, 4)
            }
        }
    }

    @ViewBuilder
    private var passwordFields: some View {
        AuthFieldLabel(title: L("账号"))
        TextField(
            "",
            text: $account,
            prompt: Text(L("手机号或邮箱")).foregroundColor(AppColor.textSecondary)
        )
            .accessibilityIdentifier("login.account")
            .textContentType(.username)
            .textInputAutocapitalization(.never)
            .autocorrectionDisabled()
            .authFieldStyle()

        AuthFieldLabel(title: L("密码"))
            .padding(.top, 2)
        SecureField(
            "",
            text: $password,
            prompt: Text(L("至少 6 位")).foregroundColor(AppColor.textSecondary)
        )
            .accessibilityIdentifier("login.password")
            .textContentType(.password)
            .authFieldStyle()
    }

    @ViewBuilder
    private var phoneFields: some View {
        AuthFieldLabel(title: L("手机号"))
        TextField(
            "",
            text: $phone,
            prompt: Text(L("11 位手机号")).foregroundColor(AppColor.textSecondary)
        )
            .accessibilityIdentifier("login.phone")
            .keyboardType(.numberPad)
            .textContentType(.telephoneNumber)
            .authFieldStyle()
            .onChange(of: phone) { _, value in
                let filtered = String(value.filter(\.isNumber).prefix(11))
                if filtered != value { phone = filtered }
            }

        AuthFieldLabel(title: L("验证码"))
            .padding(.top, 2)
        AuthCodeRow(
            code: $code,
            cooldown: codeState.cooldown,
            isSending: codeState.isSending
        ) {
            sendCode()
        }
        .onChange(of: code) { _, value in
            let filtered = String(value.filter(\.isNumber).prefix(6))
            if filtered != value { code = filtered }
        }

        if codeState.debugCode != nil {
            AuthNoticeText(message: L("测试环境验证码已自动填入"))
        }
    }

    private var linksRow: some View {
        HStack(spacing: 16) {
            Button(L("忘记密码")) {
                webSheet = WebSheetItem(title: L("找回密码"), url: WebLinks.forgotPasswordURL)
            }
            Spacer(minLength: 0)
            Button(L("注册新账号")) {
                webSheet = WebSheetItem(title: L("注册新账号"), url: WebLinks.registerURL)
            }
        }
        .buttonStyle(.plain)
        .font(AppFont.callout())
        .foregroundStyle(AppColor.accentText)
        .sheet(item: $webSheet) { WebSheet(item: $0) }
    }

    private var signedInCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 14) {
                HStack(spacing: 10) {
                    Text(container.session.displayName ?? L("当前账号"))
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
        switch mode {
        case .password:
            !account.trimmingCharacters(in: .whitespaces).isEmpty && password.count >= 6
        case .phone:
            AuthValidation.phoneIssue(phone) == nil && AuthValidation.codeIssue(code) == nil
        }
    }

    private func sendCode() {
        if let issue = AuthValidation.phoneIssue(phone) {
            errorMessage = issue
            return
        }
        errorMessage = nil
        codeState.isSending = true
        Task {
            do {
                let ticket = try await container.auth.sendPhoneCode(phone: phone)
                codeState.apply(ticket)
                if let debug = ticket.debugCode {
                    code = debug
                }
            } catch {
                errorMessage = error.localizedDescription
            }
            codeState.isSending = false
        }
    }

    private func submit() {
        guard canSubmit, !isSubmitting else { return }

        guard agreed else {
            showsAgreementPrompt = true
            return
        }

        let issue = mode == .password
            ? (AuthValidation.accountIssue(account) ?? AuthValidation.loginPasswordIssue(password))
            : (AuthValidation.phoneIssue(phone) ?? AuthValidation.codeIssue(code))
        if let issue {
            errorMessage = issue
            return
        }

        isSubmitting = true
        errorMessage = nil

        Task {
            do {
                let session: AuthSession
                switch mode {
                case .password:
                    session = try await container.auth.login(account: account, password: password)
                case .phone:
                    session = try await container.auth.loginByPhone(phone: phone, code: code)
                }
                container.session.signIn(token: session.token, displayName: session.displayName)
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
