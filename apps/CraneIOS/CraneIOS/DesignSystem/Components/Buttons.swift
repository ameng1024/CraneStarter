//
//  Buttons.swift
//  CraneStarter
//

import SwiftUI

/// 主按钮：50pt 高、12pt 连续圆角、科技蓝实底。
/// 按下时换 Ant 的 blue-7（#0958D9）并轻微缩放，接近 iOS 原生按钮的反馈。
struct PrimaryButton: View {
    let title: String
    var systemImage: String?
    var isLoading = false
    var isEnabled = true
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 8) {
                if isLoading {
                    ProgressView()
                        .controlSize(.small)
                        .tint(AppColor.onAccent)
                } else if let systemImage {
                    Image(systemName: systemImage)
                        .font(.system(size: 15, weight: .semibold))
                }
                Text(title)
                    .font(AppFont.headline(size: 17))
            }
        }
        .buttonStyle(
            PrimaryButtonStyle(isEnabled: isEnabled)
        )
        .disabled(!isEnabled || isLoading)
    }
}

private struct PrimaryButtonStyle: ButtonStyle {
    let isEnabled: Bool

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .multilineTextAlignment(.center)
            .foregroundStyle(isEnabled ? AppColor.onAccent : AppColor.textTertiary)
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
            .frame(maxWidth: .infinity)
            .frame(minHeight: 50)
            .background(
                RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                    .fill(fillColor(isPressed: configuration.isPressed))
            )
            .scaleEffect(configuration.isPressed ? 0.985 : 1)
            .animation(.easeOut(duration: 0.12), value: configuration.isPressed)
    }

    private func fillColor(isPressed: Bool) -> Color {
        guard isEnabled else { return AppColor.fillTertiary }
        return isPressed ? AppColor.accentPressed : AppColor.accentFill
    }
}

/// 次级按钮：无底色，只有文字色；保留 44pt 的最小点击高度。
struct QuietButton: View {
    let title: String
    var isDestructive = false
    let action: () -> Void

    var body: some View {
        Button(role: isDestructive ? .destructive : nil, action: action) {
            Text(title)
                .font(AppFont.callout(size: 16))
                .foregroundStyle(isDestructive ? AppColor.danger : AppColor.accentText)
                .padding(.vertical, 8)
                .frame(maxWidth: .infinity)
                .frame(minHeight: AppMetrics.minTapHeight)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }
}

#Preview {
    VStack(spacing: 16) {
        PrimaryButton(title: "主按钮", systemImage: "arrow.right", action: {})
        PrimaryButton(title: "不可用", isEnabled: false, action: {})
        QuietButton(title: "次级按钮", action: {})
    }
    .padding()
    .background(BrandBackground())
}
