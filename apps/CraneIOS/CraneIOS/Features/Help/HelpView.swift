//
//  HelpView.swift
//  CraneStarter
//

import SwiftUI

/// 帮助中心：常见问题就地展开，最后给一个能直接发邮件的联系入口。
struct HelpView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.openURL) private var openURL

    @State private var expandedIndex: Int?

    private var faqs: [(question: LocalizedStringKey, answer: LocalizedStringKey)] {
        [
            ("怎么切换深色模式和界面语言？", "在「我的 → 设置」里可以切换主题和语言，选择会保存在本机，下次打开自动生效。"),
            ("换手机后数据还在吗？", "本地缓存和偏好设置存在当前设备上，换设备不会带过去；登录后由服务端同步的数据不受影响。"),
            ("问题反馈多久会有回复？", "一般 1–2 个工作日内处理。留下联系方式的问题会优先回复，也可以直接用下面的邮箱联系。"),
        ]
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                faqSection
                contactSection
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle("帮助中心")
        .navigationBarTitleDisplayMode(.inline)
    }

    private var faqSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: "常见问题")

            CraneCard(padding: 0) {
                VStack(spacing: 0) {
                    ForEach(Array(faqs.enumerated()), id: \.offset) { index, faq in
                        faqRow(index: index, question: faq.question, answer: faq.answer)

                        if index < faqs.count - 1 {
                            Divider()
                                .overlay(AppColor.separator)
                                .padding(.leading, AppMetrics.cardPadding)
                        }
                    }
                }
                .padding(.vertical, 2)
            }
        }
    }

    private func faqRow(index: Int, question: LocalizedStringKey, answer: LocalizedStringKey) -> some View {
        let isExpanded = expandedIndex == index

        return Button {
            withAnimation(.snappy(duration: 0.2)) {
                expandedIndex = isExpanded ? nil : index
            }
        } label: {
            VStack(alignment: .leading, spacing: 8) {
                HStack(alignment: .center, spacing: 10) {
                    Text(question)
                        .font(AppFont.body(size: 15))
                        .foregroundStyle(AppColor.textPrimary)
                        .multilineTextAlignment(.leading)

                    Spacer(minLength: 8)

                    Image(systemName: isExpanded ? "chevron.down" : "chevron.right")
                        .font(.system(size: 12, weight: .semibold))
                        .foregroundStyle(AppColor.textTertiary)
                }

                if isExpanded {
                    Text(answer)
                        .font(AppFont.callout())
                        .foregroundStyle(AppColor.textSecondary)
                        .multilineTextAlignment(.leading)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            .padding(.horizontal, AppMetrics.cardPadding)
            .padding(.vertical, 14)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private var contactSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: "联系我们")

            CraneCard(padding: 0) {
                Button {
                    openMail()
                } label: {
                    HStack(spacing: 12) {
                        SettingsRow(
                            icon: "envelope",
                            title: "邮件联系",
                            subtitle: container.config.supportEmail,
                            tint: AppColor.warning
                        )
                        Spacer(minLength: 8)
                        Image(systemName: "chevron.right")
                            .font(.system(size: 12, weight: .semibold))
                            .foregroundStyle(AppColor.textTertiary)
                    }
                    .padding(.horizontal, AppMetrics.cardPadding)
                    .padding(.vertical, 12)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
        }
    }

    private func openMail() {
        let email = container.config.supportEmail
        let subject = L("使用问题反馈")
            .addingPercentEncoding(withAllowedCharacters: .urlQueryAllowed) ?? ""
        guard let url = URL(string: "mailto:\(email)?subject=\(subject)") else { return }
        openURL(url)
    }
}

#Preview {
    NavigationStack {
        HelpView()
            .environment(AppContainer())
    }
}
