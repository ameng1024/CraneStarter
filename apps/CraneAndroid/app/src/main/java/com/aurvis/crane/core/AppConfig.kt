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

    /** 页面上和反馈、邮件正文里写的版本号：只写版本名，不带构建号。 */
    val versionDescription: String = versionName

    /** 官网域名：合规文件、官网入口都从这里拼，换域名只改这一处。 */
    val webBaseUrl: String = "https://crane.aurvis.com.cn"

    /** 帮助页、反馈兜底和「关于」里展示的联系邮箱。 */
    val supportEmail: String = "support@aurvis.com.cn"

    val appName: String = "CraneStarter"

    val copyright: String = "© 2026 $appName"

    /**
     * 备案信息占位。正式号码下来后只改这里的 [icpCode] / [policeCode] 两行，
     * 「关于我们」的展示文案与查询链接会一起生效。
     */
    val icpCode: String = "XXXXXXXX"
    val policeCode: String = "XXXXXXXXXX"
    val icpLicense: String get() = "浙ICP备${icpCode}号"
    val policeRecord: String get() = "浙公网安备${policeCode}号"
}
