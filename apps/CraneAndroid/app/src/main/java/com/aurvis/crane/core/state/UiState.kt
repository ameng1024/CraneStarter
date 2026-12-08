package com.aurvis.crane.core.state

/**
 * 页面级状态：加载、空、错误、成功四态。
 * ViewModel 只暴露 [UiState]，页面用 `StateContainer` 渲染，不在 Composable 里判断 loading 布尔值。
 */
sealed interface UiState<out T> {
    /** 还没开始请求，展示占位即可。 */
    data object Idle : UiState<Nothing>

    /** 请求中。 */
    data object Loading : UiState<Nothing>

    /** 请求成功但没有数据。 */
    data object Empty : UiState<Nothing>

    /** 请求失败，[message] 已按 [com.aurvis.crane.core.network.ApiError] 转成可读文案。 */
    data class Error(val message: String) : UiState<Nothing>

    /** 请求成功。 */
    data class Success<T>(val data: T) : UiState<T>
}
