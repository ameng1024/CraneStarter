//
//  AuthFields.swift
//  CraneStarter
//

import SwiftUI

/// 验证码发送状态：冷却倒计时、发送中、本地调试码。
/// 登录 / 注册 / 找回密码三页共用，避免各写一份计时器。
@MainActor
@Observable
final class AuthCodeState {
    var cooldown = 0
    var isSending = false
    var debugCode: String?

    private var ticker: Task<Void, Never>?

    func apply(_ ticket: CodeTicket, fallbackCooldown: Int = 60) {
        debugCode = ticket.debugCode
        cooldown = max(ticket.cooldown ?? fallbackCooldown, 1)
        ticker?.cancel()
        ticker = Task { @MainActor [weak self] in
            while let self, self.cooldown > 0 {
                try? await Task.sleep(for: .seconds(1))
                if Task.isCancelled { return }
                self.cooldown -= 1
            }
        }
    }

    func reset() {
        ticker?.cancel()
        cooldown = 0
        isSending = false
    }
}

/// 输入框上方的小标题。
struct AuthFieldLabel: View {
    let title: String

    var body: some View {
        Text(title)
            .font(AppFont.footnote(size: 13))
            .foregroundStyle(AppColor.textSecondary)
    }
}

/// 输入框统一外观：圆角、浅底、最小 48 高，随动态字体一起长高。
extension View {
    func authFieldStyle() -> some View {
        font(AppFont.body(size: 15))
            .padding(.horizontal, 14)
            .padding(.vertical, 12)
            .frame(minHeight: 48)
            .background(
                RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                    .fill(AppColor.surfaceMuted)
            )
    }
}

/// 红色错误提示，出错时贴在按钮上方。
struct AuthErrorText: View {
    let message: String

    var body: some View {
        HStack(alignment: .top, spacing: 6) {
            Image(systemName: "exclamationmark.circle.fill")
                .font(.system(size: 12, weight: .semibold))
            Text(message)
                .fixedSize(horizontal: false, vertical: true)
        }
        .font(AppFont.caption(size: 12))
        .foregroundStyle(AppColor.danger)
    }
}

/// 中性提示：例如本地没配短信通道时，验证码会被回显并自动填入。
struct AuthNoticeText: View {
    let message: String

    var body: some View {
        HStack(alignment: .top, spacing: 6) {
            Image(systemName: "info.circle.fill")
                .font(.system(size: 12, weight: .semibold))
            Text(message)
                .fixedSize(horizontal: false, vertical: true)
        }
        .font(AppFont.caption(size: 12))
        .foregroundStyle(AppColor.secondary)
    }
}

/// 验证码输入 + 发送按钮，冷却期间只显示倒计时。
struct AuthCodeRow: View {
    @Binding var code: String
    let cooldown: Int
    let isSending: Bool
    let onSend: () -> Void

    @Environment(\.dynamicTypeSize) private var dynamicTypeSize

    private var canSend: Bool { cooldown == 0 && !isSending }

    private var buttonTitle: String {
        if cooldown > 0 { return L("重新获取") + " \(cooldown)s" }
        return isSending ? L("发送中") : L("获取验证码")
    }

    var body: some View {
        Group {
            if dynamicTypeSize.isAccessibilitySize {
                VStack(alignment: .leading, spacing: 10) {
                    codeField
                    sendButton
                        .frame(maxWidth: .infinity)
                }
            } else {
                HStack(spacing: 10) {
                    codeField
                    sendButton
                }
            }
        }
    }

    private var codeField: some View {
        TextField(
            "",
            text: $code,
            prompt: Text(L("6 位验证码")).foregroundColor(AppColor.textSecondary)
        )
            .keyboardType(.numberPad)
            .textContentType(.oneTimeCode)
            .authFieldStyle()
    }

    private var sendButton: some View {
        Button(action: onSend) {
            Text(buttonTitle)
                .font(AppFont.callout())
                .multilineTextAlignment(.center)
                .foregroundStyle(canSend ? AppColor.accentText : AppColor.textTertiary)
                .padding(.horizontal, 10)
                .padding(.vertical, 8)
                .frame(minWidth: 104, minHeight: 44)
                .background(
                    RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                        .stroke(canSend ? AppColor.accent.opacity(0.5) : AppColor.separator, lineWidth: 1)
                )
        }
        .buttonStyle(.plain)
        .disabled(!canSend)
    }
}

/// 协议勾选行：方框 + 可点的《用户协议》《隐私政策》。登录前必须勾选。
/// 默认不勾选，没勾就不发请求。
struct AuthAgreementRow: View {
    @Binding var isAgreed: Bool
    @State private var legalSheet: WebSheetItem?
    @State private var termsTapped = false

    private func legalURL(_ slug: String) -> URL? {
        guard let document = WebLinks.legalDocuments.first(where: { $0.slug == slug }) else { return nil }
        return WebLinks.legalURL(document)
    }

    var body: some View {
        HStack(alignment: .center, spacing: 8) {
            Button {
                isAgreed.toggle()
            } label: {
                Image(systemName: isAgreed ? "checkmark.square.fill" : "square")
                    .font(.system(size: 18, weight: .regular))
                    .foregroundStyle(isAgreed ? AppColor.accent : AppColor.textTertiary)
                    .frame(width: 22, height: 22, alignment: .center)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("auth.agreement")
            .accessibilityLabel(L("同意用户协议与隐私政策"))
            .accessibilityValue(isAgreed ? L("已勾选") : L("未勾选"))

            agreementText
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .sheet(item: $legalSheet) { WebSheet(item: $0) }
    }

    private func openLegal(_ slug: String) {
        guard let document = WebLinks.legalDocuments.first(where: { $0.slug == slug }),
              let url = WebLinks.legalURL(document) else { return }
        legalSheet = WebSheetItem(title: document.title, url: url)
    }

    /// 协议正文用独立按钮打开链接：AttributedString 的 link 和卡片里的 Link 都出现过点不动。
    private var agreementText: some View {
        HStack(spacing: 0) {
            Text(L("我已阅读并同意"))
            Button(L("《用户协议》")) {
                termsTapped = true
                openLegal("user-agreement")
            }
            .accessibilityValue(termsTapped ? "1" : "0")
            Text(L("和"))
            Button(L("《隐私政策》")) { openLegal("privacy-policy") }
        }
        .font(AppFont.caption(size: 12))
        .foregroundStyle(AppColor.textSecondary)
        .tint(AppColor.accentText)
        .lineLimit(2)
    }
}
