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

/** 找回密码两步：先发码，再用验证码换新密码。 */
enum class ResetStep { Email, Code, Done }

data class ResetUiState(
    val step: ResetStep = ResetStep.Email,
    val email: String = "",
    val sending: Boolean = false,
    val submitting: Boolean = false,
    val error: String? = null,
    val notice: String? = null,
    val cooldown: Int = 0,
    val debugCode: String? = null,
)

class ResetPasswordViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(ResetUiState())
    val state: StateFlow<ResetUiState> = _state.asStateFlow()
    private var ticker: Job? = null

    /** 第一步：校验邮箱并发码，成功后进第二步并开始 60 秒倒计时。 */
    fun requestCode(email: String) {
        if (_state.value.sending || _state.value.cooldown > 0) return
        val issue = AuthValidation.emailIssue(email)
        if (issue != null) {
            _state.value = _state.value.copy(error = issue)
            return
        }
        _state.value = _state.value.copy(sending = true, error = null, notice = null)
        viewModelScope.launch {
            try {
                val ticket = repository.sendResetCode(email)
                _state.value = _state.value.copy(
                    step = ResetStep.Code,
                    email = email.trim(),
                    sending = false,
                    notice = "验证码已发送，请查收邮箱",
                    debugCode = ticket.debugCode,
                    cooldown = ticket.cooldown.coerceAtLeast(0),
                )
                startCooldown()
            } catch (error: Throwable) {
                _state.value = _state.value.copy(sending = false, error = repository.messageOf(error))
            }
        }
    }

    /** 第二步：验证码 + 新密码提交。 */
    fun reset(code: String, password: String, confirm: String) {
        val current = _state.value
        if (current.submitting) return
        val issue = listOfNotNull(
            AuthValidation.codeIssue(code),
            AuthValidation.passwordIssue(password),
            if (password != confirm) "两次输入的密码不一致" else null,
        ).firstOrNull()
        if (issue != null) {
            _state.value = current.copy(error = issue)
            return
        }
        _state.value = current.copy(submitting = true, error = null)
        viewModelScope.launch {
            _state.value = try {
                repository.resetPassword(current.email, code, password)
                current.copy(step = ResetStep.Done, submitting = false, notice = null)
            } catch (error: Throwable) {
                current.copy(submitting = false, error = repository.messageOf(error))
            }
        }
    }

    /** 回到第一步改邮箱，倒计时继续走（服务端自己的冷却才是最终限制）。 */
    fun editEmail() {
        _state.value = _state.value.copy(step = ResetStep.Email, error = null, notice = null)
    }

    fun clearError() {
        _state.update { if (it.error == null) it else it.copy(error = null) }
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
