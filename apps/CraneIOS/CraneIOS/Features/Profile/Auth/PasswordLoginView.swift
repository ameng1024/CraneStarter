import SwiftUI

struct PasswordLoginView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss
    @State private var isSubmitting = false
    @State private var errorMessage: String?
    @State var agreed = false
    @State private var account = ""
    @State private var password = ""
    @State private var webSheet: WebSheetItem?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 12) {
                passwordFields
                if let errorMessage {
                    AuthErrorText(message: errorMessage)
                }
                AuthAgreementRow(isAgreed: $agreed)
                    .disabled(isSubmitting)
                PrimaryButton(title: L("登录"), isLoading: isSubmitting, isEnabled: canSubmit) {
                    submit()
                }
                linksRow
            }
            .frame(maxWidth: 460)
            .padding()
            .frame(maxWidth: .infinity)
        }
        .scrollDismissesKeyboard(.interactively)
        .background(Color(uiColor: .systemGroupedBackground))
        .navigationTitle(L("密码登录"))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar(.hidden, for: .tabBar)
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
            prompt: Text(L("密码")).foregroundColor(AppColor.textSecondary)
        )
            .accessibilityIdentifier("login.password")
            .textContentType(.password)
            .authFieldStyle()
    }

    private var linksRow: some View {
        HStack(spacing: 16) {
            Button(L("忘记密码")) {
                webSheet = WebSheetItem(title: L("找回密码"), url: WebLinks.forgotPasswordURL)
            }
            .frame(minHeight: 44)
            Spacer(minLength: 0)
            Button(L("注册新账号")) {
                webSheet = WebSheetItem(title: L("注册新账号"), url: WebLinks.registerURL)
            }
            .frame(minHeight: 44)
        }
        .buttonStyle(.plain)
        .font(.subheadline)
        .foregroundStyle(.blue)
        .sheet(item: $webSheet) { WebSheet(item: $0) }
    }

    private var canSubmit: Bool {
        agreed && !(isSubmitting) &&
            !account.trimmingCharacters(in: .whitespaces).isEmpty && password.count >= 6
    }

    private func submit() {
        guard canSubmit else { return }
        if let issue = AuthValidation.accountIssue(account) ?? AuthValidation.loginPasswordIssue(password) {
            errorMessage = issue
            return
        }
        isSubmitting = true
        errorMessage = nil
        Task {
            defer { isSubmitting = false }
            do {
                let session = try await container.auth.login(account: account, password: password)
                container.session.signIn(token: session.token, displayName: session.displayName)
                dismiss()
                await container.presence.beat()
            } catch {
                errorMessage = error.localizedDescription
            }
        }
    }
}
