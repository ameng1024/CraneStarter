package com.aurvis.crane.core.network

import com.aurvis.crane.core.AppLog
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.KSerializer
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.HttpUrl.Companion.toHttpUrl
import java.util.concurrent.TimeUnit

/**
 * 最小网络客户端：OkHttp + kotlinx.serialization，统一拆信封、注入 Token、映射错误。
 * 业务层通过 `get`、`post` 或仅检查成功状态的请求更新数据。
 */
class ApiClient(
    baseUrl: String,
    private val tokenProvider: suspend () -> String?,
    /** 401 统一出口：清登录态并提示重新登录，业务层不用各写一遍。 */
    private val onUnauthorized: suspend () -> Unit = {},
) {
    private val base = baseUrl.toHttpUrl()
    private val json = Json {
        ignoreUnknownKeys = true
        isLenient = true
        explicitNulls = false
    }
    private val client = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .writeTimeout(30, TimeUnit.SECONDS)
        .build()

    suspend fun <T> get(
        path: String,
        deserializer: KSerializer<T>,
        query: Map<String, String> = emptyMap(),
    ): T = request("GET", path, null, query, deserializer)

    suspend fun <T> post(
        path: String,
        body: String,
        deserializer: KSerializer<T>,
    ): T = request("POST", path, body, emptyMap(), deserializer)

    suspend fun <T> put(
        path: String,
        body: String,
        deserializer: KSerializer<T>,
    ): T = request("PUT", path, body, emptyMap(), deserializer)

    /** 只关心成功与否的 POST：服务端返回 `data` 为空或不关心返回体时用这个。 */
    suspend fun postAck(path: String, body: String) = acknowledge("POST", path, body)

    /** 带请求体的 PUT，只关心成功与否，比如修改密码。 */
    suspend fun putAck(path: String, body: String) = acknowledge("PUT", path, body)

    suspend fun patchAck(path: String) = acknowledge("PATCH", path)

    private suspend fun acknowledge(method: String, path: String, body: String? = null) {
        val text = fetch(method, path, body, emptyMap())
        try {
            val envelope = json.parseToJsonElement(text).jsonObject
            val code = envelope["code"]?.jsonPrimitive?.contentOrNull?.toIntOrNull() ?: 0
            if (code != 0) {
                throw ApiError.Business(code, envelope["message"]?.jsonPrimitive?.contentOrNull.orEmpty())
            }
        } catch (error: ApiError) {
            throw error
        } catch (error: SerializationException) {
            AppLog.w("Decode failed: ${error.message}")
            throw ApiError.Decoding(error.message ?: "Decode error")
        }
    }

    private suspend fun <T> request(
        method: String,
        path: String,
        body: String?,
        query: Map<String, String>,
        deserializer: KSerializer<T>,
    ): T {
        val text = fetch(method, path, body, query)
        return try {
            val envelope = json.decodeFromString(ApiEnvelope.serializer(deserializer), text)
            if (envelope.code != 0) {
                throw ApiError.Business(envelope.code, envelope.message)
            }
            envelope.data ?: throw ApiError.Decoding("Response is missing data")
        } catch (error: ApiError) {
            throw error
        } catch (error: SerializationException) {
            AppLog.w("Decode failed: ${error.message}")
            throw ApiError.Decoding(error.message ?: "Decode error")
        }
    }

    /** 发请求、校验状态码，返回原始响应文本；业务解码交给调用方。 */
    private suspend fun fetch(
        method: String,
        path: String,
        body: String?,
        query: Map<String, String>,
    ): String = withContext(Dispatchers.IO) {
        val url = base.newBuilder()
            .addPathSegments(path.trim('/'))
            .apply { query.forEach { (key, value) -> addQueryParameter(key, value) } }
            .build()

        val builder = Request.Builder()
            .url(url)
            .header("Accept", "application/json")

        val attachedToken = tokenProvider()?.takeIf { it.isNotBlank() }
        attachedToken?.let { builder.header("Authorization", "Bearer $it") }

        when (method) {
            "GET" -> builder.get()
            "POST" -> builder.post(body.orEmpty().toRequestBody(JSON_MEDIA))
            "PATCH" -> builder.patch(body.orEmpty().toRequestBody(JSON_MEDIA))
            "PUT" -> builder.put(body.orEmpty().toRequestBody(JSON_MEDIA))
            "DELETE" -> builder.delete()
            else -> error("Unsupported method: $method")
        }

        val startedAt = System.currentTimeMillis()
        try {
            client.newCall(builder.build()).execute().use { response ->
                val text = response.body.string()
                AppLog.d("$method ${url.encodedPath} -> ${response.code} ${System.currentTimeMillis() - startedAt}ms")

                if (response.code == 401) {
                    // 只有带着 Token 还被拒才是登录态失效；登录接口 401 是账号密码错误。
                    if (attachedToken != null) {
                        AppLog.d("Unauthorized, clearing session")
                        onUnauthorized()
                    }
                    throw ApiError.Unauthorized
                }
                if (!response.isSuccessful) {
                    throw ApiError.Http(response.code, parseMessage(text) ?: "HTTP ${response.code}")
                }
                text
            }
        } catch (error: ApiError) {
            throw error
        } catch (error: IOException) {
            AppLog.w("Transport failed: ${error.message}")
            throw ApiError.Transport(error.message ?: "Network error")
        }
    }

    private fun parseMessage(text: String): String? = runCatching {
        json.parseToJsonElement(text).jsonObject["message"]?.jsonPrimitive?.contentOrNull
    }.getOrNull()

    private companion object {
        val JSON_MEDIA = "application/json; charset=utf-8".toMediaType()
    }
}
