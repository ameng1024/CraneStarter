package com.aurvis.crane.feature.profile

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.feature.auth.AccountProfile
import com.aurvis.crane.feature.auth.AccountSecurity
import com.aurvis.crane.feature.auth.AuthRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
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
    private var saveDelay: Job? = null

    fun load() {
        if (_state.value.loading || _state.value.saving || saveDelay?.isActive == true) return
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

    fun editNickname(value: String) {
        _state.value = _state.value.copy(nicknameDraft = value, saveError = null)
        scheduleSave()
    }

    fun retryNickname() {
        _state.value = _state.value.copy(saveError = null)
        scheduleSave()
    }

    private fun scheduleSave() {
        saveDelay?.cancel()
        val current = _state.value
        val draft = current.nicknameDraft ?: return
        if (current.saving || !draft.isValidNickname() || draft.trim() == current.profile?.nickname) return

        saveDelay = viewModelScope.launch {
            delay(600)
            state.first { !it.loading }
            saveNickname(draft.trim())
        }
    }

    private fun saveNickname(nickname: String) {
        val current = _state.value
        if (current.saving || current.profile?.nickname == nickname) return
        _state.value = current.copy(saving = true)
        // 请求发出后不取消，后续输入排队，避免旧请求覆盖新昵称。
        viewModelScope.launch {
            try {
                val profile = repository.updateNickname(nickname)
                _state.value = _state.value.copy(profile = profile, saving = false)
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                val latest = _state.value
                _state.value = latest.copy(
                    saving = false,
                    saveError = if (latest.nicknameDraft?.trim() == nickname) repository.messageOf(error) else null,
                )
            }
            if (_state.value.nicknameDraft?.trim() != nickname) scheduleSave()
        }
    }
}
