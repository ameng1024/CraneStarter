//
//  AboutView.swift
//  CraneKit
//

import SwiftUI

struct AboutView: View {
    @Environment(AppContainer.self) private var container

    var body: some View {
        ScrollView {
            VStack(spacing: 18) {
                Image("BrandMark")
                    .resizable()
                    .scaledToFill()
                    .frame(width: 88, height: 88)
                    .clipShape(RoundedRectangle(cornerRadius: 24, style: .continuous))
                    .overlay(
                        RoundedRectangle(cornerRadius: 24, style: .continuous)
                            .strokeBorder(AppColor.separator.opacity(0.6))
                    )
                    .padding(.top, 28)

                VStack(spacing: 6) {
                    Text(container.config.displayName)
                        .font(AppFont.title(size: 26))
                        .foregroundStyle(AppColor.textPrimary)

                    Text("原生多端应用模板")
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)
                }

                CraneCard {
                    VStack(spacing: 12) {
                        InfoRow(title: "版本", value: container.config.versionDescription)
                        Divider().overlay(AppColor.separator)
                        InfoRow(title: "环境", value: container.config.environment.title)
                        Divider().overlay(AppColor.separator)
                        InfoRow(
                            title: "Bundle ID",
                            value: container.config.bundleIdentifier,
                            isMonospaced: true
                        )
                        Divider().overlay(AppColor.separator)
                        InfoRow(
                            title: "API 地址",
                            value: container.config.apiHostDescription,
                            isMonospaced: true
                        )
                    }
                }
                .padding(.top, 8)

                Text("CraneKit 只提供基础设施，业务代码在 Features 下按同样结构扩展。")
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 12)

                Spacer(minLength: 20)
            }
            .padding(.horizontal, AppMetrics.screenPadding)
        }
        .background(BrandBackground())
        .navigationTitle("关于")
        .navigationBarTitleDisplayMode(.inline)
    }
}

#Preview {
    NavigationStack {
        AboutView()
            .environment(AppContainer())
    }
}
