package com.aurvis.crane.feature.feedback

import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.network.ApiClient
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

/** 反馈请求体，字段与 services/gin-template 的 `POST /api/v1/feedback` 对齐。 */
@Serializable
private data class FeedbackPayload(
    val content: String,
    val contact: String = "",
    val platform: String = "android",
    val appVersion: String = "",
)

/**
 * 反馈提交。接口地址由 `AppConfig.apiBaseUrl` 决定，换成自己的后端即可直接收单。
 */
class FeedbackRepository(private val api: ApiClient) {
    private val json = Json { encodeDefaults = true }

    suspend fun submit(content: String, contact: String) {
        val payload = FeedbackPayload(
            content = content.trim(),
            contact = contact.trim(),
            appVersion = AppConfig.versionDescription,
        )
        api.postAck("/api/v1/feedback", json.encodeToString(FeedbackPayload.serializer(), payload))
    }
}
