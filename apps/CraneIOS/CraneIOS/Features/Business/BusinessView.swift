//
//  BusinessView.swift
//  CraneStarter
//

import SwiftUI

/// 业务：产品主流程的入口，目前先留空态。
struct BusinessView: View {
    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                    header
                    CraneCard {
                        EmptyStateView(
                            systemImage: "shippingbox",
                            title: "业务页面待接入",
                            message: "业务接口和页面定下来后，直接接进这条导航，不用再动导航结构。"
                        )
                    }
                }
                .padding(.horizontal, AppMetrics.screenPadding)
                .padding(.top, 4)
                .padding(.bottom, 110)
            }
            .scrollIndicators(.hidden)
            .background(BrandBackground())
            .navigationTitle("业务")
            .navigationBarTitleDisplayMode(.large)
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("产品的主流程放在这里")
                .font(AppFont.callout())
                .foregroundStyle(AppColor.textSecondary)
        }
    }
}

#Preview {
    BusinessView()
}
