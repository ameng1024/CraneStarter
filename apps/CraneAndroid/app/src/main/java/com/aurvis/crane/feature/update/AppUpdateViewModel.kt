package com.aurvis.crane.feature.update

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.network.ApiError
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** 手动检查的结果，只在设置页点击「检查更新」时产生。 */
sealed interface ManualCheckResult {
    data object UpToDate : ManualCheckResult

    /** 业务错误带服务端文案；网络错误给通用提示。 */
    data class Failed(val detail: String?) : ManualCheckResult
}

data class AppUpdateUiState(
    val checking: Boolean = false,
    /** 非空表示需要弹更新框；强制更新时不可关闭。 */
    val prompt: AppUpdateCheck? = null,
    val manualResult: ManualCheckResult? = null,
)

/**
 * 启动时静默检查一次版本，失败不打扰用户；设置页可以手动再查。
 * 弹不弹、是否强制由服务端策略决定，这里只负责取数与状态。
 */
class AppUpdateViewModel(
    private val checker: AppUpdateChecker,
    private val currentVersion: String = AppConfig.versionName,
) : ViewModel() {
    private val _state = MutableStateFlow(AppUpdateUiState())
    val state: StateFlow<AppUpdateUiState> = _state.asStateFlow()

    fun check(manual: Boolean = false) {
        if (_state.value.checking) return
        _state.update {
            it.copy(
                checking = true,
                manualResult = if (manual) null else it.manualResult,
            )
        }
        viewModelScope.launch {
            try {
                val result = checker.check(currentVersion)
                _state.update {
                    it.copy(
                        checking = false,
                        prompt = if (result.needsPrompt) result else it.prompt,
                        manualResult = if (manual && !result.needsPrompt) {
                            ManualCheckResult.UpToDate
                        } else {
                            null
                        },
                    )
                }
            } catch (error: CancellationException) {
                throw error
            } catch (error: ApiError) {
                _state.update {
                    it.copy(
                        checking = false,
                        manualResult = if (manual) {
                            ManualCheckResult.Failed((error as? ApiError.Business)?.message)
                        } else {
                            it.manualResult
                        },
                    )
                }
            }
        }
    }

    /** 强制更新时忽略关闭请求，返回键和点外部都关不掉。 */
    fun dismissPrompt() {
        val prompt = _state.value.prompt ?: return
        if (prompt.forceUpdate) return
        _state.update { it.copy(prompt = null) }
    }

    fun consumeManualResult() {
        _state.update { it.copy(manualResult = null) }
    }
}
