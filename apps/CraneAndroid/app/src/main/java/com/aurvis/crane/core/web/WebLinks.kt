package com.aurvis.crane.core.web

import androidx.annotation.StringRes
import com.aurvis.crane.R
import com.aurvis.crane.core.AppConfig

/**
 * 官网上的合规文件。slug 与 `apps/crane-web/app/legal/documents.ts` 一一对应，
 * 两边任一处增删文档时，另一处要同步改，否则会跳到 404。
 */
data class LegalDocument(
    val slug: String,
    @StringRes val titleRes: Int,
)

object WebLinks {
    /** 官网首页，用于「官网」入口。 */
    val website: String get() = "${AppConfig.webBaseUrl}/"

    val legalDocuments: List<LegalDocument> = listOf(
        LegalDocument("user-agreement", R.string.legal_user_agreement),
        LegalDocument("privacy-policy", R.string.legal_privacy_policy),
        LegalDocument("member-agreement", R.string.legal_member_agreement),
        LegalDocument("collected-personal-info", R.string.legal_collected_info),
        LegalDocument("third-party-sharing", R.string.legal_third_party),
        LegalDocument("app-permissions", R.string.legal_permissions),
        LegalDocument("open-source-notices", R.string.legal_open_source),
    )

    /** 注册走官网，原生端不提供注册页。 */
    val registerUrl: String get() = "${AppConfig.webBaseUrl}/register"

    /** 找回密码同样走官网。 */
    val forgotPasswordUrl: String get() = "${AppConfig.webBaseUrl}/forgot-password"

    /** 单份合规文件的地址，例如 https://crane.aurvis.com.cn/legal/privacy-policy */
    fun legalUrl(slug: String): String = "${AppConfig.webBaseUrl}/legal/$slug"

    fun legalUrl(document: LegalDocument): String = legalUrl(document.slug)

    /** 工信部 ICP 备案查询，点击备案号跳这里。 */
    val icpQuery: String = "https://beian.miit.gov.cn/"

    /** 公安联网备案查询。换正式号码后，链接里的 code 自动跟着变。 */
    val policeQuery: String
        get() = "https://beian.mps.gov.cn/#/query/webSearch?code=${AppConfig.policeCode}"
}
