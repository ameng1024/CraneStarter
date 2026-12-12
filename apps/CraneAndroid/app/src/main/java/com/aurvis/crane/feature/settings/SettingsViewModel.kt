package com.aurvis.crane.feature.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.aurvis.crane.core.storage.FileCache
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** 设置页只关心缓存大小，读写都压在 IO 线程。 */
class SettingsViewModel(private val cache: FileCache) : ViewModel() {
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

    suspend fun clearCache(): Boolean = withContext(Dispatchers.IO) {
        val cleared = cache.clear()
        val remaining = cache.sizeBytes()
        _cacheSizeBytes.value = remaining
        cleared && remaining == 0L
    }
}
