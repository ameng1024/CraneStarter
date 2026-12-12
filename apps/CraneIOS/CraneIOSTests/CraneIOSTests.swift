//
//  CraneIOSTests.swift
//  CraneStarter
//

import Foundation
import Testing
@testable import CraneIOS

struct EndpointTests {
    @Test
    func buildsURLWithQuery() throws {
        let endpoint = Endpoint.get("/api/v1/users", query: ["page": "2", "q": "crane"])
        let url = try #require(endpoint.makeURL(baseURL: URL(string: "https://example.com")!))

        #expect(url.path == "/api/v1/users")
        #expect(url.query?.contains("page=2") == true)
        #expect(url.query?.contains("q=crane") == true)
    }

    @Test
    func encodesSnakeCaseBody() throws {
        struct Payload: Encodable {
            let displayName: String
        }

        let endpoint = try Endpoint.post("/api/v1/users", body: Payload(displayName: "Crane"))
        let body = try #require(endpoint.body)
        let object = try #require(
            try JSONSerialization.jsonObject(with: body) as? [String: String]
        )

        #expect(object["display_name"] == "Crane")
        #expect(endpoint.method == .post)
    }
}

struct APIEnvelopeTests {
    private struct Payload: Decodable, Sendable {
        let id: Int
        let displayName: String
    }

    @Test
    func decodesEnvelope() throws {
        let data = Data(
            #"{"code":0,"message":"success","data":{"id":7,"display_name":"Crane"}}"#.utf8
        )

        let envelope = try JSONCoding.makeDecoder().decode(APIEnvelope<Payload>.self, from: data)

        #expect(envelope.code == 0)
        #expect(envelope.data?.id == 7)
        #expect(envelope.data?.displayName == "Crane")
    }
}

struct APIErrorTests {
    @Test
    func retryPolicy() {
        #expect(APIError.transport("timeout").isRetryable)
        #expect(APIError.http(status: 503, message: nil).isRetryable)
        #expect(!APIError.http(status: 404, message: nil).isRetryable)
        #expect(!APIError.business(code: 1001, message: "no").isRetryable)
        #expect(!APIError.unauthorized.isRetryable)
    }
}

struct AppLocalizationTests {
    @Test
    func followsTheAppLanguageSetting() {
        let defaults = UserDefaults.standard
        let original = defaults.string(forKey: "settings.language")
        defer {
            if let original {
                defaults.set(original, forKey: "settings.language")
            } else {
                defaults.removeObject(forKey: "settings.language")
            }
        }

        defaults.set("english", forKey: "settings.language")
        #expect(L("能力") == "Capabilities")
        #expect(L("核心") == "Core")

        defaults.set("simplifiedChinese", forKey: "settings.language")
        #expect(L("能力") == "能力")

        defaults.set("system", forKey: "settings.language")
        #expect(!L("能力").isEmpty)
    }
}

struct AppUpdateCheckTests {
    @Test
    func decodesSnakeCasePayload() throws {
        let data = Data(
            #"{"platform":"ios","current_version":"1.0","configured":true,"enabled":true,"force_update":true,"has_update":true,"min_version":"1.2.0","latest_version":"1.3.0","download_url":"https://apps.apple.com/app/id123456","release_note":"修复问题"}"#.utf8
        )

        let check = try JSONCoding.makeDecoder().decode(AppUpdateCheck.self, from: data)

        #expect(check.platform == "ios")
        #expect(check.forceUpdate)
        #expect(check.minVersion == "1.2.0")
        #expect(check.latestVersion == "1.3.0")
        #expect(check.downloadUrl == "https://apps.apple.com/app/id123456")
        #expect(check.needsPrompt)
    }

    @Test
    func disabledPolicyNeverPrompts() {
        let check = makeCheck(enabled: false, forceUpdate: true, hasUpdate: true)

        #expect(!check.needsPrompt)
    }

    @Test
    func emptyLatestVersionFallsBackToMinimum() {
        let check = makeCheck(latestVersion: "")

        #expect(check.displayLatestVersion == "1.2.0")
    }
}

@MainActor
struct AppUpdateCenterTests {
    @Test
    func silentCheckShowsOptionalPrompt() async {
        let check = makeCheck(forceUpdate: false, hasUpdate: true)
        let center = AppUpdateCenter(currentVersion: "1.0") { _ in check }

        let outcome = await center.check()

        #expect(outcome == .none)
        #expect(center.prompt == check)
    }

    @Test
    func optionalPromptCanBeDismissed() async {
        let center = AppUpdateCenter(currentVersion: "1.0") { _ in
            makeCheck(forceUpdate: false, hasUpdate: true)
        }
        await center.check()

        center.dismissPrompt()

        #expect(center.prompt == nil)
    }

    @Test
    func forcePromptIgnoresDismissal() async {
        let center = AppUpdateCenter(currentVersion: "1.0") { _ in
            makeCheck(forceUpdate: true, hasUpdate: true)
        }
        await center.check()

        center.dismissPrompt()

        #expect(center.prompt?.forceUpdate == true)
    }

    @Test
    func manualCheckReportsUpToDate() async {
        let center = AppUpdateCenter(currentVersion: "1.0") { _ in
            makeCheck(enabled: false, forceUpdate: false, hasUpdate: false)
        }

        let outcome = await center.check(manual: true)

        #expect(outcome == .upToDate)
        #expect(center.prompt == nil)
    }

    @Test
    func manualCheckSurfacesFailure() async {
        let center = AppUpdateCenter(currentVersion: "1.0") { _ in
            throw StubUpdateError()
        }

        let outcome = await center.check(manual: true)

        #expect(outcome == .failed("网络未连接"))
    }

    @Test
    func silentCheckSwallowsFailure() async {
        let center = AppUpdateCenter(currentVersion: "1.0") { _ in
            throw StubUpdateError()
        }

        let outcome = await center.check()

        #expect(outcome == .none)
        #expect(center.prompt == nil)
    }

    @Test
    func sendsCurrentVersionToChecker() async {
        let checker = StubChecker(result: .success(makeCheck()))
        let center = AppUpdateCenter(currentVersion: "1.0") { version in
            try await checker.check(version: version)
        }

        await center.check()
        let version = await checker.lastVersion

        #expect(version == "1.0")
    }
}

private struct StubUpdateError: LocalizedError {
    var errorDescription: String? { "网络未连接" }
}

private actor StubChecker {
    let result: Result<AppUpdateCheck, StubUpdateError>
    private(set) var lastVersion: String?

    init(result: Result<AppUpdateCheck, StubUpdateError>) {
        self.result = result
    }

    func check(version: String) async throws -> AppUpdateCheck {
        lastVersion = version
        return try result.get()
    }
}

private func makeCheck(
    enabled: Bool = true,
    forceUpdate: Bool = false,
    hasUpdate: Bool = true,
    latestVersion: String = "1.3.0"
) -> AppUpdateCheck {
    AppUpdateCheck(
        platform: "ios",
        currentVersion: "1.0",
        configured: true,
        enabled: enabled,
        forceUpdate: forceUpdate,
        hasUpdate: hasUpdate,
        minVersion: "1.2.0",
        latestVersion: latestVersion,
        downloadUrl: "https://apps.apple.com/app/id123456",
        releaseNote: "修复已知问题"
    )
}

/// 表单校验口径：与后端 binding 对齐，前端只是提前拦一层。
struct AuthValidationTests {
    @Test
    func loginResponsesUseTheSharedSnakeCaseDecoder() throws {
        let decoder = JSONCoding.makeDecoder()
        let login = Data(#"{"token":"fixture","user_id":"42","username":"crane1","nickname":"test","phone":"","role":"user"}"#.utf8)
        let session = try decoder.decode(AuthSession.self, from: login)
        #expect(session.userId == "42")
        let code = try decoder.decode(CodeTicket.self, from: Data(#"{"expires_in":600,"debug_code":"123456"}"#.utf8))
        #expect(code.expiresIn == 600)
        #expect(code.debugCode == "123456")
    }


    @Test
    func usernameRules() {
        #expect(AuthValidation.usernameIssue("abc") != nil)
        #expect(AuthValidation.usernameIssue("abc123") == nil)
        #expect(AuthValidation.usernameIssue("abc 123") != nil)
        #expect(AuthValidation.usernameIssue(String(repeating: "a", count: 21)) != nil)
    }

    @Test
    func accountRoutesByAtSign() {
        #expect(AuthValidation.accountIssue("demo@example.com") == nil)
        #expect(AuthValidation.accountIssue("demo@example") != nil)
        #expect(AuthValidation.accountIssue("demo") != nil)
        #expect(AuthValidation.accountIssue("goodname") == nil)
    }

    @Test
    func passwordRules() {
        #expect(AuthValidation.loginPasswordIssue("12345") != nil)
        #expect(AuthValidation.loginPasswordIssue("123456") == nil)
    }

    @Test
    func phoneAndCodeRules() {
        #expect(AuthValidation.phoneIssue("13800138000") == nil)
        #expect(AuthValidation.phoneIssue("12800138000") != nil)
        #expect(AuthValidation.phoneIssue("1380013800") != nil)
        #expect(AuthValidation.codeIssue("123456") == nil)
        #expect(AuthValidation.codeIssue("12345") != nil)
        #expect(AuthValidation.codeIssue("12345a") != nil)
    }
}
