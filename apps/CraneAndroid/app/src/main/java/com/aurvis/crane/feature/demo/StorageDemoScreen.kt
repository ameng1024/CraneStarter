package com.aurvis.crane.feature.demo

import android.text.format.Formatter
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.PrimaryButton
import com.aurvis.crane.core.storage.FileCache
import com.aurvis.crane.core.storage.LocalKeyValueStore
import com.aurvis.crane.core.storage.SessionStore
import androidx.compose.runtime.rememberCoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class StorageDemoViewModel(
    private val store: LocalKeyValueStore,
    private val cache: FileCache,
) : ViewModel() {
    val counter = store.counter
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), 0)

    private val _fileContent = MutableStateFlow<String?>(null)
    val fileContent = _fileContent.asStateFlow()

    private val _fileSize = MutableStateFlow(0L)
    val fileSize = _fileSize.asStateFlow()

    fun increment() {
        viewModelScope.launch { store.incrementCounter() }
    }

    fun reset() {
        viewModelScope.launch { store.resetCounter() }
    }

    fun writeSample(text: String) {
        viewModelScope.launch {
            val size = withContext(Dispatchers.IO) { cache.write(FILE_NAME, text) }
            _fileSize.value = size ?: 0
            _fileContent.value = withContext(Dispatchers.IO) { cache.read(FILE_NAME) }
        }
    }

    fun readFile() {
        viewModelScope.launch {
            _fileContent.value = withContext(Dispatchers.IO) { cache.read(FILE_NAME) }
            _fileSize.value = withContext(Dispatchers.IO) { cache.sizeBytes() }
        }
    }

    fun clearCache() {
        viewModelScope.launch {
            withContext(Dispatchers.IO) { cache.clear() }
            _fileContent.value = null
            _fileSize.value = withContext(Dispatchers.IO) { cache.sizeBytes() }
        }
    }

    private companion object {
        const val FILE_NAME = "demo.txt"
    }
}

/**
 * 本地存储示例：DataStore 存计数，FileCache 存文本文件，两者都从容器拿、不 new。
 */
@Composable
fun StorageDemoScreen(
    store: LocalKeyValueStore,
    cache: FileCache,
    session: SessionStore,
    onOpenLogin: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: StorageDemoViewModel = viewModel(
        factory = viewModelFactory {
            initializer { StorageDemoViewModel(store, cache) }
        }
    )
    val counter by viewModel.counter.collectAsStateWithLifecycle()
    val content by viewModel.fileContent.collectAsStateWithLifecycle()
    val cacheSize by viewModel.fileSize.collectAsStateWithLifecycle()
    val token by session.token.collectAsStateWithLifecycle(initialValue = null)
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    DemoPage(title = stringResource(R.string.demo_storage_title), onBack = onBack, modifier = modifier) {
        CraneCard {
            Text(
                text = stringResource(R.string.demo_storage_counter),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Text(
                text = counter.toString(),
                style = MaterialTheme.typography.displaySmall,
                color = MaterialTheme.colorScheme.primary,
                modifier = Modifier.padding(vertical = 6.dp),
            )
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                PrimaryButton(
                    text = stringResource(R.string.demo_storage_increment),
                    onClick = { viewModel.increment() },
                    modifier = Modifier.weight(1f),
                )
                OutlinedButton(
                    onClick = { viewModel.reset() },
                    modifier = Modifier.weight(1f),
                ) {
                    Text(stringResource(R.string.demo_storage_reset))
                }
            }
        }

        CraneCard {
            Text(
                text = stringResource(R.string.demo_storage_session),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Text(
                text = stringResource(
                    if (token == null) R.string.status_guest else R.string.status_logged_in,
                ),
                style = MaterialTheme.typography.titleMedium,
                color = if (token == null) {
                    MaterialTheme.colorScheme.onSurfaceVariant
                } else {
                    MaterialTheme.colorScheme.tertiary
                },
                modifier = Modifier.padding(top = 8.dp),
            )
            Text(
                text = token?.let { it.take(12) + "…" } ?: "—",
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(top = 4.dp),
            )
            OutlinedButton(
                onClick = {
                    if (token == null) {
                        onOpenLogin()
                    } else {
                        scope.launch { session.save(null) }
                    }
                },
                modifier = Modifier.fillMaxWidth().padding(top = 10.dp),
            ) {
                Text(
                    stringResource(
                        if (token == null) R.string.demo_login_action else R.string.demo_login_logout,
                    ),
                )
            }
        }

        CraneCard {
            Text(
                text = stringResource(R.string.demo_storage_file),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            InfoRow(
                label = stringResource(R.string.home_cache),
                value = Formatter.formatShortFileSize(context, cacheSize),
                modifier = Modifier.padding(top = 10.dp),
            )
            Text(
                text = content ?: stringResource(R.string.demo_storage_file_empty),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
                modifier = Modifier.padding(top = 10.dp),
            )
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.padding(top = 12.dp)) {
                OutlinedButton(
                    onClick = {
                        viewModel.writeSample(
                            "CraneStarter 缓存文件 ${System.currentTimeMillis()}",
                        )
                    },
                    modifier = Modifier.weight(1f),
                ) {
                    Text(stringResource(R.string.demo_storage_write))
                }
                OutlinedButton(
                    onClick = { viewModel.readFile() },
                    modifier = Modifier.weight(1f),
                ) {
                    Text(stringResource(R.string.demo_storage_read))
                }
            }
            OutlinedButton(
                onClick = { viewModel.clearCache() },
                modifier = Modifier.fillMaxWidth().padding(top = 8.dp),
            ) {
                Text(stringResource(R.string.extension_clear_cache))
            }
        }
    }
}
