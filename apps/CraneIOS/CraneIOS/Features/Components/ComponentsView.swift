//
//  ComponentsView.swift
//  CraneStarter
//

import SwiftUI

/// 组件：通用件的陈列位，目前先留空态。
struct ComponentsView: View {
    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                    header
                    CraneCard {
                        EmptyStateView(
                            systemImage: "square.on.square",
                            title: L("组件库整理中"),
                            message: L("按钮、表单、卡片、状态页这些通用件接进来后，会按分类铺在这一页。")
                        )
                    }
                }
                .padding(.horizontal, AppMetrics.screenPadding)
                .padding(.top, 4)
                .padding(.bottom, 110)
            }
            .scrollIndicators(.hidden)
            .background(BrandBackground())
            .navigationTitle(L("组件"))
            .navigationBarTitleDisplayMode(.large)
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(L("通用组件按分类陈列在这里"))
                .font(AppFont.callout())
                .foregroundStyle(AppColor.textSecondary)
        }
    }
}

#Preview {
    ComponentsView()
}
