//
//  AppUpdateCenter.swift
//  CraneStarter
//

import Foundation
import Observation

/// `GET /api/v1/app/version/check` 的返回体，字段与后端 dto 对齐。
nonisolated struct AppUpdateCheck: Decodable, Sendable, Equatable {
    let platform: String
    let currentVersion: String
    let configured: Bool
    let enabled: Bool
    let forceUpdate: Bool
    let hasUpdate: Bool
    let minVersion: String
    let latestVersion: String
    let downloadUrl: String
    let releaseNote: String

    /// APIClient 统一使用 convertFromSnakeCase，属性名不再手写 CodingKeys。

    /// 只有开启了版本策略且确实低于最新版本时才打扰用户。
    var needsPrompt: Bool {
        enabled && (forceUpdate || hasUpdate)
    }

    /// 服务端没配最新版本时，用最低版本兜底展示。
    var displayLatestVersion: String {
        latestVersion.isEmpty ? minVersion : latestVersion
    }
}

/// 设置页手动检查的结果。
nonisolated enum ManualUpdateOutcome: Equatable, Sendable {
    case none
    case upToDate
    case failed(String)
}

/// 版本策略的应用级状态：启动静默检查一次，设置页手动检查复用同一实例。
/// 弹不弹、是否强制由服务端算好，客户端不再自己比版本号。
@MainActor
@Observable
final class AppUpdateCenter {
    typealias Checker = @Sendable (_ version: String) async throws -> AppUpdateCheck

    private let checker: Checker
    private let currentVersion: String

    private(set) var prompt: AppUpdateCheck?
    private(set) var isChecking = false

    init(currentVersion: String, checker: @escaping Checker) {
        self.currentVersion = currentVersion
        self.checker = checker
    }

    @discardableResult
    func check(manual: Bool = false) async -> ManualUpdateOutcome {
        guard !isChecking else { return .none }
        isChecking = true
        defer { isChecking = false }

        do {
            let result = try await checker(currentVersion)
            if result.needsPrompt {
                prompt = result
                return .none
            }
            // 策略关闭或已是最新时，清掉可能残留的旧提示。
            prompt = nil
            return manual ? .upToDate : .none
        } catch is CancellationError {
            return .none
        } catch {
            guard manual else { return .none }
            return .failed(error.localizedDescription)
        }
    }

    /// 强制更新时忽略关闭请求。
    func dismissPrompt() {
        guard prompt?.forceUpdate != true else { return }
        prompt = nil
    }
}

/// 只负责拼请求；放在单独类型里，AppContainer 里不需要写 URL 细节。
nonisolated struct AppUpdateRepository: Sendable {
    let api: APIClient

    func check(version: String) async throws -> AppUpdateCheck {
        try await api.send(
            .get(
                "/api/v1/app/version/check",
                query: ["platform": "ios", "version": version]
            ),
            as: AppUpdateCheck.self
        )
    }
}
