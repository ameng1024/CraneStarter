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

/**
 * `POST /api/v1/auth/login` 请求体，`audience=web` 才允许普通用户登录。
 * 用户名或邮箱放 `username`；手机号要放 `phone`，后端才会按手机号找账号。两个字段按需只带一个。
 */
@Serializable
internal data class LoginPayload(
    val type: String = "account",
    val audience: String = "web",
    val username: String? = null,
    val phone: String? = null,
    val password: String,
)

/** 发码结果；本地未配短信或 SMTP 时后端会在 `debug_code` 里回验证码。 */
@Serializable
data class ResetCodeTicket(
    @SerialName("expires_in") val expiresIn: Int = 600,
    val cooldown: Int = 60,
    @SerialName("debug_code") val debugCode: String? = null,
)

/** `POST /api/v1/auth/phone/login` 的手机号验证码登录请求体。 */
@Serializable
internal data class PhoneLoginPayload(
    val phone: String,
    val code: String,
)

/** `POST /api/v1/auth/phone/code` 请求体，scene 取 login、register、reset。 */
@Serializable
internal data class PhoneCodePayload(
    val phone: String,
    val scene: String,
)

/** `POST /api/v1/auth/password/code` 的邮箱验证码请求体，scene 省略时后端按 reset 处理。 */
@Serializable
internal data class EmailCodePayload(
    val email: String,
    val scene: String = "reset",
)

/** `POST /api/v1/auth/phone/register` 请求体：手机号注册不设密码，注册即登录。 */
@Serializable
internal data class PhoneRegisterPayload(
    val phone: String,
    val code: String,
    val nickname: String? = null,
    val agree: Boolean = true,
)

/** `POST /api/v1/auth/phone/password/reset` 请求体。 */
@Serializable
internal data class PhoneResetPayload(
    val phone: String,
    val code: String,
    val password: String,
)

/** `POST /api/v1/auth/password/reset` 请求体，邮箱验证码重置密码。 */
@Serializable
internal data class EmailResetPayload(
    val email: String,
    val code: String,
    val password: String,
)

/** `PUT /api/v1/account/password` 请求体。 */
@Serializable
internal data class ChangePasswordPayload(
    @SerialName("old_password") val oldPassword: String,
    @SerialName("new_password") val newPassword: String,
)

/** `POST /api/v1/account/bindings/phone/code` 请求体。 */
@Serializable
internal data class BindCodePayload(
    val phone: String,
)

/** 绑定验证码的下发结果；`code` 只在开发环境回传。 */
@Serializable
internal data class BindCodeTicket(
    val phone: String = "",
    val code: String = "",
    @SerialName("expires_in") val expiresIn: Int = 600,
)

/** `POST /api/v1/account/bindings` 请求体，App 只做手机号绑定。 */
@Serializable
internal data class BindPhonePayload(
    val provider: String = "phone",
    val code: String,
    val phone: String,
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

/** `GET /api/v1/account/overview` 里的安全概览。 */
@Serializable
data class AccountSecurity(
    @SerialName("phone_bound") val phoneBound: Boolean = false,
    val phone: String = "",
    val email: String = "",
    @SerialName("last_login_at") val lastLoginAt: String = "",
)

/** `GET /api/v1/account/overview` 返回体里 App 要用的部分，其余字段忽略。 */
@Serializable
data class AccountOverview(
    val profile: AccountProfile = AccountProfile(),
    val security: AccountSecurity = AccountSecurity(),
    val bindings: List<AccountBinding> = emptyList(),
)

@Serializable
data class AccountBinding(
    val provider: String = "",
    val bound: Boolean = false,
)

/** 第三方登录第一步的结果：直接登录，或者先去绑定手机号。 */
internal sealed interface OAuthLoginResult {
    data class SignedIn(val user: AuthUser) : OAuthLoginResult

    /** 后端签发的 ticket，绑定手机号时带上它证明「这个第三方身份已经核实过」。 */
    data class BindRequired(val nickname: String, val ticket: String) : OAuthLoginResult
}

/** `POST /api/v1/auth/oauth/login` 请求体：微信带授权码，QQ 带 access_token 和 open_id。 */
@Serializable
internal data class OAuthLoginPayload(
    val provider: String,
    val code: String? = null,
    @SerialName("access_token") val accessToken: String? = null,
    @SerialName("open_id") val openId: String? = null,
)

/**
 * `POST /api/v1/auth/oauth/login` 返回体。身份已绑定手机号时就是登录态本身；
 * 第一次登录时 `bind_required` 为 true，只带一张限时 ticket 和第三方昵称。
 */
@Serializable
internal data class OAuthLoginResponse(
    @SerialName("bind_required") val bindRequired: Boolean = false,
    /** 后端核实过的渠道，wechat 或 qq。 */
    val provider: String = "",
    val ticket: String = "",
    val nickname: String = "",
    val token: String = "",
    @SerialName("user_id") val userId: String = "",
    val username: String = "",
    val phone: String = "",
    val role: String = "",
) {
    val user: AuthUser get() = AuthUser(token, userId, username, nickname, phone, role)
}

/** `POST /api/v1/auth/oauth/phone/code` 请求体。 */
@Serializable
internal data class OAuthSendCodePayload(
    val ticket: String,
    val phone: String,
)

/** `POST /api/v1/auth/oauth/bind` 请求体，绑定即登录。 */
@Serializable
internal data class OAuthBindPayload(
    val ticket: String,
    val phone: String,
    val code: String,
    val agree: Boolean = true,
)

/** 把 SDK 给的凭据摆成后端要的请求体；密钥不经过客户端。 */
internal fun oauthLoginPayload(
    provider: ThirdPartyProvider,
    credentials: ThirdPartyCredentials,
): OAuthLoginPayload = when (credentials) {
    is ThirdPartyCredentials.WeChatCode -> OAuthLoginPayload(provider.id, code = credentials.code)
    is ThirdPartyCredentials.QQToken -> OAuthLoginPayload(
        provider.id,
        accessToken = credentials.accessToken,
        openId = credentials.openId,
    )
}

internal fun OAuthLoginResponse.toResult(): OAuthLoginResult =
    if (bindRequired) OAuthLoginResult.BindRequired(nickname, ticket) else OAuthLoginResult.SignedIn(user)
