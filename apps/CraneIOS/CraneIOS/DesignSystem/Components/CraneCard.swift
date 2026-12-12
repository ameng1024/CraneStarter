//
//  CraneCard.swift
//  CraneStarter
//

import SwiftUI

/// 卡片按 Apple 的分组列表容器来做：白色面 + 16pt 连续圆角，不加描边。
/// 浅色分组底与白色卡片、深色纯黑底与 #1C1C1E 卡片本身就有层次，描边只会显得脏。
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
    }
}

/// 分组标题：对齐 iOS 的 Grouped 表头（13pt、次级灰、大写、字距略松）。
struct SectionHeader: View {
    let title: String

    var body: some View {
        Text(title)
            .font(AppFont.footnote(size: 13))
            .foregroundStyle(AppColor.textSecondary)
            .textCase(.uppercase)
            .tracking(0.6)
            .padding(.horizontal, 4)
    }
}
