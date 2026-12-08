package com.aurvis.crane.feature.feedback

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.core.network.ApiError
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

/** 提交状态：空闲 / 提交中 / 已提交 / 失败。 */
data class FeedbackUiState(
    val submitting: Boolean = false,
    val submitted: Boolean = false,
    val failed: Boolean = false,
)

class FeedbackViewModel(private val repository: FeedbackRepository) : ViewModel() {
    private val _state = MutableStateFlow(FeedbackUiState())
    val state: StateFlow<FeedbackUiState> = _state.asStateFlow()

    fun submit(content: String, contact: String) {
        if (_state.value.submitting) return
        _state.value = FeedbackUiState(submitting = true)
        viewModelScope.launch {
            _state.value = try {
                repository.submit(content, contact)
                FeedbackUiState(submitted = true)
            } catch (error: ApiError) {
                // 文案统一走通用失败提示，具体原因已写进日志。
                FeedbackUiState(failed = true)
            }
        }
    }

    /** 关掉结果面板，回到可继续填写的表单。 */
    fun reset() {
        _state.value = FeedbackUiState()
    }
}
