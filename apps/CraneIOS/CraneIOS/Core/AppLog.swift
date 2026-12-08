//
//  AppLog.swift
//  CraneStarter
//

import OSLog

/// 统一日志入口。控制台过滤 subsystem 即可看到本应用全部日志。
nonisolated enum AppLog {
    private static let subsystem = Bundle.main.bundleIdentifier ?? "CraneStarter"

    static let app = Logger(subsystem: subsystem, category: "app")
    static let network = Logger(subsystem: subsystem, category: "network")
    static let storage = Logger(subsystem: subsystem, category: "storage")
    static let ui = Logger(subsystem: subsystem, category: "ui")
}
