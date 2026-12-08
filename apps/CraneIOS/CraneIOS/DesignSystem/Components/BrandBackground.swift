//
//  BrandBackground.swift
//  CraneStarter
//

import SwiftUI

/// 所有页面共用的背景：宣纸底色 + 右上角一层淡淡的远山青。
struct BrandBackground: View {
    var body: some View {
        ZStack {
            AppColor.background
            RadialGradient(
                colors: [AppColor.secondarySoft.opacity(0.65), .clear],
                center: .topTrailing,
                startRadius: 10,
                endRadius: 360
            )
        }
        .ignoresSafeArea()
    }
}
