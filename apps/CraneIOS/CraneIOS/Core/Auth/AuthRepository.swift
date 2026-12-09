//
//  AuthRepository.swift
//  CraneStarter
//

import Foundation

/// 账号接口：登录、退出。Token 由 SessionStore 保存，这里只负责网络。
nonisolated struct AuthRepository {
    private let api: APIClient

    init(api: APIClient) {
        self.api = api
    }

    /// 手机端按普通用户登录，`audience = web` 才不会被后台的系统账号校验拦下。
    func login(account: String, password: String) async throws -> AuthSession {
        let payload = LoginRequest(
            type: "account",
            audience: "web",
            username: account.trimmingCharacters(in: .whitespaces),
            password: password
        )
        return try await api.send(
            try Endpoint.post("/api/v1/auth/login", body: payload),
            as: AuthSession.self
        )
    }
}

/// 后端登录返回：除了 Token 还带用户信息，这里只关心 Token。
nonisolated struct AuthSession: Decodable, Sendable {
    let token: String
}

private nonisolated struct LoginRequest: Encodable {
    let type: String
    let audience: String
    let username: String
    let password: String
}
