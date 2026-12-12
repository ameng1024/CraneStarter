//
//  AuthRepository.swift
//  CraneStarter
//

import Foundation

/// 账号接口：只服务登录。注册、找回密码在官网完成，原生端不调这些接口。
/// Token 由 SessionStore 保存，这里只负责网络与请求体拼装。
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
            username: account.trimmingCharacters(in: .whitespacesAndNewlines),
            password: password
        )
        return try await api.send(
            try Endpoint.post("/api/v1/auth/login", body: payload),
            as: AuthSession.self
        )
    }

    /// 手机号 + 验证码登录，验证码由 `sendPhoneCode(scene: .login)` 下发。
    func loginByPhone(phone: String, code: String) async throws -> AuthSession {
        let payload = PhoneLoginRequest(
            phone: phone.trimmingCharacters(in: .whitespacesAndNewlines),
            code: code.trimmingCharacters(in: .whitespacesAndNewlines)
        )
        return try await api.send(
            try Endpoint.post("/api/v1/auth/phone/login", body: payload),
            as: AuthSession.self
        )
    }

    /// 发送登录用手机验证码；注册、找回的验证码由官网自己发。
    func sendPhoneCode(phone: String) async throws -> CodeTicket {
        let payload = PhoneCodeRequest(
            phone: phone.trimmingCharacters(in: .whitespacesAndNewlines),
            scene: "login"
        )
        return try await api.send(
            try Endpoint.post("/api/v1/auth/phone/code", body: payload),
            as: CodeTicket.self
        )
    }
}

/// 登录成功后的返回体，与后端 `dto.LoginResponse` 对齐。
nonisolated struct AuthSession: Decodable, Sendable {
    let token: String
    let userId: String
    let username: String
    let nickname: String
    let phone: String
    let role: String

    /// 手机号注册的账号 username 是占位串，优先用昵称、其次手机号。
    var displayName: String {
        [nickname, phone, username].first { !$0.isEmpty } ?? ""
    }

    enum CodingKeys: String, CodingKey {
        case token
        case userId = "user_id"
        case username
        case nickname
        case phone
        case role
    }
}

/// 发码结果。本地没配短信 / SMTP 时后端会在 `debug_code` 里回验证码。
nonisolated struct CodeTicket: Decodable, Sendable {
    let expiresIn: Int?
    let cooldown: Int?
    let debugCode: String?

    enum CodingKeys: String, CodingKey {
        case expiresIn = "expires_in"
        case cooldown
        case debugCode = "debug_code"
    }
}

// MARK: - 请求体

private nonisolated struct LoginRequest: Encodable {
    let type: String
    let audience: String
    let username: String
    let password: String
}

private nonisolated struct PhoneLoginRequest: Encodable {
    let phone: String
    let code: String
}

private nonisolated struct PhoneCodeRequest: Encodable {
    let phone: String
    let scene: String
}

