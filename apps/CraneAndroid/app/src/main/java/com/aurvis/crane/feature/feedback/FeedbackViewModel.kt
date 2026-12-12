package com.aurvis.crane.feature.feedback

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.core.network.ApiError
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

/** 提交状态：空闲 / 提交中 / 已提交 / 失败（带服务端给出的原因）。 */
data class FeedbackUiState(
    val submitting: Boolean = false,
    val submitted: Boolean = false,
    val failed: Boolean = false,
    val errorDetail: String? = null,
)

class FeedbackViewModel(private val repository: FeedbackRepository) : ViewModel() {
    private val _state = MutableStateFlow(FeedbackUiState())
    val state: StateFlow<FeedbackUiState> = _state.asStateFlow()

    fun submit(kind: FeedbackKind, content: String, contact: String) {
        if (_state.value.submitting || _state.value.submitted || !FeedbackRepository.valid(content, contact)) return
        _state.value = FeedbackUiState(submitting = true)
        viewModelScope.launch {
            _state.value = try {
                repository.submit(kind, content, contact)
                FeedbackUiState(submitted = true)
            } catch (error: ApiError) {
                // 业务校验失败时把服务端文案带出来（比如内容太短），网络类错误只给通用提示。
                FeedbackUiState(
                    failed = true,
                    errorDetail = (error as? ApiError.Business)?.message,
                )
            }
        }
    }

    /** 关掉结果面板，回到可继续填写的表单。 */
    fun reset() {
        _state.value = FeedbackUiState()
    }
}
