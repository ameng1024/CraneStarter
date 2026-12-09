package com.aurvis.crane.feature.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** 注册页状态；成功后 `registered` 为真，页面切成「注册成功」面板。 */
data class RegisterUiState(
    val submitting: Boolean = false,
    val sendingCode: Boolean = false,
    val cooldown: Int = 0,
    val error: String? = null,
    val notice: String? = null,
    val debugCode: String? = null,
    val registered: Boolean = false,
    val username: String = "",
)

class RegisterViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(RegisterUiState())
    val state: StateFlow<RegisterUiState> = _state.asStateFlow()
    private var ticker: Job? = null

    /**
     * 发送注册验证码。邮箱格式先本地拦一遍；成功后按后端返回的 cooldown 倒计时，
     * 本地没配 SMTP 时还会带 debug_code，方便联调。
     */
    fun sendCode(email: String) {
        val current = _state.value
        if (current.sendingCode || current.cooldown > 0) return
        val issue = AuthValidation.emailIssue(email)
        if (issue != null) {
            _state.value = current.copy(error = issue, notice = null)
            return
        }
        _state.value = current.copy(sendingCode = true, error = null, notice = null)
        viewModelScope.launch {
            try {
                val ticket = repository.sendCode(email, "register")
                _state.value = _state.value.copy(
                    sendingCode = false,
                    notice = "验证码已发送到 ${email.trim()}，10 分钟内有效",
                    debugCode = ticket.debugCode,
                    cooldown = ticket.cooldown.coerceAtLeast(0),
                )
                startCooldown()
            } catch (error: Throwable) {
                _state.value = _state.value.copy(
                    sendingCode = false,
                    error = repository.messageOf(error),
                )
            }
        }
    }

    fun submit(
        username: String,
        email: String,
        code: String,
        password: String,
        confirm: String,
        agreed: Boolean,
    ) {
        if (_state.value.submitting) return
        val issue = listOfNotNull(
            AuthValidation.usernameIssue(username),
            AuthValidation.emailIssue(email),
            AuthValidation.codeIssue(code),
            AuthValidation.passwordIssue(password),
            if (password != confirm) "两次输入的密码不一致" else null,
            if (!agreed) "请先阅读并同意用户协议与隐私政策" else null,
        ).firstOrNull()
        if (issue != null) {
            _state.value = _state.value.copy(error = issue)
            return
        }
        _state.value = _state.value.copy(submitting = true, error = null, notice = null)
        viewModelScope.launch {
            _state.value = try {
                val user = repository.register(username, email, password, code)
                RegisterUiState(
                    registered = true,
                    username = user.username.ifBlank { username.trim() },
                )
            } catch (error: Throwable) {
                _state.value.copy(submitting = false, error = repository.messageOf(error))
            }
        }
    }

    fun clearError() {
        if (_state.value.error != null) _state.value = _state.value.copy(error = null)
    }

    private fun startCooldown() {
        ticker?.cancel()
        ticker = viewModelScope.launch {
            while (_state.value.cooldown > 0) {
                delay(1_000)
                _state.update { it.copy(cooldown = (it.cooldown - 1).coerceAtLeast(0)) }
            }
        }
    }

    override fun onCleared() {
        ticker?.cancel()
        super.onCleared()
    }
}
