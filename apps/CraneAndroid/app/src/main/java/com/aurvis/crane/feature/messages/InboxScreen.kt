package com.aurvis.crane.feature.messages

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.EmptyState
import com.aurvis.crane.core.design.ErrorState
import com.aurvis.crane.core.design.LoadingState
import com.aurvis.crane.core.design.PageTopBar
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

@Composable
fun InboxScreen(
    repository: MessageRepository,
    token: String?,
    readMessageId: String?,
    onReadResultConsumed: () -> Unit,
    onOpenMessage: (String) -> Unit,
    onSignIn: () -> Unit,
    onBack: () -> Unit,
) {
    Column(modifier = Modifier.fillMaxSize()) {
        PageTopBar(title = stringResource(R.string.messages_title), onBack = onBack)
        Column(
            modifier = Modifier.fillMaxSize().padding(horizontal = CraneSpacing.screen).padding(top = 8.dp),
            verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
        ) {
            if (token.isNullOrBlank()) {
                SignInPrompt(onSignIn)
            } else {
                val viewModel: InboxViewModel = viewModel(
                    key = "inbox-${token.hashCode()}",
                    factory = viewModelFactory { initializer { InboxViewModel(repository) } },
                )
                val state by viewModel.state.collectAsStateWithLifecycle()
                LaunchedEffect(readMessageId) {
                    if (readMessageId != null) {
                        viewModel.applyReadResult(readMessageId)
                        onReadResultConsumed()
                    }
                }
                if (state.signInRequired) {
                    SignInPrompt(onSignIn)
                } else {
                    InboxContent(state, viewModel, onOpenMessage)
                }
            }
        }
    }
}

@Composable
internal fun SignInPrompt(onSignIn: () -> Unit) {
    Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.fillMaxWidth()) {
        EmptyState(Icons.Filled.Notifications, stringResource(R.string.messages_sign_in_required))
        Button(onClick = onSignIn) { Text(stringResource(R.string.auth_go_login)) }
    }
}

@Composable
private fun InboxContent(state: InboxState, viewModel: InboxViewModel, onOpenMessage: (String) -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            stringResource(R.string.messages_unread_count, state.unread),
            style = MaterialTheme.typography.labelLarge,
            modifier = Modifier.weight(1f),
        )
        TextButton(onClick = viewModel::markAllRead, enabled = state.unread > 0 && !state.busy) {
            Text(stringResource(R.string.messages_mark_all_read))
        }
        IconButton(onClick = viewModel::refresh, enabled = !state.busy) {
            Icon(Icons.Filled.Refresh, contentDescription = stringResource(R.string.messages_refresh))
        }
    }

    val error = state.error
    when {
        state.loading && state.items.isEmpty() -> LoadingState()
        error != null && state.items.isEmpty() -> ErrorState(
            message = stringResource(error),
            onRetry = viewModel::refresh,
        )
        state.items.isEmpty() -> EmptyState(
            Icons.Filled.Notifications,
            stringResource(R.string.messages_empty),
        )
        else -> LazyColumn(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (error != null) {
                item { ErrorState(stringResource(error), onRetry = viewModel::refresh) }
            }
            items(state.items, key = { it.id }) { message ->
                MessageCard(message, enabled = !state.busy) { onOpenMessage(message.id) }
            }
            if (state.loading) item { LoadingState() }
            if (state.hasMore && !state.loading) {
                item {
                    OutlinedButton(onClick = viewModel::loadMore, enabled = !state.busy, modifier = Modifier.fillMaxWidth()) {
                        Text(stringResource(R.string.messages_load_more))
                    }
                }
            }
        }
    }
}

@Composable
private fun MessageCard(message: InboxMessage, enabled: Boolean, onOpen: () -> Unit) {
    val unreadLabel = stringResource(R.string.messages_unread)
    CraneCard(contentPadding = PaddingValues(0.dp)) {
        Row(
            modifier = Modifier.fillMaxWidth()
                .clickable(enabled = enabled, onClick = onOpen)
                .semantics { if (!message.isRead) stateDescription = unreadLabel }
                .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Box(
                modifier = Modifier.size(7.dp).background(
                    color = if (message.isRead) Color.Transparent else MaterialTheme.colorScheme.primary,
                    shape = CircleShape,
                ),
            )
            Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(
                    message.title,
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = if (message.isRead) FontWeight.Normal else FontWeight.SemiBold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    formatTime(message.createdAt),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
internal fun formatTime(value: String): String {
    val locale = LocalConfiguration.current.locales[0]
    return runCatching {
        DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT)
            .withLocale(locale)
            .withZone(ZoneId.systemDefault())
            .format(Instant.parse(value))
    }.getOrDefault(value)
}
