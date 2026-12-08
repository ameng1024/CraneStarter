//
//  NavArgsDemoView.swift
//  CraneStarter
//

import SwiftUI

/// 带参跳转示例：参数直接塞在路由值里，目标页从 init 拿到，不需要全局状态。
struct NavArgsDemoView: View {
    let source: String
    let step: Int

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                CraneCard {
                    VStack(spacing: 13) {
                        InfoRow(title: L("来源"), value: source)
                        Divider().overlay(AppColor.separator)
                        InfoRow(title: L("步数"), value: "\(step)")
                    }
                }

                VStack(alignment: .leading, spacing: 10) {
                    SectionHeader(title: L("再跳一层"))

                    NavigationLink(
                        value: CapabilityRoute.navArgs(source: source, step: step + 1)
                    ) {
                        CraneCard(padding: 0) {
                            HStack(spacing: 12) {
                                SettingsRow(
                                    icon: "plus.circle",
                                    title: L("步数 +1 再跳一次"),
                                    subtitle: L("同一个路由，参数换成 \(step + 1)"),
                                    tint: AppColor.accent
                                )
                                Spacer(minLength: 8)
                                Image(systemName: "chevron.right")
                                    .font(.system(size: 12, weight: .semibold))
                                    .foregroundStyle(AppColor.textTertiary)
                            }
                            .padding(.horizontal, AppMetrics.cardPadding)
                            .padding(.vertical, 10)
                        }
                    }
                    .buttonStyle(.plain)
                }

                Text(L("层级多了也不用改导航结构，返回一路 pop 回来即可。"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .padding(.horizontal, 4)
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("带参跳转"))
        .navigationBarTitleDisplayMode(.inline)
    }
}

/// 结果回传示例：选一个值，把结果写回上一页的状态再返回。
struct NavResultDemoView: View {
    @Binding var selection: String?
    @Environment(\.dismiss) private var dismiss

    private var options: [String] {
        ["A", "B", "C"]
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                Text(L("选一个值带回上一页"))
                    .font(AppFont.callout())
                    .foregroundStyle(AppColor.textSecondary)
                    .padding(.horizontal, 4)

                CraneCard(padding: 0) {
                    VStack(spacing: 0) {
                        ForEach(Array(options.enumerated()), id: \.offset) { index, option in
                            Button {
                                selection = L("选项 \(option)")
                                dismiss()
                            } label: {
                                DemoRowBody(
                                    icon: "\(index + 1).circle",
                                    title: L("选项 \(option)"),
                                    subtitle: nil,
                                    tint: AppColor.accent
                                )
                            }
                            .buttonStyle(.plain)

                            if index < options.count - 1 {
                                Divider()
                                    .overlay(AppColor.separator)
                                    .padding(.leading, 62)
                            }
                        }
                    }
                    .padding(.vertical, 4)
                }

                if let selection {
                    Text(L("当前值：\(selection)"))
                        .font(AppFont.caption())
                        .foregroundStyle(AppColor.textTertiary)
                        .padding(.horizontal, 4)
                }
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("结果回传"))
        .navigationBarTitleDisplayMode(.inline)
    }
}

#Preview(L("带参跳转")) {
    NavigationStack {
        NavArgsDemoView(source: L("能力页"), step: 1)
    }
}

#Preview(L("结果回传")) {
    NavigationStack {
        NavResultDemoView(selection: .constant(nil))
    }
}
