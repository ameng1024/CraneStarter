//
//  Endpoint.swift
//  CraneStarter
//

import Foundation

nonisolated enum HTTPMethod: String, Sendable {
    case get = "GET"
    case post = "POST"
    case put = "PUT"
    case patch = "PATCH"
    case delete = "DELETE"
}

/// 一次请求的完整描述，不持有任何状态。
nonisolated struct Endpoint: Sendable {
    var path: String
    var method: HTTPMethod = .get
    var query: [String: String] = [:]
    var headers: [String: String] = [:]
    var body: Data?

    static func get(_ path: String, query: [String: String] = [:]) -> Endpoint {
        Endpoint(path: path, query: query)
    }

    static func post(_ path: String, body: some Encodable) throws -> Endpoint {
        Endpoint(path: path, method: .post, body: try JSONCoding.encode(body))
    }

    static func put(_ path: String, body: some Encodable) throws -> Endpoint {
        Endpoint(path: path, method: .put, body: try JSONCoding.encode(body))
    }

    static func delete(_ path: String) -> Endpoint {
        Endpoint(path: path, method: .delete)
    }

    func makeURL(baseURL: URL) -> URL? {
        var url = baseURL.appending(path: path.hasPrefix("/") ? String(path.dropFirst()) : path)
        guard !query.isEmpty else { return url }
        guard var components = URLComponents(url: url, resolvingAgainstBaseURL: false) else {
            return nil
        }
        components.queryItems = query
            .sorted { $0.key < $1.key }
            .map { URLQueryItem(name: $0.key, value: $0.value) }
        url = components.url ?? url
        return url
    }
}
