//
//  BrandMarkAvatar.swift
//  CraneStarter
//

import SwiftUI

/// 品牌 Logo 头像。
///
/// 圆角默认按 Apple 应用图标的 squircle 比例（约 22.37%）换算，
/// 64pt 得到 14pt，和桌面上的系统图标是同一个观感；需要别的比例时仍可显式传 cornerRadius。
struct BrandMarkAvatar: View {
    let size: CGFloat
    var cornerRadius: CGFloat? = nil
    var showsBorder = false
    var showsShadow = false

    private var radius: CGFloat {
        cornerRadius ?? (size * 0.2237)
    }

    var body: some View {
        Image("BrandMarkFilled")
            .resizable()
            .scaledToFill()
            .frame(width: size, height: size)
            .clipShape(RoundedRectangle(cornerRadius: radius, style: .continuous))
            .overlay {
                if showsBorder {
                    RoundedRectangle(cornerRadius: radius, style: .continuous)
                        .strokeBorder(AppColor.border, lineWidth: 0.5)
                }
            }
            .shadow(
                color: showsShadow ? Color.black.opacity(0.12) : .clear,
                radius: showsShadow ? 10 : 0,
                x: 0,
                y: showsShadow ? 3 : 0
            )
            .accessibilityHidden(true)
    }
}

#Preview {
    HStack(spacing: 20) {
        BrandMarkAvatar(size: 64, showsShadow: true)
        BrandMarkAvatar(size: 88)
    }
    .padding()
    .background(AppColor.background)
}
