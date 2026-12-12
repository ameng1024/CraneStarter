package com.aurvis.crane.feature.feedback

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue

/** 字段名和取值都被后端校验卡得很死，序列化结果必须与服务端 DTO 完全一致。 */
class FeedbackPayloadTest {

    private val json = Json { encodeDefaults = true }

    @Test
    fun kindValuesMatchBackendEnums() {
        assertEquals(
            listOf("功能建议", "产品体验", "账号问题", "其他"),
            FeedbackKind.entries.map { it.value },
        )
    }

    @Test
    fun payloadCarriesKindAndAndroidSource() {
        val payload = FeedbackPayload(kind = FeedbackKind.Suggestion.value, content = "内容够八个字了")
        val encoded = json.parseToJsonElement(
            json.encodeToString(FeedbackPayload.serializer(), payload),
        ).jsonObject

        assertEquals("功能建议", encoded["kind"]?.jsonPrimitive?.content)
        assertEquals("android", encoded["source"]?.jsonPrimitive?.content)
        assertEquals("内容够八个字了", encoded["content"]?.jsonPrimitive?.content)
    }

    @Test
    fun validateTrimmedBodyBeforeSubmission() {
        assertFalse(FeedbackRepository.valid("        ", ""))
        assertFalse(FeedbackRepository.valid(" 1234567 ", ""))
        assertTrue(FeedbackRepository.valid(" 1234567😀 ", ""))
        assertTrue(FeedbackRepository.valid("😀".repeat(800), ""))
        assertFalse(FeedbackRepository.valid("测".repeat(801), ""))
    }

    @Test
    fun contactHasIndependentCodePointLimit() {
        assertTrue(FeedbackRepository.valid("12345678", " " + "😀".repeat(120)))
        assertFalse(FeedbackRepository.valid("12345678", "😀".repeat(121)))
    }
}
