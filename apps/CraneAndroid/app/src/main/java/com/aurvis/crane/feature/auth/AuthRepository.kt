package com.aurvis.crane.feature.auth

import com.aurvis.crane.core.network.ApiClient
import com.aurvis.crane.core.network.ApiError
import com.aurvis.crane.core.presence.PresenceReporter
import com.aurvis.crane.core.storage.SessionStore
import kotlinx.serialization.encodeToString
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

/**
 * 账号相关的接口封装：登录、注册、重置密码，加上账号安全页要用的概览、改密码、绑定手机。
 * Token 落盘交给 [SessionStore]，页面只拿 [AuthUser] 或异常。
 */
class AuthRepository(
    private val api: ApiClient,
    private val session: SessionStore,
    private val presence: PresenceReporter,
) {
    // 请求体里的可空字段为空时不带，后端的 omitempty 校验才认
    private val json = Json { encodeDefaults = true; explicitNulls = false }

    /** 账号密码登录，用户名、邮箱、手机号都行；字段怎么放见 [loginPayload]。 */
    suspend fun login(account: String, password: String): AuthUser =
        signIn(postUser("/api/v1/auth/login", loginPayload(account, password)))

    /** 发送手机验证码，scene 取 login、register、reset，三者共用同一个短信模板。 */
    suspend fun sendPhoneCode(phone: String, scene: String): ResetCodeTicket = api.post(
        path = "/api/v1/auth/phone/code",
        body = json.encodeToString(PhoneCodePayload(phone = phone.trim(), scene = scene)),
        deserializer = ResetCodeTicket.serializer(),
    )

    /** 手机号 + 验证码登录，验证码由 [sendPhoneCode] 下发。 */
    suspend fun loginByPhone(phone: String, code: String): AuthUser =
        signIn(postUser("/api/v1/auth/phone/login", PhoneLoginPayload(phone.trim(), code.trim())))

    /** 手机号注册，注册即登录。这一步不设密码，要用密码登录得先走一次重置密码。 */
    suspend fun registerByPhone(phone: String, code: String, nickname: String?): AuthUser {
        val name = nickname?.trim().orEmpty()
        return signIn(
            postUser(
                "/api/v1/auth/phone/register",
                PhoneRegisterPayload(phone = phone.trim(), code = code.trim(), nickname = name.ifEmpty { null }),
            ),
        )
    }

    /**
     * 第三方登录（微信 / QQ）第一步：把 SDK 给的凭据交给后端向平台核实。
     * 这个身份绑过手机号就直接登录并落盘；没绑过则返回 ticket，由页面走 [oauthBind]。
     */
    internal suspend fun oauthLogin(provider: ThirdPartyProvider, credentials: ThirdPartyCredentials): OAuthLoginResult {
        val response = api.post(
            path = "/api/v1/auth/oauth/login",
            body = json.encodeToString(oauthLoginPayload(provider, credentials)),
            deserializer = OAuthLoginResponse.serializer(),
        )
        return when (val result = response.toResult()) {
            is OAuthLoginResult.SignedIn -> OAuthLoginResult.SignedIn(signIn(result.user))
            is OAuthLoginResult.BindRequired -> result
        }
    }

    /** 重置密码用的验证码：填的是邮箱就走邮件，否则走短信。 */
    suspend fun sendResetCode(identity: String): ResetCodeTicket {
        val value = identity.trim()
        return if (value.contains('@')) {
            api.post(
                path = "/api/v1/auth/password/code",
                body = json.encodeToString(EmailCodePayload(email = value)),
                deserializer = ResetCodeTicket.serializer(),
            )
        } else {
            sendPhoneCode(value, scene = "reset")
        }
    }

    /** 用验证码重置密码。成功后服务端会让旧的登录态全部失效。 */
    suspend fun resetPassword(identity: String, code: String, newPassword: String) {
        val value = identity.trim()
        if (value.contains('@')) {
            api.postAck(
                path = "/api/v1/auth/password/reset",
                body = json.encodeToString(EmailResetPayload(value, code.trim(), newPassword)),
            )
        } else {
            api.postAck(
                path = "/api/v1/auth/phone/password/reset",
                body = json.encodeToString(PhoneResetPayload(value, code.trim(), newPassword)),
            )
        }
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

    suspend fun updateNickname(nickname: String): AccountProfile =
        api.put(
            path = "/api/v1/account/profile",
            body = json.encodeToString(UpdateNicknamePayload(nickname)),
            deserializer = AccountProfile.serializer(),
        )

    /** 账号安全页的数据：资料加安全概览。 */
    suspend fun overview(): AccountOverview = try {
        api.get("/api/v1/account/overview", AccountOverview.serializer())
    } catch (error: ApiError.Unauthorized) {
        session.clear()
        throw error
    }

    suspend fun changePassword(oldPassword: String, newPassword: String) {
        api.putAck(
            path = "/api/v1/account/password",
            body = json.encodeToString(ChangePasswordPayload(oldPassword, newPassword)),
        )
    }

    /**
     * 只清本机登录态。改密码成功后服务端已经让所有登录态失效，
     * 再去调退出接口只会拿到 401，所以这里不请求，直接下线并清掉 Token。
     */
    suspend fun clearSession() {
        presence.offline()
        session.clear()
    }

    /** 绑定手机前的验证码。 */
    internal suspend fun sendBindCode(phone: String): BindCodeTicket = api.post(
        path = "/api/v1/account/bindings/phone/code",
        body = json.encodeToString(BindCodePayload(phone.trim())),
        deserializer = BindCodeTicket.serializer(),
    )

    /** 第三方登录绑定手机号的验证码；ticket 证明第三方身份已经核实过，没有它后端不发短信。 */
    internal suspend fun sendOAuthBindCode(ticket: String, phone: String): ResetCodeTicket = api.post(
        path = "/api/v1/auth/oauth/phone/code",
        body = json.encodeToString(OAuthSendCodePayload(ticket = ticket, phone = phone.trim())),
        deserializer = ResetCodeTicket.serializer(),
    )

    /** 用短信验证码把第三方身份绑到手机号上，绑定即登录。 */
    internal suspend fun oauthBind(ticket: String, phone: String, code: String): AuthUser = signIn(
        postUser(
            "/api/v1/auth/oauth/bind",
            OAuthBindPayload(ticket = ticket, phone = phone.trim(), code = code.trim()),
        ),
    )

    suspend fun bindPhone(phone: String, code: String) {
        api.postAck(
            path = "/api/v1/account/bindings",
            body = json.encodeToString(BindPhonePayload(code = code.trim(), phone = phone.trim())),
        )
    }

    suspend fun sendBindEmailCode(email: String): ResetCodeTicket = api.post(
        path = "/api/v1/account/bindings/email/code",
        body = json.encodeToString(BindEmailPayload(email.trim())),
        deserializer = ResetCodeTicket.serializer(),
    )

    suspend fun bindEmail(email: String, code: String) {
        api.postAck("/api/v1/account/bindings/email", json.encodeToString(BindEmailPayload(email.trim(), code.trim())))
    }

    suspend fun bindOAuth(provider: ThirdPartyProvider, credentials: ThirdPartyCredentials) {
        api.postAck("/api/v1/account/bindings/oauth", json.encodeToString(oauthLoginPayload(provider, credentials)))
    }

    suspend fun deleteAccount(username: String, password: String) {
        api.postAck("/api/v1/account/delete", json.encodeToString(DeleteAccountPayload(username, password)))
        session.clear()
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

    private suspend inline fun <reified T> postUser(path: String, payload: T): AuthUser = api.post(
        path = path,
        body = json.encodeToString(payload),
        deserializer = AuthUser.serializer(),
    )

    /** 登录、注册成功后统一落盘：Token 和账号摘要一起写进 SessionStore。 */
    private suspend fun signIn(user: AuthUser): AuthUser {
        session.save(user.token, user.displayName, email = null, role = user.role)
        return user
    }

    private companion object {
        const val DEFAULT_ERROR = "操作失败，请稍后重试"
    }
}

@Serializable
private data class UpdateNicknamePayload(val nickname: String)

@Serializable
private data class BindEmailPayload(val email: String, val code: String? = null)

@Serializable
private data class DeleteAccountPayload(
    @kotlinx.serialization.SerialName("confirm_name") val username: String,
    val password: String,
)

/**
 * 密码登录的请求体。用户名、邮箱、手机号都能登，但手机号必须放 `phone` 字段，
 * 后端才会按手机号找账号；放进 `username` 会去查用户名，手机号注册的账号就查不到。
 */
internal fun loginPayload(account: String, password: String): LoginPayload {
    val value = account.trim()
    val isPhone = value.length == 11 && value.all { it.isDigit() }
    return if (!value.contains('@') && isPhone) {
        LoginPayload(phone = value, password = password)
    } else {
        LoginPayload(username = value, password = password)
    }
}
