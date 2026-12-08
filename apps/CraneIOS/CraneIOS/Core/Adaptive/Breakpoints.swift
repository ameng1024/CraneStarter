//
//  Breakpoints.swift
//  CraneStarter
//

import SwiftUI

/// 窗口宽度断点：XS / SM / MD / LG 四档。
/// 判断依据是应用当前窗口宽度（pt），不是设备型号；分屏、横竖屏与折叠屏都会在运行期间换挡。
enum WindowBreakpoint: String, CaseIterable {
    case xs = "XS"
    case sm = "SM"
    case md = "MD"
    case lg = "LG"
}

enum Breakpoints {
    /// 极窄窗口：小型浮动窗口、极窄分屏。
    static let xsUpperBound: CGFloat = 320
    /// Material 3 的 Medium 下限，和另外两端取同一组阈值。
    static let smUpperBound: CGFloat = 600
    /// Material 3 的 Expanded 下限。
    static let mdUpperBound: CGFloat = 840

    static func of(width: CGFloat) -> WindowBreakpoint {
        switch width {
        case ..<xsUpperBound: .xs
        case ..<smUpperBound: .sm
        case ..<mdUpperBound: .md
        default: .lg
        }
    }
}

/// 当前窗口宽度：由 `RootView` 里的 `GeometryReader` 注入，子页面直接读。
private struct WindowWidthKey: EnvironmentKey {
    static let defaultValue: CGFloat = 393
}

extension EnvironmentValues {
    var windowWidth: CGFloat {
        get { self[WindowWidthKey.self] }
        set { self[WindowWidthKey.self] = newValue }
    }
}

extension View {
    /// 把窗口宽度写进 Environment；窗口尺寸变化时 SwiftUI 会重新求值。
    func injectingWindowWidth() -> some View {
        modifier(WindowWidthModifier())
    }
}

private struct WindowWidthModifier: ViewModifier {
    func body(content: Content) -> some View {
        GeometryReader { proxy in
            content.environment(\.windowWidth, proxy.size.width)
        }
    }
}

/// 断点取值：当前档有值就用当前档；没有就向更小档找，再向更大档找；最后用 `defaultValue`。
/// 全为空时直接断言失败，避免页面静默拿到空值。
func resolveBreakpointValue<T>(
    _ breakpoint: WindowBreakpoint,
    xs: T? = nil,
    sm: T? = nil,
    md: T? = nil,
    lg: T? = nil,
    defaultValue: T? = nil
) -> T {
    let values = [xs, sm, md, lg]
    if let exact = values[breakpoint.index] { return exact }

    for index in stride(from: breakpoint.index - 1, through: 0, by: -1) where index >= 0 {
        if let value = values[index] { return value }
    }
    for index in (breakpoint.index + 1)..<values.count {
        if let value = values[index] { return value }
    }
    if let defaultValue { return defaultValue }
    if let first = values.compactMap({ $0 }).first { return first }

    fatalError("断点取值不能全为空，请至少提供一个档位的值")
}

private extension WindowBreakpoint {
    var index: Int {
        switch self {
        case .xs: 0
        case .sm: 1
        case .md: 2
        case .lg: 3
        }
    }
}

/// 在 View 里按当前窗口断点取值，用法：`bp(xs: 1, sm: 2, md: 3, lg: 4)`。
struct BreakpointValue<T> {
    var xs: T?
    var sm: T?
    var md: T?
    var lg: T?
    var defaultValue: T?

    init(xs: T? = nil, sm: T? = nil, md: T? = nil, lg: T? = nil, defaultValue: T? = nil) {
        self.xs = xs
        self.sm = sm
        self.md = md
        self.lg = lg
        self.defaultValue = defaultValue
    }

    func value(for width: CGFloat) -> T {
        resolveBreakpointValue(
            Breakpoints.of(width: width),
            xs: xs,
            sm: sm,
            md: md,
            lg: lg,
            defaultValue: defaultValue
        )
    }
}
