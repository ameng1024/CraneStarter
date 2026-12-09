//
//  RootView.swift
//  CraneStarter
//

import SwiftUI

/// 四段式导航：能力、组件、业务、我的。
/// 每个 Tab 自带 NavigationStack，互相之间的返回栈不串。
struct RootView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.scenePhase) private var scenePhase

    var body: some View {
        // 语言一变，四个 Tab 的内容整棵重建一次：不需要重启，也不会跳回第一个 Tab。
        let language = container.settings.language

        return ZStack {
            TabView {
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
            .accessibilityHidden(container.updates.prompt != nil)

            if let prompt = container.updates.prompt {
                AppUpdateDialog(update: prompt) {
                    container.updates.dismissPrompt()
                }
                .transition(.opacity)
                .zIndex(10)
            }
        }
        .animation(.easeInOut(duration: 0.2), value: container.updates.prompt != nil)
        .task {
            // 启动静默检查一次；失败不打扰用户，设置页仍可手动重试。
            await container.updates.check()
        }
        .task {
            // 在线状态：进入前台立即心跳一次，之后每 30s 一次
            container.presence.start()
        }
        .onChange(of: scenePhase) { _, phase in
            switch phase {
            case .active:
                container.presence.start()
            case .inactive, .background:
                container.presence.stop()
            @unknown default:
                break
            }
        }
    }
}

#Preview {
    RootView()
        .environment(AppContainer())
}
