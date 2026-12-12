package com.aurvis.crane.feature.profile

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.feature.auth.AccountProfile
import com.aurvis.crane.feature.auth.AccountSecurity
import com.aurvis.crane.feature.auth.AuthRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class ProfileUiState(
    val profile: AccountProfile? = null,
    val security: AccountSecurity? = null,
    val loading: Boolean = false,
    val error: String? = null,
    val detailsError: String? = null,
    val nicknameDraft: String? = null,
    val saving: Boolean = false,
    val saveError: String? = null,
)

internal fun String.isValidNickname(): Boolean =
    trim().let { it.codePointCount(0, it.length) in 1..50 }

class ProfileAccountViewModel(private val repository: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(ProfileUiState())
    val state: StateFlow<ProfileUiState> = _state.asStateFlow()
    private var detailsJob: Job? = null

    fun load() {
        if (_state.value.loading || _state.value.saving) return
        _state.value = _state.value.copy(loading = true, error = null)
        viewModelScope.launch {
            try {
                val profile = repository.profile()
                _state.value = _state.value.copy(profile = profile, loading = false)
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                _state.value = _state.value.copy(loading = false, error = repository.messageOf(error))
            }
        }
    }

    fun loadDetails() {
        if (detailsJob?.isActive == true) return
        _state.value = _state.value.copy(detailsError = null)
        detailsJob = viewModelScope.launch {
            try {
                val overview = repository.overview()
                val current = _state.value
                _state.value = current.copy(
                    profile = current.profile ?: overview.profile,
                    security = overview.security,
                )
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                _state.value = _state.value.copy(detailsError = repository.messageOf(error))
            }
        }
    }

    fun editNickname(value: String?) {
        if (!_state.value.saving) _state.value = _state.value.copy(nicknameDraft = value, saveError = null)
    }

    fun saveNickname() {
        val current = _state.value
        val nickname = current.nicknameDraft?.trim() ?: return
        if (current.saving || current.loading || !nickname.isValidNickname() || current.profile?.nickname == nickname) return
        _state.value = current.copy(saving = true, saveError = null)
        viewModelScope.launch {
            try {
                val profile = repository.updateNickname(nickname)
                _state.value = _state.value.copy(profile = profile, saving = false, nicknameDraft = null)
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                _state.value = _state.value.copy(saving = false, saveError = repository.messageOf(error))
            }
        }
    }
}
