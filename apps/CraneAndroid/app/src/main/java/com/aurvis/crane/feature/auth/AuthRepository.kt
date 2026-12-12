package com.aurvis.crane.feature.auth

import com.aurvis.crane.core.network.ApiClient
import com.aurvis.crane.core.network.ApiError
import com.aurvis.crane.core.presence.PresenceReporter
import com.aurvis.crane.core.storage.SessionStore
import kotlinx.serialization.json.Json

/**
 * 账号相关的接口封装：只服务登录与退出。注册、找回密码在官网完成。
 * Token 落盘交给 [SessionStore]，页面只拿 [AuthUser] 或异常。
 */
class AuthRepository(
    private val api: ApiClient,
    private val session: SessionStore,
    private val presence: PresenceReporter,
) {
    private val json = Json { encodeDefaults = true }

    suspend fun login(account: String, password: String): AuthUser {
        val payload = LoginPayload(username = account.trim(), password = password)
        val user = api.post(
            path = "/api/v1/auth/login",
            body = json.encodeToString(LoginPayload.serializer(), payload),
            deserializer = AuthUser.serializer(),
        )
        session.save(user.token, user.displayName, email = null, role = user.role)
        return user
    }

    /** 发送登录用手机验证码；注册、找回的验证码由官网发。 */
    suspend fun sendPhoneCode(phone: String): ResetCodeTicket {
        val payload = PhoneCodePayload(phone = phone.trim(), scene = "login")
        return api.post(
            path = "/api/v1/auth/phone/code",
            body = json.encodeToString(PhoneCodePayload.serializer(), payload),
            deserializer = ResetCodeTicket.serializer(),
        )
    }

    /** 手机号 + 验证码登录，验证码由 [sendPhoneCode] 下发。 */
    suspend fun loginByPhone(phone: String, code: String): AuthUser {
        val payload = PhoneLoginPayload(phone = phone.trim(), code = code.trim())
        val user = api.post(
            path = "/api/v1/auth/phone/login",
            body = json.encodeToString(PhoneLoginPayload.serializer(), payload),
            deserializer = AuthUser.serializer(),
        )
        session.save(user.token, user.displayName, email = null, role = user.role)
        return user
    }

    /** 退出登录：先下线、再通知服务端作废 Token，任何一步失败都照样清本机，避免卡在登录态。 */
    suspend fun logout() {
        presence.offline()
        runCatching { api.postAck("/api/v1/auth/logout", "{}") }
        session.clear()
    }

    /** 拉完整资料；401 说明 Token 已失效，直接清掉本机登录态。 */
    suspend fun profile(): AccountProfile = try {
        api.get("/api/v1/account/profile", AccountProfile.serializer())
    } catch (error: ApiError.Unauthorized) {
        session.clear()
        throw error
    }

    /** 把校验失败的文案翻译成页面能直接展示的中文。 */
    fun messageOf(error: Throwable): String = when (error) {
        is ApiError.Business -> error.message.orEmpty().ifBlank { DEFAULT_ERROR }
        is ApiError.Http -> error.message.orEmpty().ifBlank { DEFAULT_ERROR }
        is ApiError.Transport -> "网络连接失败，请检查网络后重试"
        is ApiError.Unauthorized -> "登录已过期，请重新登录"
        is ApiError.Decoding, is ApiError.Cancelled -> DEFAULT_ERROR
        else -> error.message?.ifBlank { DEFAULT_ERROR } ?: DEFAULT_ERROR
    }

    private companion object {
        const val DEFAULT_ERROR = "操作失败，请稍后重试"
    }
}
