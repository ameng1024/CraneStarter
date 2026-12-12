//
//  Rows.swift
//  CraneStarter
//

import SwiftUI

/// 列表行左侧的符号块，统一 34pt / 10pt 连续圆角 / 12% 底色。
/// 和 iOS 设置页的符号块同一套比例，只是把强调色换成了科技蓝。
struct SymbolTile: View {
    let icon: String
    var tint: Color = AppColor.secondary

    var body: some View {
        Image(systemName: icon)
            .font(.system(size: 15, weight: .semibold))
            .foregroundStyle(tint)
            .frame(width: 34, height: 34)
            .background(
                tint.opacity(0.12),
                in: RoundedRectangle(cornerRadius: AppMetrics.tileRadius, style: .continuous)
            )
            .accessibilityHidden(true)
    }
}

struct SettingsRow: View {
    let icon: String
    let title: String
    var subtitle: String?
    var tint: Color = AppColor.secondary
    var showsChevron = false

    var body: some View {
        HStack(spacing: 12) {
            SymbolTile(icon: icon, tint: tint)

            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(AppFont.body(size: 16))
                    .foregroundStyle(AppColor.textPrimary)
                if let subtitle {
                    Text(subtitle)
                        .font(AppFont.footnote(size: 13))
                        .foregroundStyle(AppColor.textSecondary)
                        .lineLimit(3)
                }
            }

            Spacer(minLength: 8)

            if showsChevron {
                Image(systemName: "chevron.right")
                    .font(.system(size: 12, weight: .semibold))
                    .foregroundStyle(AppColor.textTertiary)
                    .accessibilityHidden(true)
            }
        }
        .contentShape(Rectangle())
    }
}

struct InfoRow: View {
    let title: String
    let value: String
    var isMonospaced = false

    @Environment(\.dynamicTypeSize) private var dynamicTypeSize

    var body: some View {
        if dynamicTypeSize.isAccessibilitySize {
            VStack(alignment: .leading, spacing: 4) {
                Text(title)
                    .font(AppFont.callout(size: 15))
                    .foregroundStyle(AppColor.textSecondary)
                Text(value)
                    .font(isMonospaced ? AppFont.monospaced() : AppFont.callout(size: 15))
                    .foregroundStyle(AppColor.textPrimary)
                    .textSelection(.enabled)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        } else {
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                Text(title)
                    .font(AppFont.callout(size: 15))
                    .foregroundStyle(AppColor.textSecondary)
                    .fixedSize(horizontal: true, vertical: false)
                Spacer(minLength: 8)
                Text(value)
                    .font(isMonospaced ? AppFont.monospaced() : AppFont.callout(size: 15))
                    .foregroundStyle(AppColor.textPrimary)
                    .multilineTextAlignment(.trailing)
                    .layoutPriority(1)
                    .textSelection(.enabled)
            }
        }
    }
}

struct StatusPill: View {
    let title: String
    var tint: Color = AppColor.success

    var body: some View {
        Text(title)
            .font(AppFont.caption(size: 11))
            .fontWeight(.medium)
            .foregroundStyle(tint)
            .padding(.horizontal, 9)
            .padding(.vertical, 4)
            .background(tint.opacity(0.12), in: Capsule())
    }
}
