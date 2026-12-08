//
//  SessionStore.swift
//  CraneStarter
//

import Foundation
import OSLog
import Observation

/// 登录态的唯一来源。网络层通过 tokenProvider 读取，不直接碰 Keychain。
@Observable
final class SessionStore {
    private(set) var token: String?

    private let keychain: KeychainStore

    init(keychain: KeychainStore = .standard) {
        self.keychain = keychain
        token = keychain.read(.accessToken)
    }

    var isSignedIn: Bool {
        token?.isEmpty == false
    }

    func signIn(token: String) {
        self.token = token
        keychain.write(token, for: .accessToken)
        AppLog.app.info("Session signed in")
    }

    func signOut() {
        token = nil
        keychain.write(nil, for: .accessToken)
        AppLog.app.info("Session signed out")
    }
}
