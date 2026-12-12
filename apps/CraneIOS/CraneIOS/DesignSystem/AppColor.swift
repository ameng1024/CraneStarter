//
//  AppColor.swift
//  CraneStarter
//

import SwiftUI
import UIKit

/// iOS 端的两层配色：
/// - 中性色走 UIKit 的语义色（systemGroupedBackground / label / separator / fill），
///   深色、浅色和“增强对比度”都由系统负责；
/// - 强调色取 Ant Design 默认科技蓝 `#1677FF`，深色模式用同色板 blue-5 `#4096FF` 提亮。
///
/// 唯一没有直接用系统语义色的是次级文字：Apple 的 secondaryLabel 在白底上只有约 3.4:1，
/// 这里按 73% 的等效实色收深到 5.07:1，满足 17 pt 以下文字 4.5:1 的门槛。
nonisolated enum AppColor {
    // MARK: 主色

    static let accent = dynamic(light: 0x1677FF, dark: 0x4096FF)
    /// 蓝色实底按钮专用：白字 4.85:1。`accent` 配白字只有 4.10:1，肉眼几乎看不出差别。
    static let accentFill = dynamic(light: 0x0E6CE8, dark: 0x0E6CE8)
    /// 蓝色文字与链接专用：白底 6.16:1，避免直接用 `accent` 的 4.10:1。
    static let accentText = dynamic(light: 0x0958D9, dark: 0x4096FF)
    static let accentPressed = dynamic(light: 0x0958D9, dark: 0x1677FF)
    static let onAccent = dynamic(light: 0xFFFFFF, dark: 0xFFFFFF)
    static let accentSoft = dynamic(light: 0xE6F4FF, dark: 0x111A2C)
    static let accentBorder = dynamic(light: 0x91CAFF, dark: 0x15325B)

    // MARK: 页面与容器

    static let background = Color(uiColor: .systemGroupedBackground)
    static let surface = Color(uiColor: .secondarySystemGroupedBackground)
    static let surfaceMuted = Color(uiColor: .tertiarySystemFill)
    static let fillTertiary = Color(uiColor: .tertiarySystemFill)

    // MARK: 文字

    static let textPrimary = Color(uiColor: .label)
    static let textSecondary = accessibleSecondaryLabel
    static let textTertiary = Color(uiColor: .tertiaryLabel)

    static let separator = Color(uiColor: .separator)
    static let border = Color(uiColor: .separator)

    // MARK: 状态色（Ant Design 语义色，取深一档保证浅底小字可读）

    static let success = dynamic(light: 0x237804, dark: 0x73D13D)
    static let warning = dynamic(light: 0x8C5A00, dark: 0xFFC53D)
    static let danger = dynamic(light: 0xA8071A, dark: 0xFF7875)

    /// 次级强调：Ant geekblue，仍属于科技蓝家族，用来区分不同分组。
    static let secondary = dynamic(light: 0x2F54EB, dark: 0x597EF7)
    static let secondarySoft = dynamic(light: 0xF0F5FF, dark: 0x1D2538)

    /// 次级文字：浅色 73% 的 label 色，深色沿用系统 60% 的语义值。
    private static let accessibleSecondaryLabel = Color(uiColor: UIColor { traits in
        if traits.userInterfaceStyle == .dark {
            return UIColor(red: 235 / 255, green: 235 / 255, blue: 245 / 255, alpha: 0.6)
        }
        let alpha: CGFloat = traits.accessibilityContrast == .high ? 0.9 : 0.73
        return UIColor(red: 60 / 255, green: 60 / 255, blue: 67 / 255, alpha: alpha)
    })

    private static func dynamic(
        light: UInt32,
        dark: UInt32,
        lightAlpha: CGFloat = 1,
        darkAlpha: CGFloat = 1
    ) -> Color {
        let lightComponents = components(of: light)
        let darkComponents = components(of: dark)
        return Color(uiColor: UIColor { traits in
            let isDark = traits.userInterfaceStyle == .dark
            let value = isDark ? darkComponents : lightComponents
            return UIColor(
                red: value.0,
                green: value.1,
                blue: value.2,
                alpha: isDark ? darkAlpha : lightAlpha
            )
        })
    }

    private static func components(of hex: UInt32) -> (CGFloat, CGFloat, CGFloat) {
        (
            CGFloat((hex >> 16) & 0xFF) / 255,
            CGFloat((hex >> 8) & 0xFF) / 255,
            CGFloat(hex & 0xFF) / 255
        )
    }
}
