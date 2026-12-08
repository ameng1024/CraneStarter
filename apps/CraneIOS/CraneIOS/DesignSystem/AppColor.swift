//
//  AppColor.swift
//  CraneStarter
//

import SwiftUI
import UIKit

/// 品牌色取自 assets/logo：宣纸底、墨黑、朱砂红、远山青。
/// 全部走动态色，深浅色模式自动切换，业务代码不需要判断 colorScheme。
nonisolated enum AppColor {
    static let accent = dynamic(light: 0xB03A2E, dark: 0xE8836B)
    static let accentPressed = dynamic(light: 0x8E2C22, dark: 0xC96A55)
    static let onAccent = dynamic(light: 0xFFFBF4, dark: 0x1A1210)

    static let background = dynamic(light: 0xF6F2E9, dark: 0x131416)
    static let surface = dynamic(light: 0xFFFDF8, dark: 0x1C1E22)
    static let surfaceMuted = dynamic(light: 0xEDE7DB, dark: 0x26292E)

    static let textPrimary = dynamic(light: 0x1B1D20, dark: 0xF2EEE4)
    static let textSecondary = dynamic(light: 0x6C675D, dark: 0xA7A29A)
    static let textTertiary = dynamic(light: 0x75705F, dark: 0x8C877F)

    static let separator = dynamic(light: 0xDDD2C0, dark: 0x3A3D43)
    static let success = dynamic(light: 0x3F7A5E, dark: 0x7BC3A0)
    static let warning = dynamic(light: 0xB17523, dark: 0xE0B167)
    static let danger = dynamic(light: 0xA93A3A, dark: 0xEE8B8B)

    /// 远山青，用于次要强调和图标底色。
    static let secondary = dynamic(light: 0x4C7A78, dark: 0x83B5B0)
    static let secondarySoft = dynamic(light: 0xDDE9E4, dark: 0x243433)

    private static func dynamic(light: UInt32, dark: UInt32) -> Color {
        let lightComponents = components(of: light)
        let darkComponents = components(of: dark)
        return Color(uiColor: UIColor { traits in
            let value = traits.userInterfaceStyle == .dark ? darkComponents : lightComponents
            return UIColor(red: value.0, green: value.1, blue: value.2, alpha: 1)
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
