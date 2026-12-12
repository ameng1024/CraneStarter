//
//  FeedbackView.swift
//  CraneStarter
//

import SwiftUI

/// 反馈请求体，字段与 `POST /api/v1/feedback` 对齐。
private nonisolated struct FeedbackPayload: Encodable, Sendable {
    let content: String
    let contact: String
    let platform: String
    let appVersion: String
}

/// 意见反馈：真表单、真提交。失败保留已填内容，只提示重试。
struct FeedbackView: View {
    @Environment(AppContainer.self) private var container

    @State private var content = ""
    @State private var contact = ""
    @State private var isSubmitting = false
    @State private var showsFailure = false
    @State private var submitted = false

    var body: some View {
        Form {
            if submitted {
                Section {
                    ContentUnavailableView {
                        Label(L("已收到你的反馈"), systemImage: "checkmark.circle.fill")
                            .symbolRenderingMode(.multicolor)
                    } description: {
                        Text(L("我们会尽快处理，需要回复时会通过你留下的联系方式联系你。"))
                    } actions: {
                        Button(L("继续反馈")) {
                            content = ""
                            contact = ""
                            submitted = false
                        }
                        .buttonStyle(.bordered)
                    }
                }
                .listRowBackground(Color.clear)
            } else {
                Section {
                    TextEditor(text: $content)
                        .frame(minHeight: 140)
                        .accessibilityLabel(L("问题描述"))
                        .accessibilityIdentifier("feedback.content")
                        .overlay(alignment: .topLeading) {
                            if content.isEmpty {
                                Text(L("说说遇到的情况、复现步骤和期望结果"))
                                    .foregroundStyle(.tertiary)
                                    .padding(.horizontal, 5)
                                    .padding(.vertical, 8)
                                    .allowsHitTesting(false)
                                    .accessibilityHidden(true)
                            }
                        }
                } header: {
                    Text(L("问题描述"))
                } footer: {
                    Text(L("描述越具体，我们越容易定位问题。"))
                }
                Section(L("联系方式（选填）")) {
                    TextField(L("邮箱或手机号，方便我们回复"), text: $contact)
                        .accessibilityIdentifier("feedback.contact")
                        .textContentType(.emailAddress)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                }
                Section {
                    Button(action: submit) {
                        HStack {
                            if isSubmitting { ProgressView() }
                            Text(isSubmitting ? L("提交中") : L("提交"))
                        }
                        .frame(maxWidth: .infinity)
                    }
                    .disabled(content.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                } footer: {
                    if showsFailure {
                        Text(L("提交失败，请检查网络后重试。")).foregroundStyle(.red)
                    }
                }
            }
        }
        .disabled(isSubmitting)
        .scrollDismissesKeyboard(.interactively)
        .navigationTitle(L("意见反馈"))
        .navigationBarTitleDisplayMode(.inline)
    }

    private func submit() {
        isSubmitting = true
        showsFailure = false

        let payload = FeedbackPayload(
            content: content.trimmingCharacters(in: .whitespacesAndNewlines),
            contact: contact.trimmingCharacters(in: .whitespacesAndNewlines),
            platform: "ios",
            appVersion: container.config.versionDescription
        )

        Task {
            do {
                let endpoint = try Endpoint.post("/api/v1/feedback", body: payload)
                try await container.api.send(endpoint)
                submitted = true
            } catch {
                showsFailure = true
            }
            isSubmitting = false
        }
    }
}

#Preview {
    NavigationStack {
        FeedbackView()
            .environment(AppContainer())
    }
}
