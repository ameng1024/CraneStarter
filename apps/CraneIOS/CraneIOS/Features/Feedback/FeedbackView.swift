//
//  FeedbackView.swift
//  CraneStarter
//

import SwiftUI

/// 反馈请求体，字段与 `POST /api/v1/feedback` 对齐。
private nonisolated struct FeedbackPayload: Encodable, Sendable {
    let content: String
    let contact: String
    let source = "ios"
    let kind: String
}

/// 意见反馈：真表单、真提交。失败保留已填内容，只提示重试。
struct FeedbackView: View {
    @Environment(AppContainer.self) private var container

    @State private var kind = "功能建议"
    @State private var content = ""
    @State private var contact = ""
    @State private var isSubmitting = false
    @State private var showsFailure = false
    @State private var submitted = false

    var body: some View {
        Form {
            if container.session.isSignedIn {
                Section {
                    NavigationLink(L("我的工单")) {
                        TicketList().id(container.session.token)
                    }
                }
            }
            if submitted {
                Section {
                    ContentUnavailableView {
                        Label(L("已收到你的反馈"), systemImage: "checkmark.circle.fill")
                            .symbolRenderingMode(.multicolor)
                    } description: {
                        Text(L("我们会尽快处理，需要回复时会通过你留下的联系方式联系你。"))
                    } actions: {
                        Button(L("继续反馈")) {
                            kind = "功能建议"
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
                    Picker(L("反馈类型"), selection: $kind) {
                        Text(L("功能建议")).tag("功能建议")
                        Text(L("产品体验")).tag("产品体验")
                        Text(L("账号问题")).tag("账号问题")
                        Text(L("其他")).tag("其他")
                    }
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
                    Text(L("问题描述需 8 至 800 字，联系方式最多 120 字"))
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
                    .disabled(
                        !(8...800).contains(content.trimmingCharacters(in: .whitespacesAndNewlines).unicodeScalars.count)
                        || contact.trimmingCharacters(in: .whitespacesAndNewlines).unicodeScalars.count > 120
                    )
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
            kind: kind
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

nonisolated struct Ticket: Decodable, Sendable, Identifiable {
    let id, kind, content, status: String
}

private nonisolated struct TicketPage: Decodable, Sendable {
    let items: [Ticket]
    let more: Bool
}

private nonisolated struct TicketReply: Decodable, Sendable, Identifiable {
    let id: Int
    let staff: Bool
    let content: String
}

private struct TicketList: View {
    @Environment(AppContainer.self) private var container
    @State private var result: TicketPage?
    @State private var page = 1
    @State private var failed = false
    @State private var busy = false

    var body: some View {
        List {
            if let result {
                if result.items.isEmpty { Text(L("暂无工单")) }
                ForEach(result.items) { item in
                    NavigationLink {
                        TicketThread(ticket: item)
                    } label: {
                        VStack(alignment: .leading, spacing: 6) {
                            Text(item.kind + " · " + (item.status == "pending" ? L("处理中") : L("已处理")))
                                .font(.caption).foregroundStyle(.secondary)
                            Text(item.content).lineLimit(3)
                        }
                    }
                }
                if page > 1 { Button(L("上一页")) { page -= 1 } }
                if result.more { Button(L("下一页")) { page += 1 } }
            }
            if busy { ProgressView() }
            if failed { Button(L("刷新失败，点此重试")) { Task { await load() } } }
        }
        .disabled(busy)
        .task(id: page) { await load() }
        .refreshable { await load() }
        .navigationTitle(L("我的工单"))
    }

    private func load() async {
        guard !busy, container.session.isSignedIn else { return }
        busy = true
        failed = false
        defer { busy = false }
        do {
            result = try await container.api.send(.get("/api/v1/tickets", query: ["page": String(page)]), as: TicketPage.self)
        } catch {
            result = nil
            failed = true
        }
    }
}

struct TicketThread: View {
    @Environment(AppContainer.self) private var container
    let ticket: Ticket
    @State private var refreshedStatus: String?
    @State private var replies: [TicketReply] = []
    @State private var draft = ""
    @State private var failed = false
    @State private var busy = false

    var body: some View {
        Form {
            Section(ticket.kind + " · " + ((refreshedStatus ?? ticket.status) == "pending" ? L("处理中") : L("已处理"))) { Text(ticket.content) }
            ForEach(replies) { reply in
                Section(reply.staff ? L("客服") : L("我")) { Text(reply.content) }
            }
            if busy { ProgressView() }
            if failed { Text(L("操作失败，请稍后重试")).foregroundStyle(.red) }
            if (refreshedStatus ?? ticket.status) == "pending" {
                Section {
                    TextField(L("补充问题"), text: $draft, axis: .vertical)
                    Button(L("发送追问")) { Task { await load(send: true) } }
                        .disabled(draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || draft.unicodeScalars.count > 1000)
                }
            }
        }
        .navigationTitle(L("我的工单"))
        .toolbar { Button(L("刷新")) { Task { await load(refreshTicket: true) } } }
        .disabled(busy)
        .task { await load() }
    }

    private func load(send: Bool = false, refreshTicket: Bool = false) async {
        guard !busy, container.session.isSignedIn else { return }
        busy = true
        failed = false
        defer { busy = false }
        let path = "/api/v1/tickets/\(ticket.id)/replies"
        do {
            if refreshTicket {
                let current = try await container.api.send(.get("/api/v1/tickets/\(ticket.id)"), as: Ticket.self)
                refreshedStatus = current.status
            }
            if send {
                try await container.api.send(.post(path, body: ["content": draft]))
                draft = ""
            }
            replies = try await container.api.send(.get(path), as: [TicketReply].self)
        } catch {
            failed = true
        }
    }
}
