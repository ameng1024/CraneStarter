//
//  AboutView.swift
//  CraneStarter
//

import SwiftUI

/// 关于我们：品牌信息、支持入口（好评 / 官网 / 邮件 / 反馈）与全部合规文件。
/// 合规正文托管在官网，在应用内阅读；页脚展示备案号与版权。
struct AboutView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.openURL) private var openURL

    @State private var showsStoreUnavailable = false
    @State private var legalSheet: WebSheetItem?
    @State private var showsLinkFailure = false

    var body: some View {
        List {
            VStack(spacing: 8) {
                BrandMarkAvatar(size: 80, showsBorder: true)
                Text(container.config.displayName).font(.title2.bold())
                Text(L("原生多端应用")).font(.subheadline).foregroundStyle(.secondary)
            }
            .frame(maxWidth: .infinity)
            .listRowBackground(Color.clear)

            Section(L("支持与反馈")) {
                Button(action: rateApp) {
                    ProfileRow(icon: .rating, title: L("好评支持"), subtitle: L("在应用商店给我们打个分"))
                }
                Button { open(WebLinks.website) } label: {
                    ProfileRow(icon: .website, title: L("官方网站"), subtitle: "crane.aurvis.com.cn")
                }
                Button(action: openMail) {
                    ProfileRow(icon: .mail, title: L("邮件联系"), subtitle: container.config.supportEmail)
                }
                NavigationLink { FeedbackView() } label: {
                    ProfileRow(icon: .feedback, title: L("意见反馈"), subtitle: L("描述问题，我们会跟进处理"))
                }
            }

            Section(L("法律与合规")) {
                ForEach(WebLinks.legalDocuments) { document in
                    Button {
                        if let url = WebLinks.legalURL(document) {
                            legalSheet = WebSheetItem(title: document.title, url: url)
                        } else {
                            showsLinkFailure = true
                        }
                    } label: {
                        ProfileRow(icon: .legal(document.slug), title: document.title)
                    }
                }
            }
            filingFooter.listRowBackground(Color.clear)
        }
        .listStyle(.insetGrouped)
        .navigationTitle(L("关于我们"))
        .navigationBarTitleDisplayMode(.inline)
        .sheet(item: $legalSheet) { WebSheet(item: $0) }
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

    private var filingFooter: some View {
        VStack(spacing: 2) {
            if let license = container.config.icpLicense {
                filingLine(license) { open(WebLinks.icpQuery) }
            }
            if container.config.policeCode.wholeMatch(of: /[0-9]+/) != nil {
                filingLine(container.config.policeRecord) { open(WebLinks.policeQuery) }
            }

            Text(L("© 2026 CraneStarter · 保留所有权利"))
                .font(.footnote)
                .foregroundStyle(.secondary)
                .padding(.top, 6)
        }
        .frame(maxWidth: .infinity)
        .padding(.top, 4)
    }

    private func filingLine(_ text: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(text)
                .font(.footnote)
                .foregroundStyle(.secondary)
                .padding(.horizontal, 8)
                .frame(minHeight: 44)
                .contentShape(Rectangle())
        }
        .buttonStyle(.borderless)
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
