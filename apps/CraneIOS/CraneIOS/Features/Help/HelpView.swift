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

    private var faqs: [(icon: ProfileIcon, question: String, answer: String)] {
        [
            (.theme, L("怎么切换深色模式和界面语言？"), L("在「我的 → 设置」里可以切换主题和语言，选择会保存在本机，下次打开自动生效。")),
            (.device, L("换手机后数据还在吗？"), L("本地缓存和偏好设置存在当前设备上，换设备不会带过去；登录后由服务端同步的数据不受影响。")),
            (.reply, L("问题反馈多久会有回复？"), L("一般 1–2 个工作日内处理。留下联系方式的问题会优先回复，也可以直接用下面的邮箱联系。")),
        ]
    }

    var body: some View {
        List {
            Section(L("常见问题")) {
                ForEach(Array(faqs.enumerated()), id: \.offset) { index, faq in
                    DisclosureGroup(isExpanded: Binding(
                        get: { expandedIndex == index },
                        set: { expandedIndex = $0 ? index : nil }
                    )) {
                        Text(faq.answer)
                            .foregroundStyle(.secondary)
                            .fixedSize(horizontal: false, vertical: true)
                    } label: {
                        ProfileRow(icon: faq.icon, title: faq.question)
                    }
                }
            }
            Section(L("联系我们")) {
                Button(action: openMail) {
                    ProfileRow(icon: .mail, title: L("邮件联系"), subtitle: container.config.supportEmail)
                }
            }
        }
        .listStyle(.insetGrouped)
        .navigationTitle(L("帮助中心"))
        .navigationBarTitleDisplayMode(.inline)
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
