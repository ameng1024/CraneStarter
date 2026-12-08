package com.aurvis.crane.core.paging

import com.aurvis.crane.core.network.ApiError
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

/** 分页列表的可渲染状态。 */
data class PagingState<T>(
    val items: List<T> = emptyList(),
    val isLoading: Boolean = false,
    val endReached: Boolean = false,
    val error: String? = null,
) {
    val isEmpty: Boolean get() = items.isEmpty() && !isLoading && error == null
}

/**
 * 通用分页器：只管页码、加载中与到底判断，翻页规则由 [loader] 决定。
 * 在 ViewModel 里持有，页面用 `loadMore()` 触发下一页，用 `refresh()` 重新拉第一页。
 */
class Paginator<T>(
    private val pageSize: Int = 20,
    private val loader: suspend (page: Int, pageSize: Int) -> List<T>,
) {
    private val _state = MutableStateFlow(PagingState<T>())
    val state: StateFlow<PagingState<T>> = _state.asStateFlow()

    private val mutex = Mutex()
    private var page = 0

    suspend fun refresh() {
        mutex.withLock {
            page = 0
            _state.value = PagingState(isLoading = true)
        }
        load(reset = true)
    }

    suspend fun loadMore() {
        val current = _state.value
        if (current.isLoading || current.endReached) return
        load(reset = false)
    }

    private suspend fun load(reset: Boolean) = mutex.withLock {
        if (_state.value.isLoading && !reset) return@withLock
        val next = if (reset) 1 else page + 1
        _state.value = _state.value.copy(isLoading = true, error = null)

        runCatching { loader(next, pageSize) }
            .onSuccess { loaded ->
                page = next
                val merged = if (reset) loaded else _state.value.items + loaded
                _state.value = PagingState(
                    items = merged,
                    isLoading = false,
                    endReached = loaded.size < pageSize,
                )
            }
            .onFailure { error ->
                _state.value = _state.value.copy(
                    isLoading = false,
                    error = error.message ?: ApiError.Transport("Load failed").message,
                )
            }
    }
}
