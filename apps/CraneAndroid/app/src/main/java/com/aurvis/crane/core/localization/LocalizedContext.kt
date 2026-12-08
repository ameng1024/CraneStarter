package com.aurvis.crane.core.localization

import android.content.Context
import android.content.res.Configuration
import com.aurvis.crane.core.settings.AppLanguage
import java.util.Locale

/**
 * 按应用内语言生成一个带 locale 的 Context。
 * 页面里的 `stringResource` 读的是 `LocalContext`，所以只要把这份 Context 提供给组合，
 * 中英文切换就能即时生效，不用重建 Activity，也不用改系统语言。
 */
fun Context.withAppLanguage(language: AppLanguage): Context {
    val tag = language.languageTag ?: return this
    val locale = Locale.forLanguageTag(tag)
    val configuration = Configuration(resources.configuration).apply {
        setLocale(locale)
        setLayoutDirection(locale)
    }
    return createConfigurationContext(configuration)
}
