//
//  AppConfig.swift
//  CraneStarter
//

import Foundation

/// 编译期与 Info.plist 注入的运行环境配置。
/// 新项目只需要改 `APIBaseURL` 和 `AppEnvironment` 两个自定义键。
nonisolated struct AppConfig: Sendable {
    enum Environment: String, Sendable {
        case debug
        case staging
        case release

        var title: String {
            switch self {
            case .debug: L("开发环境")
            case .staging: L("预发环境")
            case .release: L("正式环境")
            }
        }
    }

    let environment: Environment
    let apiBaseURL: URL?
    let displayName: String
    let version: String
    let buildNumber: String
    let bundleIdentifier: String
    /// 客服邮箱。帮助中心与反馈页共用，上线前改 Info.plist 的 SupportEmail。
    let supportEmail: String

    static let current = AppConfig(bundle: .main)

    init(bundle: Bundle) {
        let info = bundle.infoDictionary ?? [:]

        let rawEnvironment = (info["AppEnvironment"] as? String)?
            .trimmingCharacters(in: .whitespacesAndNewlines)
        environment = rawEnvironment.flatMap(Environment.init(rawValue:)) ?? Self.fallbackEnvironment

        let rawBaseURL = (info["APIBaseURL"] as? String)?
            .trimmingCharacters(in: .whitespacesAndNewlines)
        if let rawBaseURL, !rawBaseURL.isEmpty {
            apiBaseURL = URL(string: rawBaseURL)
        } else {
            apiBaseURL = nil
        }

        displayName = (info["CFBundleDisplayName"] as? String)
            ?? (info["CFBundleName"] as? String)
            ?? "CraneStarter"
        version = (info["CFBundleShortVersionString"] as? String) ?? "0.0.0"
        buildNumber = (info["CFBundleVersion"] as? String) ?? "0"
        bundleIdentifier = bundle.bundleIdentifier ?? "unknown"
        supportEmail = (info["SupportEmail"] as? String)
            .flatMap { $0.isEmpty ? nil : $0 }
            ?? "support@example.com"
    }

    var apiHostDescription: String {
        apiBaseURL?.absoluteString ?? L("未配置")
    }

    var versionDescription: String {
        "\(version) (\(buildNumber))"
    }

    private static var fallbackEnvironment: Environment {
        #if DEBUG
        .debug
        #else
        .release
        #endif
    }
}
