package com.novlearn.crane

import com.novlearn.crane.core.AppConfig
import com.novlearn.crane.core.network.ApiEnvelope
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class CoreBasicsTest {
    @Serializable
    private data class Payload(val id: Int, val name: String)

    @Test
    fun decodesEnvelope() {
        val json = """{"code":0,"message":"success","data":{"id":7,"name":"Crane"}}"""

        val envelope = Json.decodeFromString(
            ApiEnvelope.serializer(Payload.serializer()),
            json,
        )

        assertEquals(0, envelope.code)
        assertEquals(7, envelope.data?.id)
        assertEquals("Crane", envelope.data?.name)
    }

    @Test
    fun keepsBusinessCode() {
        val json = """{"code":1001,"message":"no access"}"""

        val envelope = Json.decodeFromString(
            ApiEnvelope.serializer(Payload.serializer()),
            json,
        )

        assertEquals(1001, envelope.code)
        assertNull(envelope.data)
    }

    @Test
    fun unknownEnvironmentFallsBackToRelease() {
        assertEquals(AppConfig.Environment.Release, AppConfig.Environment.from("unknown"))
        assertEquals(AppConfig.Environment.Debug, AppConfig.Environment.from("debug"))
    }
}
