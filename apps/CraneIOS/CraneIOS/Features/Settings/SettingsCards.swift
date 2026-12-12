//
//  SettingsCards.swift
//  CraneStarter
//

import SwiftUI

/// 能力页的主题、语言和缓存示例。
struct SettingsCards: View {
    @Bindable var settings: SettingsStore
    var cacheSize: Int64
    var onClearCache: () -> Void

    var body: some View {
        VStack(spacing: 10) {
            themeCard
            languageCard
            cacheCard
        }
    }

    private var themePicker: some View {
        Picker(L("主题"), selection: $settings.appearance) {
            ForEach(AppAppearance.allCases) { appearance in
                Text(appearance.title).tag(appearance)
            }
        }
        .labelsHidden()
    }

    private var themeCard: some View {
        CraneCard {
            VStack(alignment: .leading, spacing: 10) {
                Text(L("主题"))
                    .font(AppFont.callout(size: 15))
                    .foregroundStyle(AppColor.textSecondary)
                themePicker.pickerStyle(.segmented)
            }
        }
    }

    private var languageCard: some View {
        CraneCard {
            HStack(spacing: 12) {
                SettingsRow(icon: "globe", title: L("界面语言"))

                Spacer(minLength: 8)

                Picker(L("界面语言"), selection: $settings.language) {
                    ForEach(AppLanguage.allCases) { language in
                        Text(language.title).tag(language)
                    }
                }
                .labelsHidden()
                .tint(AppColor.accentText)
            }
        }
    }

    private var cacheCard: some View {
        Button(action: onClearCache) {
            CraneCard(padding: 0) {
                HStack(spacing: 12) {
                    SettingsRow(
                        icon: "trash",
                        title: L("清除缓存"),
                        subtitle: L("接口响应与临时文件"),
                        tint: AppColor.warning
                    )

                    Spacer(minLength: 8)

                    Text(ByteCountFormatter.string(fromByteCount: cacheSize, countStyle: .file))
                        .font(AppFont.caption())
                        .foregroundStyle(AppColor.textSecondary)
                }
                .padding(.horizontal, AppMetrics.cardPadding)
                .padding(.vertical, 10)
            }
        }
        .buttonStyle(.plain)
    }
}

#Preview {
    SettingsCards(settings: SettingsStore(), cacheSize: 2_400_000, onClearCache: {})
        .padding(AppMetrics.screenPadding)
        .background(BrandBackground())
}
