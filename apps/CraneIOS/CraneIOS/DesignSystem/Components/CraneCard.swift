//
//  CraneCard.swift
//  CraneStarter
//

import SwiftUI

struct CraneCard<Content: View>: View {
    private let padding: CGFloat
    private let content: Content

    init(padding: CGFloat = AppMetrics.cardPadding, @ViewBuilder content: () -> Content) {
        self.padding = padding
        self.content = content()
    }

    var body: some View {
        content
            .padding(padding)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(
                RoundedRectangle(cornerRadius: AppMetrics.cardRadius, style: .continuous)
                    .fill(AppColor.surface)
            )
            .overlay(
                RoundedRectangle(cornerRadius: AppMetrics.cardRadius, style: .continuous)
                    .strokeBorder(AppColor.separator.opacity(0.7), lineWidth: 0.5)
            )
    }
}

struct SectionHeader: View {
    let title: LocalizedStringKey

    var body: some View {
        Text(title)
            .font(AppFont.caption())
            .foregroundStyle(AppColor.textTertiary)
            .textCase(.uppercase)
            .tracking(0.8)
            .padding(.horizontal, 4)
    }
}
