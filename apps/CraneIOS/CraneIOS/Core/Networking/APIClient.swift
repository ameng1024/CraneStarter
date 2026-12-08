//
//  APIClient.swift
//  CraneStarter
//

import Foundation
import OSLog

/// 线程安全的网络客户端。业务层只依赖 `send` 两个方法。
actor APIClient {
    private let baseURL: URL
    private let session: URLSession
    private let tokenProvider: @Sendable () async -> String?

    init(
        baseURL: URL,
        session: URLSession = .shared,
        tokenProvider: @escaping @Sendable () async -> String? = { nil }
    ) {
        self.baseURL = baseURL
        self.session = session
        self.tokenProvider = tokenProvider
    }

    /// 解码标准响应信封，`code != 0` 抛业务错误。
    func send<Value: Decodable & Sendable>(
        _ endpoint: Endpoint,
        as type: Value.Type = Value.self
    ) async throws -> Value {
        let data = try await perform(endpoint)
        let envelope: APIEnvelope<Value>
        do {
            envelope = try JSONCoding.makeDecoder().decode(APIEnvelope<Value>.self, from: data)
        } catch {
            AppLog.network.error("Decode failed: \(error.localizedDescription, privacy: .public)")
            throw APIError.decoding(error.localizedDescription)
        }
        guard envelope.code == 0 else {
            throw APIError.business(code: envelope.code, message: envelope.message)
        }
        guard let payload = envelope.data else {
            throw APIError.decoding(String(localized: "响应缺少 data"))
        }
        return payload
    }

    /// 不关心响应体的写操作。
    func send(_ endpoint: Endpoint) async throws {
        let data = try await perform(endpoint)
        let envelope: APIEnvelope<EmptyPayload>
        do {
            envelope = try JSONCoding.makeDecoder().decode(APIEnvelope<EmptyPayload>.self, from: data)
        } catch {
            throw APIError.decoding(error.localizedDescription)
        }
        guard envelope.code == 0 else {
            throw APIError.business(code: envelope.code, message: envelope.message)
        }
    }

    private func perform(_ endpoint: Endpoint) async throws -> Data {
        guard let url = endpoint.makeURL(baseURL: baseURL) else {
            throw APIError.invalidURL
        }

        var request = URLRequest(url: url)
        request.httpMethod = endpoint.method.rawValue
        request.timeoutInterval = 30
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        if let body = endpoint.body {
            request.httpBody = body
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        }
        for (field, value) in endpoint.headers {
            request.setValue(value, forHTTPHeaderField: field)
        }
        if let token = await tokenProvider(), !token.isEmpty {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }

        let startedAt = Date()
        do {
            let (data, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else {
                throw APIError.transport(String(localized: "无效的服务器响应"))
            }
            let elapsed = Date().timeIntervalSince(startedAt)
            AppLog.network.debug(
                "\(endpoint.method.rawValue, privacy: .public) \(url.path, privacy: .public) -> \(http.statusCode) \(elapsed, format: .fixed(precision: 2))s"
            )
            switch http.statusCode {
            case 200..<300:
                return data
            case 401:
                throw APIError.unauthorized
            default:
                throw APIError.http(
                    status: http.statusCode,
                    message: Self.serverMessage(from: data)
                )
            }
        } catch let error as APIError {
            throw error
        } catch let error as URLError where error.code == .cancelled {
            throw APIError.cancelled
        } catch {
            AppLog.network.error("Transport failed: \(error.localizedDescription, privacy: .public)")
            throw APIError.transport(error.localizedDescription)
        }
    }

    private static func serverMessage(from data: Data) -> String? {
        struct ErrorBody: Decodable { let message: String? }
        return try? JSONCoding.makeDecoder().decode(ErrorBody.self, from: data).message
    }
}
