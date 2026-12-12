package com.aurvis.crane.feature.auth

/**
 * 表单校验，口径与后端 `dto.RegisterRequest` 的 binding 保持一致：
 * 前端先拦一遍，少一次无谓的请求往返；服务端仍然是最终裁决。
 */
object AuthValidation {
    private val EMAIL = Regex("^[^\\s@]+@[^\\s@]+\\.[^\\s@]+$")
    private val PHONE = Regex("^1[3-9]\\d{9}$")
    private val HAS_LETTER = Regex("[A-Za-z]")
    private val HAS_DIGIT = Regex("\\d")

    /** 密码登录的账号：用户名、邮箱、手机号都行，按写法分别校验。 */
    fun loginAccountIssue(account: String): String? {
        val value = account.trim()
        val isPhone = value.length == 11 && value.all { it.isDigit() }
        return when {
            value.isEmpty() -> "请填写用户名、邮箱或手机号"
            value.contains('@') -> emailIssue(value)
            isPhone -> phoneIssue(value)
            else -> usernameIssue(value)
        }
    }

    /** 重置密码的账号：手机号或邮箱。 */
    fun identityIssue(identity: String): String? {
        val value = identity.trim()
        return when {
            value.isEmpty() -> "请填写手机号或邮箱"
            value.contains('@') -> emailIssue(value)
            else -> phoneIssue(value)
        }
    }

    /** 昵称选填，填了最长 24 个字符，与后端 `nickname` 的 binding 一致。 */
    fun nicknameIssue(nickname: String): String? =
        if (nickname.trim().length > 24) "昵称最长 24 个字符" else null

    /** 两次输入的密码要一致；确认框还没填时不报错。 */
    fun confirmIssue(password: String, confirm: String): String? =
        if (confirm.isNotEmpty() && password != confirm) "两次输入的密码不一致" else null

    fun usernameIssue(username: String): String? {
        val value = username.trim()
        return when {
            value.isEmpty() -> "请填写用户名"
            value.length < 6 -> "用户名至少 6 个字符"
            value.length > 20 -> "用户名最长 20 个字符"
            value.any { it.isWhitespace() } -> "用户名不能包含空格"
            else -> null
        }
    }

    fun emailIssue(email: String): String? {
        val value = email.trim()
        return when {
            value.isEmpty() -> "请填写邮箱"
            value.length > 100 -> "邮箱过长"
            !EMAIL.matches(value) -> "邮箱格式不正确"
            else -> null
        }
    }

    fun passwordIssue(password: String): String? = when {
        password.length < 8 -> "密码至少 8 位"
        password.length > 64 -> "密码最长 64 位"
        !HAS_LETTER.containsMatchIn(password) || !HAS_DIGIT.containsMatchIn(password) ->
            "密码需同时包含字母和数字"
        else -> null
    }

    /** 国内手机号：11 位、1 开头、第二位 3–9，与后端 `isPhone` 一致。 */
    fun phoneIssue(phone: String): String? {
        val value = phone.trim()
        return when {
            value.isEmpty() -> "请填写手机号"
            !PHONE.matches(value) -> "请输入正确的 11 位手机号"
            else -> null
        }
    }

    fun codeIssue(code: String): String? = when {
        code.length != 6 -> "验证码为 6 位数字"
        !code.all { it.isDigit() } -> "验证码为 6 位数字"
        else -> null
    }
}
