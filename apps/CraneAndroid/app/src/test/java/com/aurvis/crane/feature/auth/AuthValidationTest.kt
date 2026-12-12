package com.aurvis.crane.feature.auth

import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** 表单校验与后端 binding 的口径对齐：这里守住 App 侧的第一道拦截。 */
class AuthValidationTest {
    @Test
    fun `login account accepts username, email or phone`() {
        assertNull(AuthValidation.loginAccountIssue("aurvis"))
        assertNull(AuthValidation.loginAccountIssue("aurvis@qq.com"))
        assertNull(AuthValidation.loginAccountIssue("13712340001"))
        assertEquals("请填写用户名、邮箱或手机号", AuthValidation.loginAccountIssue("   "))
        assertEquals("用户名至少 6 个字符", AuthValidation.loginAccountIssue("ab"))
        assertEquals("邮箱格式不正确", AuthValidation.loginAccountIssue("aurvis@"))
    }

    @Test
    fun `reset identity must be a phone number or an email`() {
        assertNull(AuthValidation.identityIssue("13712340001"))
        assertNull(AuthValidation.identityIssue("aurvis@qq.com"))
        assertEquals("请填写手机号或邮箱", AuthValidation.identityIssue(""))
        assertEquals("请输入正确的 11 位手机号", AuthValidation.identityIssue("aurvis"))
        assertEquals("邮箱格式不正确", AuthValidation.identityIssue("aurvis@"))
    }

    @Test
    fun `username rejects spaces and long input`() {
        assertNull(AuthValidation.usernameIssue(" crane_01 "))
        assertEquals("用户名不能包含空格", AuthValidation.usernameIssue("crane 01"))
        assertEquals("用户名最长 20 个字符", AuthValidation.usernameIssue("a".repeat(21)))
    }

    @Test
    fun `password requires letters and digits`() {
        assertNull(AuthValidation.passwordIssue("Crane2026x"))
        assertEquals("密码至少 8 位", AuthValidation.passwordIssue("Crane1"))
        assertEquals("密码需同时包含字母和数字", AuthValidation.passwordIssue("cranecrane"))
        assertEquals("密码需同时包含字母和数字", AuthValidation.passwordIssue("12345678"))
    }

    @Test
    fun `phone must be eleven digits starting with 1 3-9`() {
        assertNull(AuthValidation.phoneIssue("13712340001"))
        assertEquals("请填写手机号", AuthValidation.phoneIssue("  "))
        assertEquals("请输入正确的 11 位手机号", AuthValidation.phoneIssue("1371234000"))
        assertEquals("请输入正确的 11 位手机号", AuthValidation.phoneIssue("12712340001"))
        assertEquals("请输入正确的 11 位手机号", AuthValidation.phoneIssue("1371234000a"))
    }

    @Test
    fun `code must be six digits`() {
        assertNull(AuthValidation.codeIssue("123456"))
        assertEquals("验证码为 6 位数字", AuthValidation.codeIssue("12345"))
        assertEquals("验证码为 6 位数字", AuthValidation.codeIssue("12345a"))
    }

    @Test
    fun `nickname is optional but capped at 24 characters`() {
        assertNull(AuthValidation.nicknameIssue(""))
        assertNull(AuthValidation.nicknameIssue(" 小 crane "))
        assertEquals("昵称最长 24 个字符", AuthValidation.nicknameIssue("a".repeat(25)))
    }

    @Test
    fun `confirm password only reports a mismatch once it is filled in`() {
        assertNull(AuthValidation.confirmIssue("Crane2026x", ""))
        assertNull(AuthValidation.confirmIssue("Crane2026x", "Crane2026x"))
        assertEquals("两次输入的密码不一致", AuthValidation.confirmIssue("Crane2026x", "Crane2026y"))
    }
}

/** 密码登录请求体的字段拼装：手机号要走 `phone`，否则后端查不到手机号注册的账号。 */
class LoginPayloadTest {
    private val json = Json { encodeDefaults = true; explicitNulls = false }

    @Test
    fun `phone number goes to the phone field`() {
        val payload = loginPayload(" 13712340001 ", "Crane2026x")
        assertEquals("13712340001", payload.phone)
        assertNull(payload.username)
    }

    @Test
    fun `username and email go to the username field`() {
        assertEquals("aurvis", loginPayload(" aurvis ", "Crane2026x").username)
        assertEquals("aurvis@qq.com", loginPayload("aurvis@qq.com", "Crane2026x").username)
        assertNull(loginPayload("aurvis@qq.com", "Crane2026x").phone)
    }

    @Test
    fun `unused identifier is left out of the request body`() {
        val body = json.encodeToString(LoginPayload.serializer(), loginPayload("13712340001", "Crane2026x"))
        assertTrue(body.contains("\"phone\":\"13712340001\""))
        assertFalse(body.contains("username"))
        assertTrue(body.contains("\"audience\":\"web\""))
        assertTrue(body.contains("\"type\":\"account\""))
    }
}
