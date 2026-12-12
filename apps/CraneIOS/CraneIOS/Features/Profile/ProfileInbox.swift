import SwiftUI

private nonisolated struct InboxItem: Decodable, Identifiable, Sendable {
    let id, title, createdAt: String
    var readAt: String?

    var timestamp: String {
        let format = Date.ISO8601FormatStyle(includingFractionalSeconds: createdAt.contains("."))
        return (try? format.parse(createdAt))?.formatted(date: .abbreviated, time: .shortened) ?? createdAt
    }
}

private nonisolated struct InboxPage: Decodable, Sendable {
    let items: [InboxItem]
    let total, unread: Int
}

private nonisolated struct InboxBody: Decodable, Sendable {
    let content: String
    let ticketId: String?
}

struct ProfileInbox: View {
    @Environment(AppContainer.self) private var container
    @State private var items: [InboxItem] = []
    @State private var unread = 0
    @State private var nextPage: Int?
    @State private var busy = false
    @State private var failed = false
    @State private var loaded = false

    var body: some View {
        List {
            ForEach(items) { item in
                NavigationLink {
                    InboxDetail(item: item) {
                        guard let index = items.firstIndex(where: { $0.id == item.id }),
                              items[index].readAt == nil else { return }
                        items[index].readAt = Date.now.ISO8601Format()
                        unread = max(0, unread - 1)
                    }
                } label: {
                    VStack(alignment: .leading, spacing: 5) {
                        Text(item.title).fontWeight(item.readAt == nil ? .semibold : .regular)
                        Text(item.timestamp).font(.caption).foregroundStyle(.secondary)
                    }
                    .padding(.vertical, 4)
                    .badge(item.readAt == nil ? Text(L("未读")).foregroundColor(.accentColor) : nil)
                }
            }
            if busy {
                ProgressView().frame(maxWidth: .infinity)
            } else if failed {
                Button(L("刷新失败，点此重试")) { Task { await load() } }
            } else if let nextPage {
                Button(L("加载更多")) { Task { await load(page: nextPage) } }
            }
        }
        .overlay {
            if loaded && items.isEmpty && !busy && !failed {
                ContentUnavailableView(L("暂无消息"), systemImage: "tray")
            }
        }
        .navigationTitle(L("消息中心"))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            Button(L("全部已读")) { Task { await load(markAll: true) } }
                .disabled(unread == 0 || busy)
        }
        .refreshable { await load() }
        .task { if !loaded { await load() } }
    }

    private func load(page: Int = 1, markAll: Bool = false) async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        do {
            if markAll {
                try await container.api.send(Endpoint(path: "/api/v1/messages/read-all", method: .patch))
            }
            let result: InboxPage = try await container.api.send(.get("/api/v1/messages", query: [
                "page": String(page), "page_size": "20", "summary": "true"
            ]))
            let previous = page == 1 ? [] : items
            let ids = Set(previous.map(\.id))
            items = previous + result.items.filter { !ids.contains($0.id) }
            unread = result.unread
            nextPage = page * 20 < result.total ? page + 1 : nil
            loaded = true
            failed = false
        } catch { failed = !Task.isCancelled }
    }
}

private struct InboxDetail: View {
    @Environment(AppContainer.self) private var container
    let item: InboxItem
    let onRead: () -> Void
    @State private var content: String?
    @State private var ticket: Ticket?
    @State private var failed = false

    var body: some View {
        Group {
            if let ticket {
                TicketThread(ticket: ticket)
            } else {
                messageBody.navigationTitle(L("消息详情"))
            }
        }
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private var messageBody: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                Text(item.title).font(.title2.bold())
                Text(item.timestamp).font(.subheadline).foregroundStyle(.secondary)
                Divider()
                if let content { Text(content).textSelection(.enabled) }
                if failed {
                    Button(L("刷新失败，点此重试")) { Task { await load() } }
                } else if content == nil { ProgressView() }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding()
        }
    }

    private func load() async {
        failed = false
        let path = "/api/v1/messages/\(item.id)"
        do {
            let detail: InboxBody = try await container.api.send(.get(path))
            content = detail.content
            if item.readAt == nil {
                try await container.api.send(Endpoint(path: path + "/read", method: .patch))
                onRead()
            }
            if let id = detail.ticketId, !id.isEmpty {
                ticket = try await container.api.send(.get("/api/v1/tickets/\(id)"), as: Ticket.self)
            }
        } catch { failed = !Task.isCancelled }
    }
}
