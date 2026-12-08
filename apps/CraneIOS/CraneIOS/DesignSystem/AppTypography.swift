//
//  AppTypography.swift
//  CraneStarter
//

import SwiftUI

/// 字体角色固定下来，页面不直接写 font(size:)。
nonisolated enum AppFont {
    static func display(size: CGFloat = 34) -> Font {
        .system(size: size, weight: .semibold, design: .serif)
    }

    static func title(size: CGFloat = 24) -> Font {
        .system(size: size, weight: .semibold, design: .serif)
    }

    static func headline(size: CGFloat = 17) -> Font {
        .system(size: size, weight: .semibold)
    }

    static func body(size: CGFloat = 16) -> Font {
        .system(size: size, weight: .regular)
    }

    static func callout(size: CGFloat = 14) -> Font {
        .system(size: size, weight: .regular)
    }

    static func caption(size: CGFloat = 12) -> Font {
        .system(size: size, weight: .medium)
    }

    static func monospaced(size: CGFloat = 13) -> Font {
        .system(size: size, weight: .regular, design: .monospaced)
    }
}

nonisolated enum AppMetrics {
    static let screenPadding: CGFloat = 20
    static let cardPadding: CGFloat = 18
    static let cardRadius: CGFloat = 20
    static let controlRadius: CGFloat = 14
    static let itemSpacing: CGFloat = 12
    static let sectionSpacing: CGFloat = 28
    static let hairline: CGFloat = 1 / 3
}
