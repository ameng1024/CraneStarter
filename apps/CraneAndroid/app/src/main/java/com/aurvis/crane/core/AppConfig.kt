package com.aurvis.crane.core

import com.aurvis.crane.BuildConfig

/**
 * 编译期配置。API 地址与运行环境来自 build.gradle.kts 的 buildConfigField，
 * 新增预发环境时在 buildTypes 里补一个即可。
 */
object AppConfig {
    enum class Environment {
        Debug,
        Staging,
        Release;

        companion object {
            fun from(raw: String): Environment =
                entries.firstOrNull { it.name.equals(raw, ignoreCase = true) } ?: Release
        }
    }

    val environment: Environment = Environment.from(BuildConfig.APP_ENVIRONMENT)
    val apiBaseUrl: String = BuildConfig.API_BASE_URL
    val versionName: String = BuildConfig.VERSION_NAME
    val versionCode: Int = BuildConfig.VERSION_CODE
    val applicationId: String = BuildConfig.APPLICATION_ID

    val versionDescription: String = "$versionName ($versionCode)"

    /** 帮助页与反馈页展示的联系邮箱，换成产品自己的邮箱即可。 */
    val supportEmail: String = "support@example.com"
}
