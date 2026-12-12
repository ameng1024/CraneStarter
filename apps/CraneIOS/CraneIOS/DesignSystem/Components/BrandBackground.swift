//
//  BrandBackground.swift
//  CraneStarter
//

import SwiftUI

/// 所有页面共用的背景：Apple 分组列表底色 + 顶部一层很淡的科技蓝，
/// 只在视觉上提一下品牌色，不抢内容。
struct BrandBackground: View {
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        ZStack {
            AppColor.background

            LinearGradient(
                colors: [
                    AppColor.accentSoft.opacity(colorScheme == .dark ? 0.85 : 0.7),
                    .clear,
                ],
                startPoint: .top,
                endPoint: .center
            )

            RadialGradient(
                colors: [AppColor.accentSoft.opacity(colorScheme == .dark ? 0.6 : 0.8), .clear],
                center: .topTrailing,
                startRadius: 0,
                endRadius: 420
            )
        }
        .ignoresSafeArea()
    }
}

#Preview {
    BrandBackground()
}
