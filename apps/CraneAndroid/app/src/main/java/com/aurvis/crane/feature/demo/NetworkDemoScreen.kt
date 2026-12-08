package com.aurvis.crane.feature.demo

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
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
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.StateContainer
import com.aurvis.crane.core.state.UiState
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class NetworkDemoViewModel(private val repository: DemoRepository) : ViewModel() {
    private val _state = MutableStateFlow<UiState<List<DemoItem>>>(UiState.Loading)
    val state = _state.asStateFlow()

    init {
        load(shouldFail = false, shouldBeEmpty = false)
    }

    fun load(shouldFail: Boolean, shouldBeEmpty: Boolean = false) {
        viewModelScope.launch {
            _state.value = UiState.Loading
            runCatching { repository.fetchOverview(shouldFail, shouldBeEmpty) }
                .onSuccess { items ->
                    _state.value = if (items.isEmpty()) UiState.Empty else UiState.Success(items)
                }
                .onFailure { error ->
                    _state.value = UiState.Error(error.message ?: "request failed")
                }
        }
    }
}

/**
 * 网络与状态示例：一次请求的加载、成功、失败、重试都由 [UiState] + [StateContainer] 表达。
 */
@Composable
fun NetworkDemoScreen(
    repository: DemoRepository,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: NetworkDemoViewModel = viewModel(
        factory = viewModelFactory {
            initializer { NetworkDemoViewModel(repository) }
        }
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    var emptyMode by remember { mutableStateOf(false) }

    DemoPage(title = stringResource(R.string.demo_network_title), onBack = onBack, modifier = modifier) {
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            OutlinedButton(
                onClick = { viewModel.load(shouldFail = false, shouldBeEmpty = emptyMode) },
                modifier = Modifier.weight(1f),
            ) {
                Text(stringResource(R.string.demo_network_success))
            }
            OutlinedButton(
                onClick = { viewModel.load(shouldFail = true, shouldBeEmpty = emptyMode) },
                modifier = Modifier.weight(1f),
            ) {
                Text(stringResource(R.string.demo_network_fail))
            }
        }

        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = stringResource(R.string.demo_network_empty_toggle),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
                modifier = Modifier.weight(1f),
            )
            Switch(
                checked = emptyMode,
                onCheckedChange = { checked ->
                    emptyMode = checked
                    viewModel.load(shouldFail = false, shouldBeEmpty = checked)
                },
            )
        }

        CraneCard {
            StateContainer(
                state = state,
                onRetry = { viewModel.load(shouldFail = false) },
            ) { items ->
                Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    items.forEachIndexed { index, item ->
                        Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                            Text(
                                text = stringResource(item.titleRes),
                                style = MaterialTheme.typography.bodyLarge,
                                color = MaterialTheme.colorScheme.onSurface,
                            )
                            Text(
                                text = stringResource(item.detailRes),
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                        if (index < items.lastIndex) {
                            HorizontalDivider(
                                modifier = Modifier.padding(vertical = 2.dp).fillMaxWidth(),
                                color = MaterialTheme.colorScheme.outline.copy(alpha = 0.5f),
                            )
                        }
                    }
                }
            }
        }
    }
}
