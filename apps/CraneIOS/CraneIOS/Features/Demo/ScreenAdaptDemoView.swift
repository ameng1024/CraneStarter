//
//  ScreenAdaptDemoView.swift
//  CraneStarter
//

import SwiftUI

/// 屏幕适配示例：断点只看当前窗口宽度，不看设备型号。
/// 页面里随窗口变化的值都走 `BreakpointValue`，分屏拖动或转屏时 SwiftUI 会重新取一次。
struct ScreenAdaptDemoView: View {
    @Environment(\.windowWidth) private var windowWidth

    private var breakpoint: WindowBreakpoint { Breakpoints.of(width: windowWidth) }
    private var gridColumns: Int {
        BreakpointValue(xs: 1, sm: 2, md: 3, lg: 4).value(for: windowWidth)
    }
    private var listColumns: Int {
        BreakpointValue(sm: 1, md: 2, lg: 2).value(for: windowWidth)
    }
    private var titleSize: CGFloat {
        BreakpointValue(xs: 16, sm: 18, md: 24, lg: 28).value(for: windowWidth)
    }
    private var tileSize: CGFloat {
        BreakpointValue(xs: 80, sm: 80, md: 96, lg: 120).value(for: windowWidth)
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                summaryCard

                SectionHeader(title: L("网格列数"))
                gridCard

                SectionHeader(title: L("列表列数"))
                listCard

                SectionHeader(title: L("文本与尺寸"))
                textCard
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("屏幕适配"))
        .navigationBarTitleDisplayMode(.inline)
    }

    private var summaryCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 12) {
                HStack {
                    Text(L("当前断点"))
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textPrimary)
                    Spacer(minLength: 8)
                    StatusPill(title: breakpoint.rawValue, tint: tint)
                }

                InfoRow(title: L("窗口宽度"), value: L("\(Int(windowWidth.rounded())) pt"), isMonospaced: true)
                InfoRow(
                    title: L("断点规则"),
                    value: L("XS < \(Int(Breakpoints.xsUpperBound)) · SM < \(Int(Breakpoints.smUpperBound)) · MD < \(Int(Breakpoints.mdUpperBound))")
                )

                Text(L("断点只看当前窗口宽度：分屏拖动、横竖屏和折叠屏都会在运行期间换挡。"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }

    private var tint: Color {
        switch breakpoint {
        case .xs: AppColor.warning
        case .sm: AppColor.accent
        case .md: AppColor.secondary
        case .lg: AppColor.success
        }
    }

    private var gridCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 12) {
                Text(L("8 个格子按 \(gridColumns) 列排"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)

                LazyVGrid(
                    columns: Array(repeating: GridItem(.flexible(), spacing: 8), count: gridColumns),
                    spacing: 8
                ) {
                    ForEach(1...8, id: \.self) { index in
                        Text("\(index)")
                            .font(AppFont.callout(size: 15))
                            .foregroundStyle(AppColor.textPrimary)
                            .frame(maxWidth: .infinity)
                            .frame(height: 56)
                            .background(AppColor.accent.opacity(0.10), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                    }
                }
            }
        }
    }

    private var listCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 12) {
                Text(L("4 行内容按 \(listColumns) 列排"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)

                LazyVGrid(
                    columns: Array(repeating: GridItem(.flexible(), spacing: 8), count: listColumns),
                    spacing: 8
                ) {
                    ForEach(1...4, id: \.self) { index in
                        Text(L("项目 \(index)"))
                            .font(AppFont.callout(size: 15))
                            .foregroundStyle(AppColor.textSecondary)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.horizontal, 12)
                            .padding(.vertical, 14)
                            .background(AppColor.separator.opacity(0.35), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                    }
                }
            }
        }
    }

    private var textCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 12) {
                Text(L("字号与方块尺寸都跟着断点走"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)

                Text(L("一段随窗口放大的标题"))
                    .font(AppFont.headline(size: titleSize))
                    .foregroundStyle(AppColor.textPrimary)
                    .fixedSize(horizontal: false, vertical: true)

                Text(L("方块 \(Int(tileSize)) pt"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)

                HStack {
                    Spacer()
                    Text(breakpoint.rawValue)
                        .font(AppFont.caption())
                        .foregroundStyle(AppColor.accentText)
                        .frame(width: tileSize, height: tileSize)
                        .background(AppColor.accent.opacity(0.12), in: RoundedRectangle(cornerRadius: 20, style: .continuous))
                    Spacer()
                }
            }
        }
    }
}
