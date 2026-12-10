package com.aurvis.crane.feature.messages

import androidx.annotation.StringRes
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.R
import com.aurvis.crane.core.network.ApiError
import java.time.Instant
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class InboxState(
    val items: List<InboxMessage> = emptyList(),
    val unread: Int = 0,
    val page: Int = 0,
    val hasMore: Boolean = false,
    val loading: Boolean = false,
    val updating: Boolean = false,
    val signInRequired: Boolean = false,
    @get:StringRes val error: Int? = null,
) {
    val busy: Boolean get() = loading || updating
}

class InboxViewModel(private val repository: MessageRepository) : ViewModel() {
    private val _state = MutableStateFlow(InboxState())
    val state = _state.asStateFlow()

    init { refresh() }

    fun refresh() = load(1)

    fun loadMore() {
        val current = _state.value
        if (current.hasMore) load(current.page + 1)
    }

    private fun load(page: Int) {
        val current = _state.value
        if (current.busy || current.signInRequired) return
        _state.value = current.copy(loading = true, error = null)
        viewModelScope.launch {
            try {
                val result = repository.inbox(page)
                _state.value = InboxState(
                    items = if (page == 1) result.items else (current.items + result.items).distinctBy { it.id },
                    unread = result.unread,
                    page = page,
                    hasMore = result.items.isNotEmpty() && page * MessageRepository.PAGE_SIZE < result.total,
                )
            } catch (error: Exception) {
                fail(error, current, R.string.messages_load_failed)
            }
        }
    }

    fun markRead(id: String) {
        if (_state.value.items.none { it.id == id && !it.isRead }) return
        updateReadState(id)
    }

    fun markAllRead() {
        if (_state.value.unread > 0) updateReadState(null)
    }

    private fun updateReadState(id: String?) {
        val current = _state.value
        if (current.busy || current.signInRequired) return
        _state.value = current.copy(updating = true, error = null)
        viewModelScope.launch {
            try {
                if (id == null) repository.markAllRead() else repository.markRead(id)
                val readAt = Instant.now().toString()
                _state.value = current.copy(
                    items = current.items.map { item ->
                        if (!item.isRead && (id == null || item.id == id)) item.copy(readAt = readAt) else item
                    },
                    unread = if (id == null) 0 else (current.unread - 1).coerceAtLeast(0),
                )
            } catch (error: Exception) {
                fail(error, current, R.string.messages_read_failed)
            }
        }
    }

    private fun fail(error: Exception, previous: InboxState, @StringRes fallback: Int) {
        if (error is CancellationException) throw error
        _state.value = if (error is ApiError.Unauthorized || error is ApiError.Business && error.code == 401) {
            InboxState(signInRequired = true)
        } else {
            previous.copy(error = fallback)
        }
    }
}
