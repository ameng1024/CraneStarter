//
//  RootView.swift
//  CraneStarter
//

import SwiftUI

struct RootView: View {
    var body: some View {
        TabView {
            Tab("首页", systemImage: "house") {
                HomeView()
            }

            Tab("我的", systemImage: "person.crop.circle") {
                ProfileView()
            }
        }
        .tint(AppColor.accent)
    }
}

#Preview {
    RootView()
        .environment(AppContainer())
}
