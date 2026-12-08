//
//  MinePlaceholderView.swift
//  CraneStarter
//

import SwiftUI

/// 「我的」里尚未接入内容的跳转页。
struct MinePlaceholderView: View {
    let title: String
    let message: String
    let systemImage: String

    var body: some View {
        VStack(spacing: 14) {
            Image(systemName: systemImage)
                .font(.system(size: 30, weight: .light))
                .foregroundStyle(AppColor.textTertiary)
                .frame(width: 64, height: 64)
                .background(AppColor.surfaceMuted, in: Circle())

            Text(title)
                .font(AppFont.headline())
                .foregroundStyle(AppColor.textPrimary)

            Text(message)
                .font(AppFont.callout())
                .foregroundStyle(AppColor.textSecondary)
                .multilineTextAlignment(.center)
                .frame(maxWidth: 280)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .padding(AppMetrics.screenPadding)
        .background(BrandBackground())
        .navigationTitle(title)
        .navigationBarTitleDisplayMode(.inline)
    }
}

#Preview {
    NavigationStack {
        MinePlaceholderView(
            title: "帮助中心",
            message: "帮助内容正在整理中，后续会在这里提供常见问题与使用说明。",
            systemImage: "questionmark.circle"
        )
    }
}
