//
//  AppTypography.swift
//  CraneStarter
//

import SwiftUI

/// 字体全部走 SF Pro，并映射到 Dynamic Type 的文本角色，系统字号放大时会跟着缩放。
/// Large Title / Title / Headline / Body / Callout / Footnote / Caption 之间只按字号就近取整，
/// 页面不直接写 font(size:)，统一从这里取。
nonisolated enum AppFont {
    static func display(size: CGFloat = 34) -> Font {
        font(size, weight: .bold)
    }

    static func title(size: CGFloat = 28) -> Font {
        font(size, weight: .bold)
    }

    static func headline(size: CGFloat = 17) -> Font {
        font(size, weight: .semibold)
    }

    static func subheadline(size: CGFloat = 15) -> Font {
        font(size, weight: .regular)
    }

    static func body(size: CGFloat = 17) -> Font {
        font(size, weight: .regular)
    }

    static func callout(size: CGFloat = 16) -> Font {
        font(size, weight: .regular)
    }

    static func footnote(size: CGFloat = 13) -> Font {
        font(size, weight: .regular)
    }

    static func caption(size: CGFloat = 12) -> Font {
        font(size, weight: .regular)
    }

    static func monospaced(size: CGFloat = 13) -> Font {
        .system(style(for: size), design: .monospaced, weight: .regular)
    }

    private static func font(_ size: CGFloat, weight: Font.Weight) -> Font {
        .system(style(for: size), design: .default, weight: weight)
    }

    /// 把设计稿字号收敛到最接近的系统文本样式，默认字号与原设计一一对应：
    /// 34 → Large Title、28 → Title、17 → Body、16 → Callout、13 → Footnote、12 → Caption。
    private static func style(for size: CGFloat) -> Font.TextStyle {
        switch size {
        case ..<12: .caption2
        case ..<13: .caption
        case ..<14.5: .footnote
        case ..<16: .subheadline
        case ..<17: .callout
        case ..<19: .body
        case ..<21: .title3
        case ..<25: .title2
        case ..<31: .title
        default: .largeTitle
        }
    }
}

/// 间距与圆角采用 Apple 的 8pt 网格：
/// 屏幕边距 16、卡片圆角 16、控件圆角 12、小图标块 10，连续圆角（continuous）统一成 squircle。
nonisolated enum AppMetrics {
    static let screenPadding: CGFloat = 16
    static let cardPadding: CGFloat = 16
    static let cardRadius: CGFloat = 16
    static let controlRadius: CGFloat = 12
    static let tileRadius: CGFloat = 10
    static let itemSpacing: CGFloat = 12
    static let sectionSpacing: CGFloat = 28
    static let minTapHeight: CGFloat = 44
    static let hairline: CGFloat = 1 / 3
}
