package com.aurvis.crane.feature.profile

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.feature.auth.AccountProfile
import com.aurvis.crane.feature.auth.AuthRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

/** 「我的」页的账号资料：登录后拉一次 `/account/profile`，失败只提示、不阻塞页面。 */
data class ProfileUiState(
    val profile: AccountProfile? = null,
    val loading: Boolean = false,
    val error: String? = null,
)

class ProfileAccountViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(ProfileUiState())
    val state: StateFlow<ProfileUiState> = _state.asStateFlow()

    fun load() {
        if (_state.value.loading) return
        _state.value = _state.value.copy(loading = true, error = null)
        viewModelScope.launch {
            _state.value = try {
                ProfileUiState(profile = repository.profile())
            } catch (error: Throwable) {
                ProfileUiState(error = repository.messageOf(error))
            }
        }
    }
}
