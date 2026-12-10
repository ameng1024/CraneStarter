package com.aurvis.crane.app

import android.content.Context
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.database.CraneDatabase
import com.aurvis.crane.core.database.DemoNoteDao
import com.aurvis.crane.core.network.ApiClient
import com.aurvis.crane.core.presence.PresenceReporter
import com.aurvis.crane.core.settings.SettingsStore
import com.aurvis.crane.core.storage.FileCache
import com.aurvis.crane.core.storage.LocalKeyValueStore
import com.aurvis.crane.core.storage.SessionStore
import com.aurvis.crane.feature.auth.AuthRepository
import com.aurvis.crane.feature.demo.DemoRepository
import com.aurvis.crane.feature.messages.MessageRepository

/**
 * 应用级依赖容器，只在 Application 里创建一次。
 * 需要新增长生命周期对象时加在这里，不要在各个 Composable 里 new。
 * 数据库与 Dao 用 lazy，首次访问才建库，冷启动不付这份开销。
 */
class AppContainer(context: Context) {
    private val appContext = context.applicationContext

    val config = AppConfig
    val settings = SettingsStore(appContext)
    val session = SessionStore(appContext)
    val cache = FileCache(appContext)
    val local = LocalKeyValueStore(appContext)
    val api = ApiClient(AppConfig.apiBaseUrl) { session.currentToken() }
    val presence = PresenceReporter(appContext, api, session)

    val database: CraneDatabase by lazy { CraneDatabase.create(appContext) }
    val notes: DemoNoteDao by lazy { database.demoNoteDao() }

    val auth = AuthRepository(api, session, presence)
    val messages = MessageRepository(api)
    val demo = DemoRepository()
}
