//
//  AboutView.swift
//  CraneStarter
//

import SwiftUI

/// 关于我们：品牌信息、支持入口（好评 / 官网 / 邮件 / 反馈）与全部合规文件。
/// 合规正文托管在官网，点开用 Safari 阅读；页脚展示备案号与版权。
struct AboutView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.openURL) private var openURL

    @State private var showsStoreUnavailable = false
    @State private var showsLinkFailure = false

    private let rowInset: CGFloat = AppMetrics.cardPadding + 34 + AppMetrics.itemSpacing

    var body: some View {
        ScrollView {
            content
                .padding(.horizontal, AppMetrics.screenPadding)
                .padding(.bottom, 28)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("关于我们"))
        .navigationBarTitleDisplayMode(.inline)
        .alert(L("应用商店暂未上架"), isPresented: $showsStoreUnavailable) {
            Button(L("好"), role: .cancel) {}
        } message: {
            Text(L("上架后同一入口会直接进入评分页。"))
        }
        .alert(L("打不开链接"), isPresented: $showsLinkFailure) {
            Button(L("好"), role: .cancel) {}
        } message: {
            Text(L("请检查网络，或稍后从官网 crane.aurvis.com.cn 进入。"))
        }
    }

    /// 页面正文抽出来，滚动容器只负责滚；离屏渲染时也能单独取到。
    @ViewBuilder
    var content: some View {
        VStack(alignment: .leading, spacing: 20) {
            header

            section(title: L("支持与反馈")) { supportCard }

            section(title: L("法律与合规")) { legalCard }

            filingFooter
        }
    }

    private var header: some View {
        VStack(spacing: 10) {
            BrandMarkAvatar(size: 80, cornerRadius: 22)
                .padding(.top, 24)

            Text(container.config.displayName)
                .font(AppFont.title(size: 26))
                .foregroundStyle(AppColor.textPrimary)

            Text(L("原生多端应用"))
                .font(AppFont.callout())
                .foregroundStyle(AppColor.textSecondary)
        }
        .frame(maxWidth: .infinity)
    }

    private func section<Content: View>(
        title: String,
        @ViewBuilder content: () -> Content
    ) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            SectionHeader(title: title)
            content()
        }
    }

    private var supportCard: some View {
        CraneCard(padding: 0) {
            VStack(spacing: 0) {
                Button {
                    rateApp()
                } label: {
                    SettingsRow(
                        icon: "star.fill",
                        title: L("好评支持"),
                        subtitle: L("在应用商店给我们打个分"),
                        tint: AppColor.secondary
                    )
                    .padding(.horizontal, AppMetrics.cardPadding)
                    .padding(.vertical, 12)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)

                cardDivider

                Button {
                    open(WebLinks.website)
                } label: {
                    SettingsRow(
                        icon: "house.fill",
                        title: L("官方网站"),
                        subtitle: "crane.aurvis.com.cn",
                        tint: AppColor.secondary
                    )
                    .padding(.horizontal, AppMetrics.cardPadding)
                    .padding(.vertical, 12)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)

                cardDivider

                Button {
                    openMail()
                } label: {
                    SettingsRow(
                        icon: "envelope.fill",
                        title: L("邮件联系"),
                        subtitle: container.config.supportEmail,
                        tint: AppColor.warning
                    )
                    .padding(.horizontal, AppMetrics.cardPadding)
                    .padding(.vertical, 12)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)

                cardDivider

                NavigationLink {
                    FeedbackView()
                        .toolbar(.hidden, for: .tabBar)
                } label: {
                    SettingsRow(
                        icon: "pencil",
                        title: L("意见反馈"),
                        subtitle: L("描述问题，我们会跟进处理"),
                        tint: AppColor.success,
                        showsChevron: true
                    )
                    .padding(.horizontal, AppMetrics.cardPadding)
                    .padding(.vertical, 12)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
            .padding(.vertical, 4)
        }
    }

    private var legalCard: some View {
        CraneCard(padding: 0) {
            VStack(spacing: 0) {
                ForEach(Array(WebLinks.legalDocuments.enumerated()), id: \.element.id) { index, document in
                    Button {
                        if let url = WebLinks.legalURL(document) {
                            open(url)
                        } else {
                            showsLinkFailure = true
                        }
                    } label: {
                        SettingsRow(
                            icon: document.symbol,
                            title: document.title,
                            tint: document.tint,
                            showsChevron: true
                        )
                        .padding(.horizontal, AppMetrics.cardPadding)
                        .padding(.vertical, 12)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)

                    if index < WebLinks.legalDocuments.count - 1 {
                        cardDivider
                    }
                }
            }
            .padding(.vertical, 4)
        }
    }

    private var cardDivider: some View {
        Divider()
            .overlay(AppColor.separator.opacity(0.7))
            .padding(.leading, rowInset)
    }

    private var filingFooter: some View {
        VStack(spacing: 4) {
            filingLine(container.config.icpLicense) { open(WebLinks.icpQuery) }
            filingLine(container.config.policeRecord) { open(WebLinks.policeQuery) }

            Text("© 2026 \(container.config.displayName)")
                .font(AppFont.caption())
                .foregroundStyle(AppColor.textTertiary)
                .padding(.top, 6)
        }
        .frame(maxWidth: .infinity)
        .padding(.top, 4)
    }

    private func filingLine(_ text: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(text)
                .font(AppFont.caption())
                .foregroundStyle(AppColor.textTertiary)
                .padding(.horizontal, 8)
                .padding(.vertical, 3)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private func open(_ url: URL?) {
        guard let url else {
            showsLinkFailure = true
            return
        }
        openURL(url) { accepted in
            if !accepted { showsLinkFailure = true }
        }
    }

    private func openMail() {
        var components = URLComponents()
        components.scheme = "mailto"
        components.path = container.config.supportEmail
        components.queryItems = [
            URLQueryItem(name: "subject", value: L("CraneStarter 意见反馈")),
            URLQueryItem(
                name: "body",
                value: "描述你遇到的问题或建议：\n\n——\n应用版本：\(container.config.versionDescription)\n平台：iOS"
            ),
        ]
        guard let url = components.url else {
            showsLinkFailure = true
            return
        }
        open(url)
    }

    private func rateApp() {
        guard let url = WebLinks.storeReview else {
            showsStoreUnavailable = true
            return
        }
        open(url)
    }
}

#Preview {
    NavigationStack {
        AboutView()
            .environment(AppContainer())
    }
}
