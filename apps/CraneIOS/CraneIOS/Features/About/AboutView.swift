//
//  AboutView.swift
//  CraneStarter
//

import SwiftUI

struct AboutView: View {
    @Environment(AppContainer.self) private var container

    var body: some View {
        ScrollView {
            VStack(spacing: 18) {
                BrandMarkAvatar(size: 88, cornerRadius: 24)
                    .padding(.top, 28)

                VStack(spacing: 6) {
                    Text(container.config.displayName)
                        .font(AppFont.title(size: 26))
                        .foregroundStyle(AppColor.textPrimary)

                    Text(L("原生多端应用"))
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)
                }

                CraneCard {
                    VStack(spacing: 12) {
                        InfoRow(title: L("版本"), value: container.config.versionDescription)
                        Divider().overlay(AppColor.separator)
                        InfoRow(
                            title: "Bundle ID",
                            value: container.config.bundleIdentifier,
                            isMonospaced: true
                        )
                        Divider().overlay(AppColor.separator)
                        InfoRow(
                            title: L("API 地址"),
                            value: container.config.apiHostDescription,
                            isMonospaced: true
                        )
                        Divider().overlay(AppColor.separator)
                        InfoRow(title: L("环境"), value: container.config.environment.title)
                    }
                }
                .padding(.top, 8)

                Text(L("更多产品信息正在完善中。"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 12)

                Text("© 2026 CraneStarter")
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)

                Spacer(minLength: 20)
            }
            .padding(.horizontal, AppMetrics.screenPadding)
        }
        .background(BrandBackground())
        .navigationTitle(L("关于"))
        .navigationBarTitleDisplayMode(.inline)
    }
}

#Preview {
    NavigationStack {
        AboutView()
            .environment(AppContainer())
    }
}
