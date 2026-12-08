//
//  CraneIOSApp.swift
//  CraneStarter
//

import SwiftData
import SwiftUI

@main
struct CraneIOSApp: App {
    @State private var container = AppContainer()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(container)
                .preferredColorScheme(container.settings.appearance.colorScheme)
                .environment(\.locale, container.settings.language.locale ?? Locale.current)
                .modelContainer(for: DemoNote.self)
        }
    }
}
