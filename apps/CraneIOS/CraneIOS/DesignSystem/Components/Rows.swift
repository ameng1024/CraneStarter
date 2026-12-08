//
//  Rows.swift
//  CraneStarter
//

import SwiftUI

struct SettingsRow: View {
    let icon: String
    let title: LocalizedStringKey
    var subtitle: String?
    var tint: Color = AppColor.secondary
    var showsChevron = false

    var body: some View {
        HStack(spacing: 12) {
            Image(systemName: icon)
                .font(.system(size: 15, weight: .semibold))
                .foregroundStyle(tint)
                .frame(width: 34, height: 34)
                .background(tint.opacity(0.12), in: RoundedRectangle(cornerRadius: 10, style: .continuous))

            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(AppFont.body())
                    .foregroundStyle(AppColor.textPrimary)
                if let subtitle {
                    Text(subtitle)
                        .font(AppFont.caption())
                        .foregroundStyle(AppColor.textTertiary)
                }
            }

            Spacer(minLength: 8)

            if showsChevron {
                Image(systemName: "chevron.right")
                    .font(.system(size: 12, weight: .semibold))
                    .foregroundStyle(AppColor.textTertiary)
            }
        }
        .contentShape(Rectangle())
    }
}

struct InfoRow: View {
    let title: LocalizedStringKey
    let value: String
    var isMonospaced = false

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            Text(title)
                .font(AppFont.callout(size: 15))
                .foregroundStyle(AppColor.textSecondary)
            Spacer(minLength: 8)
            Text(value)
                .font(isMonospaced ? AppFont.monospaced() : AppFont.callout(size: 15))
                .foregroundStyle(AppColor.textPrimary)
                .multilineTextAlignment(.trailing)
                .lineLimit(2)
                .layoutPriority(1)
                .textSelection(.enabled)
        }
    }
}

struct StatusPill: View {
    let title: LocalizedStringKey
    var tint: Color = AppColor.success

    var body: some View {
        Text(title)
            .font(AppFont.caption(size: 11))
            .foregroundStyle(tint)
            .padding(.horizontal, 9)
            .padding(.vertical, 4)
            .background(tint.opacity(0.12), in: Capsule())
    }
}
