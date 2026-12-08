//
//  PagingDemoView.swift
//  CraneStarter
//

import SwiftUI

/// 分页列表示例：滚动到底自动加载、失败重试、到底提示。
/// 数据源是本地生成，换成真实接口时只替换 `load(page:)`。
struct PagingDemoView: View {
    @State private var items: [Int] = []
    @State private var page = 0
    @State private var isLoading = false
    @State private var showsError = false
    @State private var reachedEnd = false
    @State private var simulateFailure = false

    private let pageSize = 20
    private let maxPage = 4

    var body: some View {
        ScrollView {
            LazyVStack(spacing: 10) {
                if simulateFailure {
                    CraneCard {
                        VStack(alignment: .leading, spacing: 10) {
                            Text(L("下一批请求会返回失败，用来看重试分支。"))
                                .font(AppFont.caption())
                                .foregroundStyle(AppColor.textTertiary)
                            QuietButton(title: L("恢复默认")) { simulateFailure = false }
                        }
                    }
                }

                ForEach(items, id: \.self) { item in
                    CraneCard {
                        HStack {
                            Text(L("第 \(item) 条"))
                                .font(AppFont.body(size: 15))
                                .foregroundStyle(AppColor.textPrimary)
                            Spacer()
                            Text("PAGE \(page(of: item))")
                                .font(AppFont.caption(size: 11))
                                .foregroundStyle(AppColor.textTertiary)
                        }
                    }
                    .onAppear {
                        if item == items.last {
                            Task { await loadMore() }
                        }
                    }
                }

                footer
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("分页列表"))
        .navigationBarTitleDisplayMode(.inline)
        .task {
            if items.isEmpty { await loadMore() }
        }
    }

    @ViewBuilder
    private var footer: some View {
        if isLoading {
            ProgressView()
                .tint(AppColor.accent)
                .frame(maxWidth: .infinity)
                .padding(.vertical, 18)
        } else if showsError {
            CraneCard {
                VStack(spacing: 10) {
                    Text(L("加载失败，请检查网络后重试。"))
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)
                    QuietButton(title: L("重试")) {
                        showsError = false
                        simulateFailure = false
                        Task { await loadMore() }
                    }
                }
            }
        } else if reachedEnd {
            Text(L("没有更多了"))
                .font(AppFont.caption())
                .foregroundStyle(AppColor.textTertiary)
                .frame(maxWidth: .infinity)
                .padding(.vertical, 18)
        }
    }

    private func page(of item: Int) -> Int {
        (item - 1) / pageSize + 1
    }

    private func loadMore() async {
        guard !isLoading, !reachedEnd, !showsError else { return }
        isLoading = true
        try? await Task.sleep(for: .milliseconds(600))

        if simulateFailure {
            isLoading = false
            showsError = true
            return
        }

        page += 1
        let start = (page - 1) * pageSize + 1
        items.append(contentsOf: start..<(start + pageSize))
        isLoading = false
        reachedEnd = page >= maxPage
    }
}

#Preview {
    NavigationStack {
        PagingDemoView()
    }
}
