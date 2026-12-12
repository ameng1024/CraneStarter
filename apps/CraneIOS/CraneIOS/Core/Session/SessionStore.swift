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
    /// 登录后展示用的昵称 / 手机号；只用于界面，不参与鉴权。
    private(set) var displayName: String?
    /// 服务端拒绝 Token（401）时置为 true，由根视图弹一次提示。
    private(set) var expiredNotice = false

    private let keychain: KeychainStore
    private let displayNameKey = "session.displayName"

    init(keychain: KeychainStore = .standard) {
        self.keychain = keychain
        token = keychain.read(.accessToken)
        displayName = UserDefaults.standard.string(forKey: displayNameKey)
    }

    var isSignedIn: Bool {
        token?.isEmpty == false
    }

    func signIn(token: String, displayName: String? = nil) {
        self.token = token
        keychain.write(token, for: .accessToken)

        let trimmed = displayName?.trimmingCharacters(in: .whitespacesAndNewlines)
        self.displayName = (trimmed?.isEmpty == false) ? trimmed : nil
        UserDefaults.standard.set(self.displayName, forKey: displayNameKey)

        AppLog.app.info("Session signed in")
    }

    /// 401：Token 已失效。清掉本机登录态并提示一次。
    func expire() {
        guard isSignedIn else { return }
        signOut()
        expiredNotice = true
        AppLog.app.info("Session expired by server")
    }

    func dismissExpiredNotice() {
        expiredNotice = false
    }

    func signOut() {
        token = nil
        keychain.write(nil, for: .accessToken)
        displayName = nil
        UserDefaults.standard.removeObject(forKey: displayNameKey)
        AppLog.app.info("Session signed out")
    }
}
