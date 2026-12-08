package com.aurvis.crane.feature.playground

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.core.storage.FileCache
import com.aurvis.crane.core.storage.SessionStore
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class PlaygroundViewModel(
    private val cache: FileCache,
    session: SessionStore,
) : ViewModel() {
    /** 登录态直接由 Token 推导，页面不自己维护布尔值。 */
    val loggedIn: StateFlow<Boolean> = session.token
        .map { !it.isNullOrBlank() }
        .stateIn(viewModelScope, SharingStarted.Eagerly, false)

    private val _cacheSizeBytes = MutableStateFlow(0L)
    val cacheSizeBytes: StateFlow<Long> = _cacheSizeBytes.asStateFlow()

    init {
        refreshCacheSize()
    }

    fun refreshCacheSize() {
        viewModelScope.launch(Dispatchers.IO) {
            _cacheSizeBytes.value = cache.sizeBytes()
        }
    }

    fun clearCache(onCleared: () -> Unit) {
        viewModelScope.launch {
            withContext(Dispatchers.IO) { cache.clear() }
            _cacheSizeBytes.value = withContext(Dispatchers.IO) { cache.sizeBytes() }
            onCleared()
        }
    }
}
