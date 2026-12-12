import SwiftUI
import AuthenticationServices

private nonisolated struct SocialResult: Decodable, Sendable {
    let ticket: String?
    let session: AuthSession?

    enum CodingKeys: CodingKey { case bindRequired, ticket }
    init(from decoder: Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        let bind = try values.decode(Bool.self, forKey: .bindRequired)
        ticket = bind ? try values.decode(String.self, forKey: .ticket) : nil
        session = bind ? nil : try AuthSession(from: decoder)
    }
}

struct SocialLoginView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.colorScheme) private var scheme
    let agreed: Bool
    @Binding var submitting: Bool
    @State private var sdk = SocialSDK()
    @State private var failure: String?
    @State private var binding: BindRequest?

    private struct BindRequest: Identifiable {
        let id = UUID()
        let ticket: String
    }

    var body: some View {
        VStack(spacing: 14) {
            NavigationLink {
                SMSLoginView(agreed: agreed)
            } label: {
                Text(L("验证码登录"))
                    .font(.headline)
                    .frame(maxWidth: .infinity, minHeight: 52)
                    .foregroundStyle(.white)
                    .background(Color.blue, in: RoundedRectangle(cornerRadius: 12))
            }
            .buttonStyle(.plain)
            SignInWithAppleButton(.signIn) { _ in
                failure = nil
            } onCompletion: { result in
                do {
                    let auth = try result.get()
                    guard let credential = auth.credential as? ASAuthorizationAppleIDCredential,
                          let data = credential.authorizationCode,
                          let code = String(data: data, encoding: .utf8) else {
                        failure = L("授权失败，请重试"); return
                    }
                    exchange(["provider": "apple", "code": code])
                } catch {
                    if (error as? ASAuthorizationError)?.code != .canceled {
                        failure = error.localizedDescription
                    }
                }
            }
            .signInWithAppleButtonStyle(scheme == .dark ? .white : .black)
            .frame(height: 52)
            .clipShape(RoundedRectangle(cornerRadius: 12))
            .disabled(!agreed)
            HStack {
                Rectangle().fill(.separator).frame(height: 1)
                Text(L("其他登录方式")).font(.footnote).foregroundStyle(.secondary).fixedSize()
                Rectangle().fill(.separator).frame(height: 1)
            }
            .padding(.top, 30)
            HStack(alignment: .top, spacing: 8) {
                provider("wechat", L("微信登录"))
                provider("qq", L("QQ 登录"))
                NavigationLink {
                    PasswordLoginView(agreed: agreed)
                } label: {
                    methodLabel(L("密码登录"), tint: .indigo) {
                        Image(systemName: "key.fill")
                            .font(.title2)
                            .foregroundStyle(.indigo)
                    }
                }
                .buttonStyle(.plain)
            }
            .padding(.top, 6)
            if submitting { ProgressView() }
            if let failure { AuthErrorText(message: failure) }
        }
        .disabled(submitting)
        .onOpenURL { sdk.open($0) }
        .onContinueUserActivity(NSUserActivityTypeBrowsingWeb) { sdk.universal($0) }
        .onDisappear { sdk.finish() }
        .sheet(item: $binding) { request in
            BindPhoneView(ticket: request.ticket)
        }
    }

    private func provider(_ channel: String, _ title: String) -> some View {
        let tint: Color = channel == "wechat" ? .green : .blue
        return Button {
            failure = nil
            submitting = true
            sdk.start(channel) { payload, error in
                submitting = false
                failure = error
                if let payload { exchange(payload) }
            }
        } label: {
            methodLabel(title, tint: tint) {
                Image("login_" + channel).resizable().scaledToFit().frame(width: 32, height: 32)
            }
        }
        .buttonStyle(.plain)
        .disabled(!agreed)
    }

    private func methodLabel<Icon: View>(_ title: String, tint: Color, @ViewBuilder icon: () -> Icon) -> some View {
        VStack(spacing: 8) {
            icon()
                .frame(width: 56, height: 56)
                .background(tint.opacity(0.09), in: Circle())
                .overlay(Circle().strokeBorder(tint.opacity(0.32)))
            Text(title).font(.footnote).foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity)
        .contentShape(Rectangle())
    }

    private func exchange(_ payload: [String: String]) {
        guard agreed, !submitting else { return }
        submitting = true
        Task {
            defer { submitting = false }
            do {
                let result: SocialResult = try await container.api.send(
                    .post("/api/v1/auth/oauth/login", body: payload))
                if let ticket = result.ticket {
                    binding = BindRequest(ticket: ticket)
                } else if let session = result.session {
                    container.session.signIn(token: session.token, displayName: session.displayName)
                    await container.presence.beat()
                }
            } catch { failure = error.localizedDescription }
        }
    }
}

private struct BindPhoneView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss
    let ticket: String
    @State private var phone = ""
    @State private var code = ""
    @State private var state = AuthCodeState()
    @State private var busy = false
    @State private var failure: String?

    var body: some View {
        NavigationStack {
            VStack(spacing: 16) {
                TextField(L("11 位手机号"), text: $phone)
                    .keyboardType(.numberPad).textContentType(.telephoneNumber)
                    .authFieldStyle()
                    .onChange(of: phone) { _, _ in code = "" }
                AuthCodeRow(code: $code, cooldown: state.cooldown, isSending: state.isSending,
                            enabled: AuthValidation.phoneIssue(phone) == nil) {
                    request(sendCode: true)
                }
                if let failure { AuthErrorText(message: failure) }
                Button(L("绑定并登录")) { request(sendCode: false) }
                    .buttonStyle(.borderedProminent)
                    .disabled(AuthValidation.phoneIssue(phone) != nil || AuthValidation.codeIssue(code) != nil)
                Spacer()
            }
            .padding()
            .background(Color(uiColor: .systemGroupedBackground))
            .disabled(busy)
            .navigationTitle(L("绑定手机号"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { Button(L("取消")) { dismiss() }.disabled(busy) }
            .interactiveDismissDisabled(busy)
        }
    }

    private func request(sendCode: Bool) {
        guard !busy else { return }
        failure = nil
        busy = true
        state.isSending = sendCode
        Task {
            defer { busy = false; state.isSending = false }
            do {
                if sendCode {
                    let response: CodeTicket = try await container.api.send(
                        .post("/api/v1/auth/oauth/phone/code", body: ["ticket": ticket, "phone": phone]))
                    state.apply(response)
                    code = response.debugCode ?? ""
                } else {
                    struct Body: Encodable { let ticket, phone, code: String; let agree = true }
                    let body = Body(ticket: ticket, phone: phone, code: code)
                    let session: AuthSession = try await container.api.send(
                        .post("/api/v1/auth/oauth/bind", body: body))
                    dismiss()
                    container.session.signIn(token: session.token, displayName: session.displayName)
                    await container.presence.beat()
                }
            } catch { failure = error.localizedDescription }
        }
    }
}
