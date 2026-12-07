package com.novlearn.crane.app

import android.content.Context
import com.novlearn.crane.core.AppConfig
import com.novlearn.crane.core.network.ApiClient
import com.novlearn.crane.core.settings.SettingsStore
import com.novlearn.crane.core.storage.FileCache
import com.novlearn.crane.core.storage.SessionStore

/**
 * 应用级依赖容器，只在 Application 里创建一次。
 * 需要新增长生命周期对象时加在这里，不要在各个 Composable 里 new。
 */
class AppContainer(context: Context) {
    val config = AppConfig
    val settings = SettingsStore(context)
    val session = SessionStore(context)
    val cache = FileCache(context)
    val api = ApiClient(AppConfig.apiBaseUrl) { session.currentToken() }
}
