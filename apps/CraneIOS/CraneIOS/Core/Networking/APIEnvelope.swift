//
//  APIEnvelope.swift
//  CraneStarter
//

import Foundation

/// 与 services/gin-template 对齐的统一响应结构。
nonisolated struct APIEnvelope<Value: Decodable & Sendable>: Decodable, Sendable {
    let code: Int
    let message: String
    let data: Value?
}

/// 无响应体的接口用它占位。
nonisolated struct EmptyPayload: Decodable, Sendable {
    init() {}
}
