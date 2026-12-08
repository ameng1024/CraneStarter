package com.aurvis.crane.app

import android.content.Context
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.network.ApiClient
import com.aurvis.crane.core.settings.SettingsStore
import com.aurvis.crane.core.storage.FileCache
import com.aurvis.crane.core.storage.SessionStore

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
