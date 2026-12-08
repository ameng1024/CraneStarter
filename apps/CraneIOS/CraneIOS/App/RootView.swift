//
//  RootView.swift
//  CraneStarter
//

import SwiftUI

/// 四段式导航：能力、组件、业务、我的。
/// 每个 Tab 自带 NavigationStack，互相之间的返回栈不串。
struct RootView: View {
    @Environment(AppContainer.self) private var container

    var body: some View {
        // 语言一变，四个 Tab 的内容整棵重建一次：不需要重启，也不会跳回第一个 Tab。
        let language = container.settings.language

        return TabView {
            Tab(L("能力"), systemImage: "list.bullet") {
                CapabilitiesView().id(language)
            }

            Tab(L("组件"), systemImage: "square.on.square") {
                ComponentsView().id(language)
            }

            Tab(L("业务"), systemImage: "shippingbox") {
                BusinessView().id(language)
            }

            Tab(L("我的"), systemImage: "person.crop.circle") {
                ProfileView().id(language)
            }
        }
        .tint(AppColor.accent)
        .injectingWindowWidth()
    }
}

#Preview {
    RootView()
        .environment(AppContainer())
}
