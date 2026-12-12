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
    let updates: AppUpdateCenter
    let presence: PresenceReporter
    let auth: AuthRepository

    init(config: AppConfig = .current) {
        self.config = config
        settings = SettingsStore()
        session = SessionStore()
        cache = FileCache()

        let baseURL = config.apiBaseURL ?? URL(string: "https://api.invalid")!
        let apiClient = APIClient(
            baseURL: baseURL,
            tokenProvider: { [session] in await session.token },
            onUnauthorized: { [session] in
                // 任一接口 401 都走这里：清 Token，根视图弹「登录已失效」。
                await MainActor.run { session.expire() }
            }
        )
        api = apiClient
        updates = AppUpdateCenter(currentVersion: config.version) { version in
            try await AppUpdateRepository(api: apiClient).check(version: version)
        }
        presence = PresenceReporter(api: apiClient, session: session, config: config)
        auth = AuthRepository(api: apiClient)

        AppLog.app.info(
            "Launched \(config.displayName, privacy: .public) \(config.versionDescription, privacy: .public) [\(config.environment.rawValue, privacy: .public)]"
        )
    }

    /// 退出登录：先让后台把本设备标离线，再清本地 Token。
    /// 下线失败不阻塞退出，服务端 90s TTL 到期后同样会消失。
    func signOut() async {
        await presence.offline()
        session.signOut()
    }
}
