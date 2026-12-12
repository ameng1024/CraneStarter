//
//  AppUpdateDialog.swift
//  CraneStarter
//

import SwiftUI

/// 叠加在 TabView 之上的更新提示。可选更新点遮罩可关闭，强制更新只能点「立即更新」。
struct AppUpdateDialog: View {
    let update: AppUpdateCheck
    let onDismiss: () -> Void

    @Environment(\.openURL) private var openURL
    @State private var showsMissingLink = false

    var body: some View {
        ZStack {
            Color.black
                .opacity(0.38)
                .ignoresSafeArea()
                .contentShape(Rectangle())
                .onTapGesture {
                    if !update.forceUpdate { onDismiss() }
                }
                .accessibilityHidden(true)

            CraneCard(padding: 22) {
                VStack(alignment: .leading, spacing: 16) {
                    header
                    versionLine

                    if !update.releaseNote.isEmpty {
                        Text(update.releaseNote)
                            .font(AppFont.callout(size: 14))
                            .foregroundStyle(AppColor.textSecondary)
                            .fixedSize(horizontal: false, vertical: true)
                    }

                    if update.forceUpdate {
                        Text(L("当前版本已停止支持，更新后才能继续使用。"))
                            .font(AppFont.caption(size: 12))
                            .foregroundStyle(AppColor.warning)
                    }

                    actions
                }
            }
            .frame(maxWidth: 420)
            .padding(.horizontal, 28)
        }
        .alert(L("暂未配置下载地址，请联系客服。"), isPresented: $showsMissingLink) {
            Button(L("好"), role: .cancel) {}
        }
    }

    private var header: some View {
        HStack(spacing: 12) {
            ZStack {
                Circle()
                    .fill(update.forceUpdate ? AppColor.warning.opacity(0.14) : AppColor.secondarySoft)
                    .frame(width: 44, height: 44)
                Image(systemName: update.forceUpdate ? "exclamationmark.arrow.triangle.2.circlepath" : "arrow.down.circle.fill")
                    .font(.system(size: 20, weight: .semibold))
                    .foregroundStyle(update.forceUpdate ? AppColor.warning : AppColor.secondary)
            }
            .accessibilityHidden(true)

            VStack(alignment: .leading, spacing: 2) {
                Text(update.forceUpdate ? L("需要更新") : L("发现新版本"))
                    .font(AppFont.headline(size: 19))
                    .foregroundStyle(AppColor.textPrimary)
                    .accessibilityAddTraits(.isHeader)
                Text(update.forceUpdate ? L("此版本已停止支持") : L("有新版本可用"))
                    .font(AppFont.caption(size: 12))
                    .foregroundStyle(AppColor.textSecondary)
            }
        }
    }

    private var versionLine: some View {
        Text(L("当前版本 \(update.currentVersion) → 最新版本 \(update.displayLatestVersion)"))
            .font(AppFont.monospaced(size: 13))
            .foregroundStyle(AppColor.textSecondary)
            .padding(.horizontal, 10)
            .padding(.vertical, 7)
            .background(
                RoundedRectangle(cornerRadius: 8, style: .continuous)
                    .fill(AppColor.surfaceMuted)
            )
    }

    private var actions: some View {
        HStack(spacing: 12) {
            if !update.forceUpdate {
                Button(action: onDismiss) {
                    Text(L("稍后再说"))
                        .font(AppFont.headline(size: 15))
                        .foregroundStyle(AppColor.accentText)
                        .padding(.vertical, 8)
                        .frame(maxWidth: .infinity, minHeight: 46)
                        .background(
                            RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                                .fill(AppColor.surfaceMuted)
                        )
                }
                .buttonStyle(.plain)
            }

            Button(action: openDownload) {
                Text(L("立即更新"))
                    .font(AppFont.headline(size: 15))
                    .foregroundStyle(AppColor.onAccent)
                    .padding(.vertical, 8)
                    .frame(maxWidth: .infinity, minHeight: 46)
                    .background(
                        RoundedRectangle(cornerRadius: AppMetrics.controlRadius, style: .continuous)
                            .fill(AppColor.accentFill)
                    )
            }
            .buttonStyle(.plain)
        }
        .padding(.top, 2)
    }

    private func openDownload() {
        guard let url = URL(string: update.downloadUrl), !update.downloadUrl.isEmpty else {
            showsMissingLink = true
            return
        }
        openURL(url) { accepted in
            if accepted, !update.forceUpdate {
                onDismiss()
            }
        }
    }
}
