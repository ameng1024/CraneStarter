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
            onUnauthorized: { [session] token in
                // 任一接口 401 都走这里：清 Token，根视图弹「登录已失效」。
                await MainActor.run { if session.token == token { session.expire() } }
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

    /// 本机先退出，下线与会话撤销只使用刚才的凭据。
    func signOut() async {
        guard let token = session.token else { return }
        session.signOut()
        await presence.offline(token: token)
        try? await api.sendExit(Endpoint(path: "/api/v1/auth/logout", method: .post), token: token)
    }
}
