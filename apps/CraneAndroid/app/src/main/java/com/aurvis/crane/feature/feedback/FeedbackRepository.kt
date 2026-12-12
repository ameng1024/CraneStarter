package com.aurvis.crane.feature.feedback

import androidx.annotation.StringRes
import com.aurvis.crane.R
import com.aurvis.crane.core.network.ApiClient
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

/**
 * 反馈类型。value 必须与后端 `CreateFeedbackRequest.Kind` 的校验值完全一致，
 * 改中文文案只改 labelRes，别动 value。
 */
enum class FeedbackKind(val value: String, @StringRes val labelRes: Int) {
    Suggestion("功能建议", R.string.feedback_kind_suggestion),
    Experience("产品体验", R.string.feedback_kind_experience),
    Account("账号问题", R.string.feedback_kind_account),
    Other("其他", R.string.feedback_kind_other),
}

/** 请求体与 `services/gin-template` 的 `POST /api/v1/feedback` 对齐。 */
@Serializable
internal data class FeedbackPayload(
    val kind: String,
    val content: String,
    val contact: String = "",
    val source: String = "android",
)

/**
 * 反馈提交。接口地址由 `AppConfig.apiBaseUrl` 决定，线上走官网同域反代，
 * 正文与联系方式使用同一套去空白后的长度规则。
 */
class FeedbackRepository(private val api: ApiClient) {
    private val json = Json { encodeDefaults = true }

    suspend fun submit(kind: FeedbackKind, content: String, contact: String) {
        val payload = FeedbackPayload(
            kind = kind.value,
            content = content.trim(),
            contact = contact.trim(),
        )
        api.postAck("/api/v1/feedback", json.encodeToString(FeedbackPayload.serializer(), payload))
    }

    companion object {
        const val MIN_CONTENT_CHARS = 8
        const val MAX_CONTENT_CHARS = 800
        const val MAX_CONTACT_CHARS = 120

        fun length(value: String): Int = value.trim().let { it.codePointCount(0, it.length) }

        fun valid(content: String, contact: String): Boolean =
            length(content) in MIN_CONTENT_CHARS..MAX_CONTENT_CHARS && length(contact) <= MAX_CONTACT_CHARS
    }
}
