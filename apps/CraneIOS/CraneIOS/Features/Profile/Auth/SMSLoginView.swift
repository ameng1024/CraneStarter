import SwiftUI

struct SMSLoginView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss
    @State private var isSubmitting = false
    @State private var errorMessage: String?
    @State var agreed = false
    @State private var phone = ""
    @State private var code = ""
    @State private var codeState = AuthCodeState()

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 12) {
                phoneFields
                if let errorMessage {
                    AuthErrorText(message: errorMessage)
                }
                AuthAgreementRow(isAgreed: $agreed)
                    .disabled(isSubmitting || codeState.isSending)
                PrimaryButton(title: L("登录"), isLoading: isSubmitting, isEnabled: canSubmit) {
                    submit()
                }
            }
            .frame(maxWidth: 460)
            .padding()
            .frame(maxWidth: .infinity)
        }
        .scrollDismissesKeyboard(.interactively)
        .background(Color(uiColor: .systemGroupedBackground))
        .navigationTitle(L("验证码登录"))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar(.hidden, for: .tabBar)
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
            .disabled(codeState.isSending || isSubmitting)
            .keyboardType(.numberPad)
            .textContentType(.telephoneNumber)
            .authFieldStyle()
            .onChange(of: phone) { _, value in
                code = ""
                codeState.debugCode = nil
                errorMessage = nil
                let filtered = String(value.filter(\.isNumber).prefix(11))
                if filtered != value { phone = filtered }
            }

        AuthFieldLabel(title: L("验证码"))
            .padding(.top, 2)
        AuthCodeRow(
            code: $code,
            cooldown: codeState.cooldown,
            isSending: codeState.isSending,
            enabled: agreed && !isSubmitting && AuthValidation.phoneIssue(phone) == nil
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

    private var canSubmit: Bool {
        agreed && !(isSubmitting || codeState.isSending) &&
            AuthValidation.phoneIssue(phone) == nil && AuthValidation.codeIssue(code) == nil
    }

    private func sendCode() {
        guard agreed, !isSubmitting, !codeState.isSending, codeState.cooldown == 0 else { return }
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
        guard canSubmit else { return }
        if let issue = AuthValidation.phoneIssue(phone) ?? AuthValidation.codeIssue(code) {
            errorMessage = issue
            return
        }
        isSubmitting = true
        errorMessage = nil
        Task {
            defer { isSubmitting = false }
            do {
                let session = try await container.auth.loginByPhone(phone: phone, code: code)
                container.session.signIn(token: session.token, displayName: session.displayName)
                dismiss()
                await container.presence.beat()
            } catch {
                errorMessage = error.localizedDescription
            }
        }
    }
}
