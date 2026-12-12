package com.aurvis.crane.feature.auth

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** 登录/注册成功后的返回体，与 `dto.LoginResponse` 对齐。 */
@Serializable
data class AuthUser(
    val token: String,
    @SerialName("user_id") val userId: String = "",
    val username: String = "",
    val nickname: String = "",
    val phone: String = "",
    val role: String = "",
) {
    /** 手机号注册的账号 username 是占位串，优先用昵称展示。 */
    val displayName: String get() = nickname.ifBlank { phone.ifBlank { username } }
}

/** `POST /api/v1/auth/login` 请求体，`audience=web` 才允许普通用户登录。 */
@Serializable
internal data class LoginPayload(
    val type: String = "account",
    val audience: String = "web",
    val username: String,
    val password: String,
)

/** 发码结果；本地未配 SMTP 时后端会在 `debug_code` 里回验证码。 */
@Serializable
data class ResetCodeTicket(
    @SerialName("expires_in") val expiresIn: Int = 600,
    val cooldown: Int = 60,
    @SerialName("debug_code") val debugCode: String? = null,
)

/** `POST /api/v1/auth/login` 的手机号验证码登录请求体。 */
@Serializable
internal data class PhoneLoginPayload(
    val phone: String,
    val code: String,
)

/** `POST /api/v1/auth/phone/code` 请求体，场景固定 login。 */
@Serializable
internal data class PhoneCodePayload(
    val phone: String,
    val scene: String,
)

/** `/account/profile` 返回体里 App 要展示的部分。 */
@Serializable
data class AccountProfile(
    val id: String = "",
    val username: String = "",
    val nickname: String = "",
    val email: String = "",
    val phone: String = "",
    val role: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("last_login_at") val lastLoginAt: String = "",
)
