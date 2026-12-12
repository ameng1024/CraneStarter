package com.aurvis.crane.core.settings

import android.content.Context
import androidx.annotation.StringRes
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.stringPreferencesKey
import com.aurvis.crane.R
import java.io.IOException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.map

data class AppSettings(
    val appearance: AppAppearance = AppAppearance.System,
    val language: AppLanguage = AppLanguage.System,
    val themeColor: AppThemeColor = AppThemeColor.Blue,
    /** 看没看过引导页。没看过的话启动时先展示，看完或跳过后记下来。 */
    val guideCompleted: Boolean = false,
) {
    companion object {
        val Default = AppSettings()
    }
}

/** 主题色，取 Ant Design 的九个预设主色；取值见 `core/design/BrandPalettes.kt`。 */
enum class AppThemeColor(val storageValue: String, @StringRes val titleRes: Int) {
    Blue("blue", R.string.theme_color_blue),
    GeekBlue("geekblue", R.string.theme_color_geekblue),
    Purple("purple", R.string.theme_color_purple),
    Magenta("magenta", R.string.theme_color_magenta),
    Cyan("cyan", R.string.theme_color_cyan),
    Green("green", R.string.theme_color_green),
    Gold("gold", R.string.theme_color_gold),
    Orange("orange", R.string.theme_color_orange),
    Red("red", R.string.theme_color_red);

    companion object {
        fun from(raw: String?): AppThemeColor =
            entries.firstOrNull { it.storageValue == raw } ?: Blue
    }
}

enum class AppAppearance(val storageValue: String, @StringRes val titleRes: Int) {
    System("system", R.string.appearance_system),
    Light("light", R.string.appearance_light),
    Dark("dark", R.string.appearance_dark);

    companion object {
        fun from(raw: String?): AppAppearance =
            entries.firstOrNull { it.storageValue == raw } ?: System
    }
}

enum class AppLanguage(val storageValue: String, val languageTag: String?, @StringRes val titleRes: Int) {
    System("system", null, R.string.language_system),
    Chinese("zh-Hans", "zh-Hans", R.string.language_chinese),
    English("en", "en", R.string.language_english);

    companion object {
        fun from(raw: String?): AppLanguage =
            entries.firstOrNull { it.storageValue == raw } ?: System
    }
}

/**
 * 偏好设置。UI 订阅 [settings]，写入走 suspend 方法，避免在组合函数里直接碰 DataStore。
 */
class SettingsStore(private val context: Context) {
    val settings: Flow<AppSettings> = context.dataStore.data
        .catch { error ->
            if (error is IOException) emit(emptyPreferences()) else throw error
        }
        .map { preferences ->
            AppSettings(
                appearance = AppAppearance.from(preferences[KEY_APPEARANCE]),
                language = AppLanguage.from(preferences[KEY_LANGUAGE]),
                themeColor = AppThemeColor.from(preferences[KEY_THEME_COLOR]),
                guideCompleted = preferences[KEY_GUIDE_COMPLETED] ?: false,
            )
        }

    suspend fun setAppearance(appearance: AppAppearance) {
        context.dataStore.edit { it[KEY_APPEARANCE] = appearance.storageValue }
    }

    suspend fun setGuideCompleted(done: Boolean) {
        context.dataStore.edit { it[KEY_GUIDE_COMPLETED] = done }
    }

    suspend fun setThemeColor(themeColor: AppThemeColor) {
        context.dataStore.edit { it[KEY_THEME_COLOR] = themeColor.storageValue }
    }

    suspend fun setLanguage(language: AppLanguage) {
        context.dataStore.edit { it[KEY_LANGUAGE] = language.storageValue }
    }

    private companion object {
        val KEY_APPEARANCE = stringPreferencesKey("appearance")
        val KEY_LANGUAGE = stringPreferencesKey("language")
        val KEY_THEME_COLOR = stringPreferencesKey("theme_color")
        val KEY_GUIDE_COMPLETED = booleanPreferencesKey("guide_completed")
    }
}
