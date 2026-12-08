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
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                if submitted {
                    successCard
                } else {
                    formCard
                    Text(L("反馈会自动附带应用版本与设备平台，方便定位问题。"))
                        .font(AppFont.caption(size: 11))
                        .foregroundStyle(AppColor.textTertiary)
                        .padding(.horizontal, 4)
                }
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 12)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("意见反馈"))
        .navigationBarTitleDisplayMode(.inline)
    }

    private var formCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 12) {
                Text(L("描述越具体，我们越容易定位问题。"))
                    .font(AppFont.callout())
                    .foregroundStyle(AppColor.textSecondary)

                Text(L("问题描述"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)

                ZStack(alignment: .topLeading) {
                    if content.isEmpty {
                        Text(L("说说遇到的情况、复现步骤和期望结果"))
                            .font(AppFont.body(size: 15))
                            .foregroundStyle(AppColor.textTertiary)
                            .padding(.horizontal, 18)
                            .padding(.vertical, 16)
                            .allowsHitTesting(false)
                    }

                    TextEditor(text: $content)
                        .accessibilityIdentifier("feedback.content")
                        .font(AppFont.body(size: 15))
                        .scrollContentBackground(.hidden)
                        .frame(minHeight: 140)
                        .padding(.horizontal, 12)
                        .padding(.vertical, 8)
                }
                .background(
                    RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                        .fill(AppColor.surfaceMuted)
                )

                Text(L("联系方式（选填）"))
                    .font(AppFont.caption())
                    .foregroundStyle(AppColor.textTertiary)
                    .padding(.top, 2)

                TextField(L("邮箱或手机号，方便我们回复"), text: $contact)
                    .accessibilityIdentifier("feedback.contact")
                    .textContentType(.emailAddress)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .font(AppFont.body(size: 15))
                    .padding(.horizontal, 14)
                    .frame(height: 48)
                    .background(
                        RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                            .fill(AppColor.surfaceMuted)
                    )

                if showsFailure {
                    Text(L("提交失败，请检查网络后重试。"))
                        .font(AppFont.caption())
                        .foregroundStyle(AppColor.danger)
                        .padding(.top, 2)
                }

                PrimaryButton(
                    title: isSubmitting ? L("提交中") : L("提交"),
                    isLoading: isSubmitting,
                    isEnabled: !content.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
                ) {
                    submit()
                }
                .padding(.top, 4)
            }
        }
    }

    private var successCard: some View {
        CraneCard {
            VStack(spacing: 14) {
                EmptyStateView(
                    systemImage: "checkmark.circle",
                    title: L("已收到你的反馈"),
                    message: L("我们会尽快处理，需要回复时会通过你留下的联系方式联系你。")
                )

                QuietButton(title: L("继续反馈")) {
                    content = ""
                    contact = ""
                    submitted = false
                }
            }
        }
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
