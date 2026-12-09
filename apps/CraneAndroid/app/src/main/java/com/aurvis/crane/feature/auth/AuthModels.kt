package com.aurvis.crane.feature.auth

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** 登录/注册成功后的返回体，与 `dto.LoginResponse` 对齐。 */
@Serializable
data class AuthUser(
    val token: String,
    @SerialName("user_id") val userId: String = "",
    val username: String = "",
    val role: String = "",
)

/** `POST /api/v1/auth/login` 请求体，`audience=web` 才允许普通用户登录。 */
@Serializable
internal data class LoginPayload(
    val type: String = "account",
    val audience: String = "web",
    val username: String,
    val password: String,
)

/** `POST /api/v1/auth/register` 请求体，`agree` 必须为 true。 */
@Serializable
internal data class RegisterPayload(
    val username: String,
    val email: String,
    val password: String,
    val code: String,
    val nickname: String = "",
    val agree: Boolean = true,
)

/** `POST /api/v1/auth/password/code` 请求体。 */
@Serializable
internal data class ResetCodePayload(
    val email: String,
    val scene: String = "reset",
)

/** 发码结果；本地未配 SMTP 时后端会在 `debug_code` 里回验证码。 */
@Serializable
data class ResetCodeTicket(
    @SerialName("expires_in") val expiresIn: Int = 600,
    val cooldown: Int = 60,
    @SerialName("debug_code") val debugCode: String? = null,
)

/** `POST /api/v1/auth/password/reset` 请求体。 */
@Serializable
internal data class ResetPasswordPayload(
    val email: String,
    val code: String,
    val password: String,
)

/** `/account/profile` 返回体里 App 要展示的部分。 */
@Serializable
data class AccountProfile(
    val id: String = "",
    val username: String = "",
    val nickname: String = "",
    val email: String = "",
    val role: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("last_login_at") val lastLoginAt: String = "",
)
