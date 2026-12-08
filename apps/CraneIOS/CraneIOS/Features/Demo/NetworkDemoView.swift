//
//  NetworkDemoView.swift
//  CraneStarter
//

import SwiftUI

/// 网络与状态示例：一个请求走完加载、成功、失败、空四态。
/// 断网也能看效果，所以这里用本地模拟的延迟与失败，不依赖真实后端。
struct NetworkDemoView: View {
    private enum Phase {
        case idle
        case loading
        case success(String)
        case failure(String)
        case empty
    }

    @State private var phase: Phase = .idle
    @State private var simulateFailure = false
    @State private var simulateEmpty = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                instructionsCard
                resultCard
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("网络与状态"))
        .navigationBarTitleDisplayMode(.inline)
    }

    private var instructionsCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 14) {
                Text(L("统一信封 code / message / data，页面只关心四态怎么画。"))
                    .font(AppFont.callout())
                    .foregroundStyle(AppColor.textSecondary)

                Toggle(L("模拟失败"), isOn: $simulateFailure)
                    .font(AppFont.callout(size: 15))
                    .tint(AppColor.accent)

                Toggle(L("模拟空数据"), isOn: $simulateEmpty)
                    .font(AppFont.callout(size: 15))
                    .tint(AppColor.accent)

                PrimaryButton(
                    title: L("发起请求"),
                    systemImage: "arrow.clockwise",
                    isLoading: isLoading
                ) {
                    load()
                }
            }
        }
    }

    @ViewBuilder
    private var resultCard: some View {
        switch phase {
        case .idle:
            CraneCard {
                EmptyStateView(
                    systemImage: "antenna.radiowaves.left.and.right",
                    title: L("尚未发起请求"),
                    message: L("点上面的按钮，走一遍加载到结果的完整链路。")
                )
            }
        case .loading:
            CraneCard {
                LoadingView(message: L("请求中"))
            }
        case let .success(body):
            CraneCard {
                VStack(alignment: .leading, spacing: 12) {
                    HStack {
                        Text(L("请求成功"))
                            .font(AppFont.headline())
                            .foregroundStyle(AppColor.textPrimary)
                        Spacer()
                        StatusPill(title: "200", tint: AppColor.success)
                    }
                    Text(body)
                        .font(AppFont.monospaced())
                        .foregroundStyle(AppColor.textSecondary)
                        .textSelection(.enabled)
                }
            }
        case .empty:
            CraneCard {
                EmptyStateView(
                    systemImage: "tray",
                    title: L("没有内容"),
                    message: L("接口返回成功但 data 为空时走这个状态。")
                )
            }
        case let .failure(message):
            CraneCard {
                VStack(alignment: .leading, spacing: 12) {
                    HStack {
                        Text(L("请求失败"))
                            .font(AppFont.headline())
                            .foregroundStyle(AppColor.textPrimary)
                        Spacer()
                        StatusPill(title: "ERROR", tint: AppColor.danger)
                    }
                    Text(message)
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)
                    QuietButton(title: L("重试")) { load() }
                }
            }
        }
    }

    private var isLoading: Bool {
        if case .loading = phase { return true }
        return false
    }

    private func load() {
        phase = .loading
        let fails = simulateFailure
        let empty = simulateEmpty

        Task {
            try? await Task.sleep(for: .milliseconds(700))
            if fails {
                phase = .failure(L("连接超时，请检查网络后重试。"))
            } else if empty {
                phase = .empty
            } else {
                phase = .success("""
                {
                  "code": 0,
                  "message": "ok",
                  "data": { "greeting": "Hello, CraneStarter" }
                }
                """)
            }
        }
    }
}

#Preview {
    NavigationStack {
        NetworkDemoView()
    }
}
