//
//  AppContainer.swift
//  CraneStarter
//

import Foundation
import OSLog
import Observation

/// 应用级依赖容器。所有长生命周期对象只在这里创建一次，通过 SwiftUI Environment 下发。
@Observable
final class AppContainer {
    let config: AppConfig
    let settings: SettingsStore
    let session: SessionStore
    let api: APIClient
    let cache: FileCache

    init(config: AppConfig = .current) {
        self.config = config
        settings = SettingsStore()
        session = SessionStore()
        cache = FileCache()

        let baseURL = config.apiBaseURL ?? URL(string: "https://api.invalid")!
        api = APIClient(baseURL: baseURL) { [session] in
            await session.token
        }

        AppLog.app.info(
            "Launched \(config.displayName, privacy: .public) \(config.versionDescription, privacy: .public) [\(config.environment.rawValue, privacy: .public)]"
        )
    }
}
