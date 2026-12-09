package com.aurvis.crane.feature.update

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/**
 * `GET /api/v1/app/version/check` 的返回体，字段与 `dto.AppUpdateCheckResponse` 对齐。
 * 是否弹窗由服务端算好的 force_update / has_update 决定，客户端不再自己比版本号，
 * 避免两端规则不一致。
 */
@Serializable
data class AppUpdateCheck(
    val platform: String = "android",
    @SerialName("current_version") val currentVersion: String = "",
    val configured: Boolean = false,
    val enabled: Boolean = false,
    @SerialName("force_update") val forceUpdate: Boolean = false,
    @SerialName("has_update") val hasUpdate: Boolean = false,
    @SerialName("min_version") val minVersion: String = "",
    @SerialName("latest_version") val latestVersion: String = "",
    @SerialName("download_url") val downloadUrl: String = "",
    @SerialName("release_note") val releaseNote: String = "",
) {
    /** 只有开启了版本策略且确实低于最新版本时才打扰用户。 */
    val needsPrompt: Boolean get() = enabled && (forceUpdate || hasUpdate)
}
