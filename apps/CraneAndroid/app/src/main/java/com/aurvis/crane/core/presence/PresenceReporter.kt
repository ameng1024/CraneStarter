package com.aurvis.crane.core.presence

import android.content.Context
import android.os.Build
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.AppLog
import com.aurvis.crane.core.network.ApiClient
import com.aurvis.crane.core.settings.dataStore
import com.aurvis.crane.core.storage.SessionStore
import java.util.UUID
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

@Serializable
private data class HeartbeatPayload(
    @SerialName("device_id") val deviceId: String,
    val platform: String,
    @SerialName("app_version") val appVersion: String,
    @SerialName("os_version") val osVersion: String,
    val channel: String,
)

@Serializable
private data class OfflinePayload(
    @SerialName("device_id") val deviceId: String,
)

/**
 * 在线状态上报：前台每 30s 一次心跳，后台停止，退出登录主动下线。
 *
 * 服务端 TTL 90s，进程被杀或断网都不会留假在线，所以不需要断线检测；
 * 心跳失败只记日志不打扰用户，下一次自然重试。未登录时整段跳过。
 */
class PresenceReporter(
    private val context: Context,
    private val api: ApiClient,
    private val session: SessionStore,
) {
    private val json = Json { encodeDefaults = true }
    private var job: Job? = null

    /** 前台启动：立即上报一次，之后按间隔循环。重复调用不会叠任务。 */
    fun start(scope: CoroutineScope) {
        if (job?.isActive == true) return
        job = scope.launch {
            while (isActive) {
                beat()
                delay(HEARTBEAT_INTERVAL_MS)
            }
        }
    }

    /** 切后台/离开界面时停掉循环，服务端 90s 后自然判离线。 */
    fun stop() {
        job?.cancel()
        job = null
    }

    /** 登录成功后立刻补一次，不等下一个 30s。 */
    suspend fun beat() {
        if (session.currentToken().isNullOrBlank()) return
        runCatching {
            api.postAck(
                path = "/api/v1/presence/heartbeat",
                body = json.encodeToString(HeartbeatPayload.serializer(), payload()),
            )
        }.onFailure {
            AppLog.d("Presence heartbeat skipped: ${it.message}")
        }
    }

    /** 退出登录前调用：让后台立刻把本设备标为离线。失败不阻塞退出。 */
    suspend fun offline() {
        if (session.currentToken().isNullOrBlank()) return
        runCatching {
            api.postAck(
                path = "/api/v1/presence/offline",
                body = json.encodeToString(OfflinePayload.serializer(), OfflinePayload(deviceId())),
            )
        }.onFailure {
            AppLog.d("Presence offline skipped: ${it.message}")
        }
    }

    private suspend fun payload(): HeartbeatPayload = HeartbeatPayload(
        deviceId = deviceId(),
        platform = PLATFORM,
        appVersion = AppConfig.versionName,
        osVersion = Build.VERSION.RELEASE.orEmpty(),
        channel = AppConfig.environment.name.lowercase(),
    )

    /**
     * 设备 ID：首次启动生成 UUID 落 DataStore，之后一直复用。
     * 卸载重装才会变，正好对应「同一台设备的一条在线会话」。
     */
    private suspend fun deviceId(): String {
        val preferences = context.dataStore.data.first()
        preferences[KEY_DEVICE_ID]?.takeIf { it.isNotBlank() }?.let { return it }

        val generated = UUID.randomUUID().toString()
        context.dataStore.edit { it[KEY_DEVICE_ID] = generated }
        return generated
    }

    private companion object {
        const val PLATFORM = "android"
        const val HEARTBEAT_INTERVAL_MS = 30_000L
        val KEY_DEVICE_ID = stringPreferencesKey("presence_device_id")
    }
}
