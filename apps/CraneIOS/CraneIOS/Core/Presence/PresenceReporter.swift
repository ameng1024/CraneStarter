//
//  PresenceReporter.swift
//  CraneStarter
//

import Foundation
import OSLog
import UIKit

/// 在线状态上报：前台每 30s 一次心跳，退到后台停止，退出登录主动下线。
///
/// 服务端 TTL 90s，进程被杀或断网都不会留假在线，所以不需要断线检测；
/// 单次失败只吞掉错误，下一个周期自动重试。未登录时整段跳过。
final class PresenceReporter {
    private let api: APIClient
    private let session: SessionStore
    private let config: AppConfig
    private let deviceID: String
    private var task: Task<Void, Never>?

    private static let deviceKey = "presence_device_id"
    private static let interval: Duration = .seconds(30)

    init(api: APIClient, session: SessionStore, config: AppConfig) {
        self.api = api
        self.session = session
        self.config = config

        if let saved = UserDefaults.standard.string(forKey: Self.deviceKey), !saved.isEmpty {
            deviceID = saved
        } else {
            // 首次启动生成一次，卸载重装才会变，对应后台「同一设备的一条在线会话」
            let generated = UUID().uuidString
            UserDefaults.standard.set(generated, forKey: Self.deviceKey)
            deviceID = generated
        }
    }

    /// 前台启动：立即上报一次，之后按间隔循环。重复调用不会叠任务。
    func start() {
        guard task == nil else { return }
        task = Task { [weak self] in
            while !Task.isCancelled {
                await self?.beat()
                try? await Task.sleep(for: Self.interval)
            }
        }
    }

    /// 切后台时停掉循环，服务端 90s 后自然判离线。
    func stop() {
        task?.cancel()
        task = nil
    }

    /// 供同步的退出登录流程调用：后台异步下线，不阻塞界面。
    func offlineSoon() {
        guard let token = session.token else { return }
        Task { await offline(token: token) }
    }

    /// 登录成功后立刻补一次，不等下一个 30s。
    func beat() async {
        guard session.isSignedIn else { return }
        let payload = HeartbeatPayload(
            deviceID: deviceID,
            platform: "ios",
            appVersion: config.version,
            osVersion: UIDevice.current.systemVersion,
            channel: config.environment.rawValue
        )
        do {
            try await api.send(try Endpoint.post("/api/v1/presence/heartbeat", body: payload))
        } catch {
            AppLog.network.debug("Presence heartbeat skipped: \(error.localizedDescription, privacy: .public)")
        }
    }

    /// 退出登录前调用：让后台立刻把本设备标为离线。失败不阻塞退出。
    func offline(token: String) async {
        let payload = OfflinePayload(deviceID: deviceID)
        do {
            try await api.sendExit(try Endpoint.post("/api/v1/presence/offline", body: payload), token: token)
        } catch {
            AppLog.network.debug("Presence offline skipped: \(error.localizedDescription, privacy: .public)")
        }
    }

    private struct HeartbeatPayload: Encodable {
        let deviceID: String
        let platform: String
        let appVersion: String
        let osVersion: String
        let channel: String

        enum CodingKeys: String, CodingKey {
            case deviceID = "device_id"
            case platform
            case appVersion = "app_version"
            case osVersion = "os_version"
            case channel
        }
    }

    private struct OfflinePayload: Encodable {
        let deviceID: String

        enum CodingKeys: String, CodingKey {
            case deviceID = "device_id"
        }
    }
}
