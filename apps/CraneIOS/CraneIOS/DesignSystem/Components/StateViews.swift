//
//  StateViews.swift
//  CraneStarter
//

import SwiftUI

struct LoadingView: View {
    var message: String = L("加载中")

    var body: some View {
        VStack(spacing: 12) {
            ProgressView()
                .tint(AppColor.accent)
            Text(message)
                .font(AppFont.callout())
                .foregroundStyle(AppColor.textSecondary)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 48)
    }
}

struct EmptyStateView: View {
    var systemImage = "tray"
    var title: String = L("暂无内容")
    var message: String?
    var actionTitle: String?
    var action: (() -> Void)?

    var body: some View {
        VStack(spacing: 14) {
            Image(systemName: systemImage)
                .font(.system(size: 30, weight: .light))
                .foregroundStyle(AppColor.textSecondary)
                .frame(width: 64, height: 64)
                .background(AppColor.surfaceMuted, in: Circle())

            Text(title)
                .font(AppFont.headline())
                .foregroundStyle(AppColor.textPrimary)

            if let message {
                Text(message)
                    .font(AppFont.callout())
                    .foregroundStyle(AppColor.textSecondary)
                    .multilineTextAlignment(.center)
            }

            if let actionTitle, let action {
                Button(action: action) {
                    Text(actionTitle)
                        .font(AppFont.callout(size: 15))
                        .foregroundStyle(AppColor.accentText)
                }
                .buttonStyle(.plain)
                .padding(.top, 4)
            }
        }
        .frame(maxWidth: .infinity)
        .padding(AppMetrics.cardPadding)
    }
}

struct ErrorStateView: View {
    let message: String
    var retryTitle: String = L("重试")
    var retry: (() -> Void)?

    var body: some View {
        VStack(spacing: 14) {
            Image(systemName: "exclamationmark.triangle")
                .font(.system(size: 26, weight: .light))
                .foregroundStyle(AppColor.warning)
                .frame(width: 64, height: 64)
                .background(AppColor.warning.opacity(0.12), in: Circle())

            Text(message)
                .font(AppFont.callout())
                .foregroundStyle(AppColor.textSecondary)
                .multilineTextAlignment(.center)

            if let retry {
                Button(action: retry) {
                    Text(retryTitle)
                        .font(AppFont.callout(size: 15))
                        .foregroundStyle(AppColor.accentText)
                }
                .buttonStyle(.plain)
            }
        }
        .frame(maxWidth: .infinity)
        .padding(AppMetrics.cardPadding)
    }
}
