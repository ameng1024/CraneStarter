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

/** 登录页状态：提交中、发码中、倒计时、失败原因、是否已成功。 */
data class LoginUiState(
    val submitting: Boolean = false,
    val sendingCode: Boolean = false,
    val cooldown: Int = 0,
    val error: String? = null,
    val debugCode: String? = null,
    val signedIn: Boolean = false,
)

class LoginViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(LoginUiState())
    val state: StateFlow<LoginUiState> = _state.asStateFlow()
    private var ticker: Job? = null

    /** 账号或邮箱 + 密码登录。 */
    fun submit(account: String, password: String) {
        if (_state.value.submitting) return
        val issue = AuthValidation.accountIssue(account) ?: AuthValidation.passwordIssue(password)
        if (issue != null) {
            _state.value = _state.value.copy(error = issue)
            return
        }
        _state.value = _state.value.copy(submitting = true, error = null)
        viewModelScope.launch {
            _state.value = try {
                repository.login(account, password)
                LoginUiState(signedIn = true)
            } catch (error: Throwable) {
                LoginUiState(error = repository.messageOf(error))
            }
        }
    }

    /** 手机号验证码登录：先发码，再校验并登录。 */
    fun sendPhoneCode(phone: String) {
        val current = _state.value
        if (current.sendingCode || current.cooldown > 0) return
        val issue = AuthValidation.phoneIssue(phone)
        if (issue != null) {
            _state.value = current.copy(error = issue)
            return
        }
        _state.value = current.copy(sendingCode = true, error = null)
        viewModelScope.launch {
            try {
                val ticket = repository.sendPhoneCode(phone)
                _state.value = _state.value.copy(
                    sendingCode = false,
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

    fun submitPhone(phone: String, code: String) {
        if (_state.value.submitting) return
        val issue = AuthValidation.phoneIssue(phone) ?: AuthValidation.codeIssue(code)
        if (issue != null) {
            _state.value = _state.value.copy(error = issue)
            return
        }
        _state.value = _state.value.copy(submitting = true, error = null)
        viewModelScope.launch {
            _state.value = try {
                repository.loginByPhone(phone, code)
                LoginUiState(signedIn = true)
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
