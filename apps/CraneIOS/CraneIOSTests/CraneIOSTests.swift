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
