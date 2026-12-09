package com.aurvis.crane.feature.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

/** 注册页状态；成功后 `registered` 为真，页面切成「注册成功」面板。 */
data class RegisterUiState(
    val submitting: Boolean = false,
    val error: String? = null,
    val registered: Boolean = false,
    val username: String = "",
)

class RegisterViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(RegisterUiState())
    val state: StateFlow<RegisterUiState> = _state.asStateFlow()

    fun submit(username: String, email: String, password: String, confirm: String, agreed: Boolean) {
        if (_state.value.submitting) return
        val issue = listOfNotNull(
            AuthValidation.usernameIssue(username),
            AuthValidation.emailIssue(email),
            AuthValidation.passwordIssue(password),
            if (password != confirm) "两次输入的密码不一致" else null,
            if (!agreed) "请先阅读并同意用户协议与隐私政策" else null,
        ).firstOrNull()
        if (issue != null) {
            _state.value = RegisterUiState(error = issue)
            return
        }
        _state.value = RegisterUiState(submitting = true)
        viewModelScope.launch {
            _state.value = try {
                val user = repository.register(username, email, password)
                RegisterUiState(registered = true, username = user.username.ifBlank { username.trim() })
            } catch (error: Throwable) {
                RegisterUiState(error = repository.messageOf(error))
            }
        }
    }

    fun clearError() {
        if (_state.value.error != null) _state.value = _state.value.copy(error = null)
    }
}
