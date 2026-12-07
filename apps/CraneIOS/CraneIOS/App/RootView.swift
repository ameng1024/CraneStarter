//
//  RootView.swift
//  CraneKit
//

import SwiftUI

struct RootView: View {
    var body: some View {
        TabView {
            Tab("首页", systemImage: "house") {
                HomeView()
            }

            Tab("设置", systemImage: "gearshape") {
                SettingsView()
            }
        }
        .tint(AppColor.accent)
    }
}

#Preview {
    RootView()
        .environment(AppContainer())
}
