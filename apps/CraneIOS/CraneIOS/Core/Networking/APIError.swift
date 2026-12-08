//
//  APIError.swift
//  CraneStarter
//

import Foundation

/// 网络层对上层暴露的唯一错误类型。UI 只需要处理这几种情况。
nonisolated enum APIError: Error, LocalizedError, Sendable {
    case invalidURL
    case transport(String)
    case http(status: Int, message: String?)
    case business(code: Int, message: String)
    case decoding(String)
    case unauthorized
    case cancelled

    var errorDescription: String? {
        switch self {
        case .invalidURL:
            L("接口地址无效")
        case .transport(let message):
            message.isEmpty ? L("网络连接失败") : message
        case .http(let status, let message):
            message ?? "HTTP \(status)"
        case .business(_, let message):
            message.isEmpty ? L("请求失败") : message
        case .decoding:
            L("数据解析失败")
        case .unauthorized:
            L("登录状态已失效")
        case .cancelled:
            L("请求已取消")
        }
    }

    /// 是否值得给用户一个「重试」按钮。
    var isRetryable: Bool {
        switch self {
        case .transport:
            true
        case .http(let status, _):
            status >= 500
        case .invalidURL, .business, .decoding, .unauthorized, .cancelled:
            false
        }
    }
}
