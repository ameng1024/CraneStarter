package com.aurvis.crane.feature.demo

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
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
import com.aurvis.crane.core.design.PageTopBar
import com.aurvis.crane.core.design.ErrorState
import com.aurvis.crane.core.design.LoadingState
import com.aurvis.crane.core.paging.Paginator
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch

class PagingDemoViewModel(repository: DemoRepository) : ViewModel() {
    private val failMode = MutableStateFlow(false)
    private val paginator = Paginator<DemoItem>(pageSize = 20) { page, pageSize ->
        repository.loadPage(page, pageSize, failMode.value)
    }

    val state = paginator.state

    init {
        viewModelScope.launch { paginator.refresh() }
    }

    fun loadMore() {
        viewModelScope.launch { paginator.loadMore() }
    }

    fun refresh() {
        viewModelScope.launch { paginator.refresh() }
    }

    /** 打开后下一次拉取直接失败，用来演示尾部错误态和重试；不主动重载，已有列表保留。 */
    fun setFailMode(enabled: Boolean) {
        failMode.value = enabled
    }
}

/**
 * 分页列表示例：滚动到底自动加载下一页，加载中、失败、到底三种尾部状态都在这里。
 */
@Composable
fun PagingDemoScreen(
    repository: DemoRepository,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: PagingDemoViewModel = viewModel(
        factory = viewModelFactory {
            initializer { PagingDemoViewModel(repository) }
        }
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val listState = rememberLazyListState()
    var failMode by remember { mutableStateOf(false) }

    // 列表滚到倒数第三条时拉下一页，避免尾项一进组合就无限续页。
    LaunchedEffect(listState, state.items.size, state.isLoading, state.endReached) {
        snapshotFlow { listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0 }
            .collect { lastVisible ->
                val threshold = state.items.size - 3
                if (threshold > 0 && lastVisible >= threshold && !state.isLoading && !state.endReached) {
                    viewModel.loadMore()
                }
            }
    }

    Column(modifier = modifier.fillMaxSize()) {
        PageTopBar(
            title = stringResource(R.string.demo_paging_title),
            onBack = onBack,
        )

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(start = CraneSpacing.screen, end = CraneSpacing.screen, top = 4.dp, bottom = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = stringResource(R.string.demo_paging_fail_toggle),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
                modifier = Modifier.weight(1f),
            )
            Switch(
                checked = failMode,
                onCheckedChange = { checked ->
                    failMode = checked
                    viewModel.setFailMode(checked)
                },
            )
        }

        LazyColumn(
            state = listState,
            modifier = Modifier.fillMaxWidth().weight(1f),
            contentPadding = PaddingValues(
                start = CraneSpacing.screen,
                end = CraneSpacing.screen,
                top = 8.dp,
                bottom = 28.dp,
            ),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            items(items = state.items, key = { it.id }) { item ->
                CraneCard {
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
            }

            item(key = "footer") {
                PagingFooter(
                    isLoading = state.isLoading,
                    endReached = state.endReached,
                    error = state.error,
                    isEmpty = state.isEmpty,
                    onRetry = { viewModel.refresh() },
                )
            }
        }
    }
}

@Composable
private fun PagingFooter(
    isLoading: Boolean,
    endReached: Boolean,
    error: String?,
    isEmpty: Boolean,
    onRetry: () -> Unit,
) {
    when {
        error != null -> ErrorState(message = error, onRetry = onRetry)
        isLoading -> LoadingState()
        isEmpty -> Text(
            text = stringResource(R.string.empty_title),
            modifier = Modifier.fillMaxWidth().padding(24.dp),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
        )
        endReached -> Text(
            text = stringResource(R.string.demo_paging_end),
            modifier = Modifier.fillMaxWidth().padding(vertical = 16.dp),
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
        )
    }
}
