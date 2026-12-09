package com.aurvis.crane.feature.update

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AppUpdateCheckTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun `解析服务端版本检查响应`() {
        val payload = """
            {
              "platform": "android",
              "current_version": "1.0",
              "configured": true,
              "enabled": true,
              "force_update": true,
              "has_update": true,
              "min_version": "1.1.0",
              "latest_version": "1.2.0",
              "download_url": "https://example.com/app.apk",
              "release_note": "修复若干问题"
            }
        """.trimIndent()

        val result = json.decodeFromString(AppUpdateCheck.serializer(), payload)

        assertEquals("1.0", result.currentVersion)
        assertTrue(result.forceUpdate)
        assertTrue(result.hasUpdate)
        assertEquals("1.1.0", result.minVersion)
        assertEquals("1.2.0", result.latestVersion)
        assertEquals("https://example.com/app.apk", result.downloadUrl)
        assertTrue(result.needsPrompt)
    }

    @Test
    fun `关闭策略时不弹窗`() {
        val result = AppUpdateCheck(enabled = false, forceUpdate = true, hasUpdate = true)
        assertFalse(result.needsPrompt)
    }

    @Test
    fun `已是最新版本时不弹窗`() {
        val result = AppUpdateCheck(enabled = true, forceUpdate = false, hasUpdate = false)
        assertFalse(result.needsPrompt)
    }
}
