//
//  BrandMarkAvatar.swift
//  CraneStarter
//

import SwiftUI

/// 品牌 Logo 头像。
///
/// `BrandMarkFilled` 已把原图四周的白边铺成图标自身的宣纸底色，
/// 这里不再缩放或裁切 Logo，直接按原尺寸放进圆角框。
struct BrandMarkAvatar: View {
    let size: CGFloat
    let cornerRadius: CGFloat
    var showsBorder = true
    var showsShadow = false

    var body: some View {
        Image("BrandMarkFilled")
            .resizable()
            .scaledToFill()
            .frame(width: size, height: size)
            .clipShape(RoundedRectangle(cornerRadius: cornerRadius, style: .continuous))
            .overlay {
                if showsBorder {
                    RoundedRectangle(cornerRadius: cornerRadius, style: .continuous)
                        .strokeBorder(AppColor.separator.opacity(0.7), lineWidth: 0.5)
                }
            }
            .shadow(
                color: showsShadow ? AppColor.accent.opacity(0.10) : .clear,
                radius: showsShadow ? 8 : 0,
                x: 0,
                y: showsShadow ? 3 : 0
            )
            .accessibilityHidden(true)
    }
}

#Preview {
    HStack(spacing: 20) {
        BrandMarkAvatar(size: 64, cornerRadius: 18, showsShadow: true)
        BrandMarkAvatar(size: 88, cornerRadius: 24)
    }
    .padding()
    .background(AppColor.background)
}
