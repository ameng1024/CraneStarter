//
//  NotesDemoView.swift
//  CraneStarter
//

import SwiftData
import SwiftUI

/// 一条演示用的本地记录。真实项目里换成自己的业务模型即可，查询、排序、增删都由 SwiftData 接管。
@Model
final class DemoNote {
    var text: String
    var createdAt: Date

    init(text: String, createdAt: Date = .now) {
        self.text = text
        self.createdAt = createdAt
    }
}

/// 数据库示例：SwiftData 落盘，列表按时间倒序，支持新增与左滑删除。
/// 关掉 App 再进来数据还在，和安卓端的 Room 示例是同一件事。
struct NotesDemoView: View {
    @Environment(\.modelContext) private var context
    @Query(sort: [SortDescriptor(\DemoNote.createdAt, order: .reverse)])
    private var notes: [DemoNote]

    @State private var draft = ""

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                CraneCard {
                    VStack(alignment: .leading, spacing: 14) {
                        HStack {
                            Text(L("本地数据库"))
                                .font(AppFont.headline())
                                .foregroundStyle(AppColor.textPrimary)
                            Spacer()
                            StatusPill(title: "SwiftData", tint: AppColor.secondary)
                        }

                        HStack(spacing: 10) {
                            TextField(
                                "",
                                text: $draft,
                                prompt: Text(L("记一条")).foregroundColor(AppColor.textSecondary)
                            )
                                .accessibilityIdentifier("notes.draft")
                                .font(AppFont.body(size: 15))
                                .padding(.horizontal, 14)
                                .padding(.vertical, 11)
                                .frame(minHeight: 46)
                                .background(
                                    RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                                        .fill(AppColor.surfaceMuted)
                                )
                                .submitLabel(.done)
                                .onSubmit(addNote)

                            Button(L("新增"), action: addNote)
                                .font(AppFont.headline(size: 15))
                                .foregroundStyle(AppColor.onAccent)
                                .padding(.horizontal, 14)
                                .frame(minWidth: 84, minHeight: 46)
                                .background(
                                    RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                                        .fill(canAdd ? AppColor.accentFill : AppColor.textTertiary.opacity(0.35))
                                )
                                .buttonStyle(.plain)
                                .disabled(!canAdd)
                                .accessibilityIdentifier("notes.add")
                        }

                        Text(L("数据写入本机数据库，重启应用后仍在。"))
                            .font(AppFont.caption())
                            .foregroundStyle(AppColor.textTertiary)
                    }
                }

                CraneCard(padding: 0) {
                    if notes.isEmpty {
                        VStack(spacing: 8) {
                            Image(systemName: "tray")
                                .font(.system(size: 22, weight: .regular))
                                .foregroundStyle(AppColor.textTertiary)
                            Text(L("还没有记录"))
                                .font(AppFont.callout())
                                .foregroundStyle(AppColor.textSecondary)
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 32)
                    } else {
                        VStack(spacing: 0) {
                            ForEach(notes) { note in
                                HStack(alignment: .firstTextBaseline, spacing: 12) {
                                    VStack(alignment: .leading, spacing: 3) {
                                        Text(note.text)
                                            .font(AppFont.body(size: 15))
                                            .foregroundStyle(AppColor.textPrimary)
                                            .lineLimit(2)
                                        Text(note.createdAt.formatted(date: .omitted, time: .standard))
                                            .font(AppFont.monospaced(size: 11))
                                            .foregroundStyle(AppColor.textTertiary)
                                    }

                                    Spacer(minLength: 8)

                                    Button {
                                        delete(note)
                                    } label: {
                                        Image(systemName: "trash")
                                            .font(.system(size: 13, weight: .medium))
                                            .foregroundStyle(AppColor.danger)
                                            .frame(width: 30, height: 30)
                                    }
                                    .buttonStyle(.plain)
                                    .accessibilityLabel(Text(L("删除")))
                                }
                                .padding(.horizontal, AppMetrics.cardPadding)
                                .padding(.vertical, 11)

                                if note.id != notes.last?.id {
                                    Divider()
                                        .overlay(AppColor.separator)
                                        .padding(.leading, AppMetrics.cardPadding)
                                }
                            }
                        }
                        .padding(.vertical, 4)
                    }
                }

                if !notes.isEmpty {
                    Text(L("共 \(notes.count) 条记录"))
                        .font(AppFont.caption())
                        .foregroundStyle(AppColor.textTertiary)
                        .padding(.horizontal, 4)
                }
            }
            .padding(.horizontal, AppMetrics.screenPadding)
            .padding(.top, 16)
            .padding(.bottom, 32)
        }
        .scrollIndicators(.hidden)
        .background(BrandBackground())
        .navigationTitle(L("数据库"))
        .navigationBarTitleDisplayMode(.inline)
    }

    private var canAdd: Bool {
        !draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    private func addNote() {
        guard canAdd else { return }
        let note = DemoNote(text: draft.trimmingCharacters(in: .whitespacesAndNewlines))
        context.insert(note)
        draft = ""
    }

    private func delete(_ note: DemoNote) {
        context.delete(note)
    }
}

#Preview {
    NavigationStack {
        NotesDemoView()
    }
    .modelContainer(for: DemoNote.self, inMemory: true)
}
