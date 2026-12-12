package com.aurvis.crane.feature.auth

import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** 第三方登录：请求体怎么摆、后端返回体怎么读、绑定凭据什么时候过期。 */
class OAuthModelsTest {
    // 和 AuthRepository 用同一套 JSON 配置：值为 null 的字段不带
    private val json = Json { encodeDefaults = true; explicitNulls = false }

    @Test
    fun weChatOnlySendsTheAuthorizationCode() {
        val payload = oauthLoginPayload(ThirdPartyProvider.WeChat, ThirdPartyCredentials.WeChatCode("code-1"))

        assertEquals("""{"provider":"wechat","code":"code-1"}""", json.encodeToString(payload))
    }

    @Test
    fun qqSendsAccessTokenAndOpenId() {
        val payload = oauthLoginPayload(
            ThirdPartyProvider.QQ,
            ThirdPartyCredentials.QQToken(accessToken = "at-1", openId = "o-1"),
        )

        assertEquals("""{"provider":"qq","access_token":"at-1","open_id":"o-1"}""", json.encodeToString(payload))
    }

    @Test
    fun firstLoginOnlyBringsABindTicket() {
        // 后端没给登录态时，登录态的几个字段都是空串；昵称取的是第三方平台上的
        val body = """
            {"bind_required":true,"ticket":"ticket-1","provider":"wechat","nickname":"小明",
             "token":"","user_id":"","username":"","phone":"","role":""}
        """.trimIndent()

        val result = json.decodeFromString(OAuthLoginResponse.serializer(), body).toResult()

        assertEquals(OAuthLoginResult.BindRequired(nickname = "小明", ticket = "ticket-1"), result)
    }

    @Test
    fun boundIdentitySignsInDirectly() {
        val body = """
            {"bind_required":false,"provider":"wechat","nickname":"账号昵称",
             "token":"token-1","user_id":"u-1","username":"user_u-1","phone":"13800138000","role":"user"}
        """.trimIndent()

        val result = json.decodeFromString(OAuthLoginResponse.serializer(), body).toResult()

        assertEquals(
            OAuthLoginResult.SignedIn(
                AuthUser(
                    token = "token-1",
                    userId = "u-1",
                    username = "user_u-1",
                    nickname = "账号昵称",
                    phone = "13800138000",
                    role = "user",
                ),
            ),
            result,
        )
    }

    @Test
    fun bindTicketIsUsableUntilItExpires() {
        val session = OAuthBindSession()
        session.save(PendingOAuthBind(ThirdPartyProvider.QQ, "阿强", "ticket-1", expiresAtMillis = 1_000))

        assertEquals("ticket-1", session.peek(now = 999)?.ticket)
        assertNull("到期后不能再拿来绑定", session.peek(now = 1_000))
    }

    @Test
    fun bindTicketIsDroppedAfterLeavingTheFlow() {
        val session = OAuthBindSession()
        session.save(PendingOAuthBind(ThirdPartyProvider.WeChat, "小明", "ticket-1", expiresAtMillis = 1_000))

        session.clear()

        assertNull(session.peek(now = 0))
    }
}
