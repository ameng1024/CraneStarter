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
    /// 备案信息由构建配置提供，ICP 支持含应用后缀的完整备案号。
    let icpCode: String
    let policeCode: String
    /// App Store 数字 ID，上架后填 Info.plist 的 StoreAppID，「好评支持」即可直达评分页。
    let appStoreID: String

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
            ?? "support@aurvis.com.cn"

        icpCode = (info["ICPLicenseCode"] as? String)
            .flatMap { $0.isEmpty ? nil : $0 }
            ?? ""
        policeCode = (info["PoliceRecordCode"] as? String)
            .flatMap { $0.isEmpty ? nil : $0 }
            ?? ""
        appStoreID = (info["StoreAppID"] as? String)
            .flatMap { $0.isEmpty ? nil : $0 }
            ?? ""
    }

    /// 关于我们页脚展示的备案号。
    var icpLicense: String? {
        if icpCode.wholeMatch(of: /浙ICP备[0-9]+号(-[0-9]+[A-Z]?)?/) != nil {
            return icpCode
        }
        guard icpCode.wholeMatch(of: /[0-9]+/) != nil else { return nil }
        return "浙ICP备\(icpCode)号"
    }
    var policeRecord: String { "浙公网安备\(policeCode)号" }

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
