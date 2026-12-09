package com.aurvis.crane.core.web

import com.aurvis.crane.core.AppConfig
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** 合规文件地址是写死在客户端和官网两处的约定，用测试把 slug 和数量钉住。 */
class WebLinksTest {

    @Test
    fun legalUrlJoinsSlugUnderLegalPath() {
        assertEquals(
            "https://crane.aurvis.com.cn/legal/privacy-policy",
            WebLinks.legalUrl("privacy-policy"),
        )
    }

    @Test
    fun shipsEveryDocumentPublishedOnWebsite() {
        assertEquals(7, WebLinks.legalDocuments.size)
        assertEquals(
            listOf(
                "user-agreement",
                "privacy-policy",
                "member-agreement",
                "collected-personal-info",
                "third-party-sharing",
                "app-permissions",
                "open-source-notices",
            ),
            WebLinks.legalDocuments.map { it.slug },
        )
    }

    @Test
    fun websiteUsesHttpsAndTrailingSlash() {
        assertTrue(WebLinks.website.startsWith("https://"))
        assertTrue(WebLinks.website.endsWith("/"))
    }

    @Test
    fun `police query carries the filing code`() {
        assertTrue(WebLinks.policeQuery.startsWith("https://beian.mps.gov.cn/"))
        assertTrue(WebLinks.policeQuery.endsWith(AppConfig.policeCode))
    }
}
