package com.aurvis.crane.feature.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

/** 登录页状态：提交中、失败原因、是否已成功。 */
data class LoginUiState(
    val submitting: Boolean = false,
    val error: String? = null,
    val signedIn: Boolean = false,
)

class LoginViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(LoginUiState())
    val state: StateFlow<LoginUiState> = _state.asStateFlow()

    fun submit(account: String, password: String) {
        if (_state.value.submitting) return
        val issue = AuthValidation.accountIssue(account) ?: AuthValidation.passwordIssue(password)
        if (issue != null) {
            _state.value = LoginUiState(error = issue)
            return
        }
        _state.value = LoginUiState(submitting = true)
        viewModelScope.launch {
            _state.value = try {
                repository.login(account, password)
                LoginUiState(signedIn = true)
            } catch (error: Throwable) {
                LoginUiState(error = repository.messageOf(error))
            }
        }
    }

    fun clearError() {
        if (_state.value.error != null) _state.value = _state.value.copy(error = null)
    }
}
