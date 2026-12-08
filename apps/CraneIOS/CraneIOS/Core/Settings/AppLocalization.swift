//
//  AppLocalization.swift
//  CraneStarter
//

import Foundation

/// App 内切换语言后立刻能取到新文案：语言不跟系统时，从对应的 .lproj 里取。
/// `String(localized:)` 默认只认系统语言，所以统一走 [L] 这个入口。
enum AppLanguageBundle {
    /// 与 SettingsStore 写入的 key 保持一致。
    private static let storageKey = "settings.language"

    static func current() -> Bundle {
        guard let raw = UserDefaults.standard.string(forKey: storageKey),
              raw != "system",
              let code = lprojCode(for: raw),
              let path = Bundle.main.path(forResource: code, ofType: "lproj"),
              let bundle = Bundle(path: path) else {
            return .main
        }
        return bundle
    }

    private static func lprojCode(for raw: String) -> String? {
        switch raw {
        case "simplifiedChinese": "zh-Hans"
        case "english": "en"
        default: nil
        }
    }
}

/// 取本地化文案：跟随 App 内语言设置，不需要重启。
func L(_ value: String.LocalizationValue) -> String {
    String(localized: value, bundle: AppLanguageBundle.current())
}
