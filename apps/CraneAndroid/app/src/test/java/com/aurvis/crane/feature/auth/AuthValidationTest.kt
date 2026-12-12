package com.aurvis.crane.feature.auth

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** 表单校验与后端 binding 的口径对齐：这里守住 App 侧的第一道拦截。 */
class AuthValidationTest {
    @Test
    fun `account accepts username or email`() {
        assertNull(AuthValidation.accountIssue("aurvis"))
        assertNull(AuthValidation.accountIssue("aurvis@qq.com"))
        assertEquals("请填写账号或邮箱", AuthValidation.accountIssue("   "))
        assertEquals("用户名至少 6 个字符", AuthValidation.accountIssue("ab"))
        assertEquals("邮箱格式不正确", AuthValidation.accountIssue("aurvis@"))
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
}
