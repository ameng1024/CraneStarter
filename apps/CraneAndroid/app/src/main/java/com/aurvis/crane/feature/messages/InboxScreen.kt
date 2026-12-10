package com.aurvis.crane.feature.messages

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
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
import com.aurvis.crane.core.design.StatusPill
import com.aurvis.crane.feature.demo.DemoHeader
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

@Composable
fun InboxScreen(
    repository: MessageRepository,
    token: String?,
    onSignIn: () -> Unit,
    onBack: () -> Unit,
) {
    Column(
        modifier = Modifier.fillMaxSize().padding(horizontal = CraneSpacing.screen).padding(top = 8.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        DemoHeader(title = stringResource(R.string.messages_title), onBack = onBack)
        if (token.isNullOrBlank()) {
            SignInPrompt(onSignIn)
        } else {
            val viewModel: InboxViewModel = viewModel(
                key = "inbox-${token.hashCode()}",
                factory = viewModelFactory { initializer { InboxViewModel(repository) } },
            )
            val state by viewModel.state.collectAsStateWithLifecycle()
            if (state.signInRequired) {
                SignInPrompt(onSignIn)
            } else {
                InboxContent(state, viewModel)
            }
        }
    }
}

@Composable
private fun SignInPrompt(onSignIn: () -> Unit) {
    Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.fillMaxWidth()) {
        EmptyState(Icons.Filled.Notifications, stringResource(R.string.messages_sign_in_required))
        Button(onClick = onSignIn) { Text(stringResource(R.string.auth_go_login)) }
    }
}

@Composable
private fun InboxContent(state: InboxState, viewModel: InboxViewModel) {
    var selectedId by rememberSaveable { mutableStateOf<String?>(null) }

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

    when {
        state.loading && state.items.isEmpty() -> LoadingState()
        state.error != null && state.items.isEmpty() -> ErrorState(
            message = stringResource(state.error),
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
            if (state.error != null && selectedId == null) {
                item { ErrorState(stringResource(state.error), onRetry = viewModel::refresh) }
            }
            items(state.items, key = { it.id }) { message ->
                MessageCard(message) {
                    selectedId = message.id
                    viewModel.markRead(message.id)
                }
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

    val selected = state.items.firstOrNull { it.id == selectedId }
    if (selected != null) {
        AlertDialog(
            onDismissRequest = { selectedId = null },
            title = { Text(selected.title) },
            text = {
                Column(
                    modifier = Modifier.heightIn(max = 400.dp).verticalScroll(rememberScrollState()),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Text(formatTime(selected.createdAt), style = MaterialTheme.typography.labelMedium)
                    Text(selected.content)
                    if (state.error == R.string.messages_read_failed) {
                        Text(stringResource(state.error), color = MaterialTheme.colorScheme.error)
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { selectedId = null }) { Text(stringResource(R.string.messages_close)) }
            },
            dismissButton = if (selected.isRead) null else {
                {
                    TextButton(onClick = { viewModel.markRead(selected.id) }, enabled = !state.busy) {
                        Text(stringResource(R.string.messages_mark_read))
                    }
                }
            },
        )
    }
}

@Composable
private fun MessageCard(message: InboxMessage, onOpen: () -> Unit) {
    CraneCard(contentPadding = PaddingValues(0.dp)) {
        Column(
            modifier = Modifier.fillMaxWidth().clickable(onClick = onOpen).padding(CraneSpacing.card),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(
                    message.title,
                    modifier = Modifier.weight(1f),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = if (message.isRead) FontWeight.Normal else FontWeight.SemiBold,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                if (!message.isRead) {
                    StatusPill(stringResource(R.string.messages_unread), tint = MaterialTheme.colorScheme.primary)
                }
            }
            Text(
                message.content,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            val kind = if (message.kind == "announcement") R.string.messages_announcement else R.string.messages_direct
            Text(
                stringResource(R.string.messages_metadata, stringResource(kind), formatTime(message.createdAt)),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun formatTime(value: String): String {
    val locale = LocalConfiguration.current.locales[0]
    return runCatching {
        DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT)
            .withLocale(locale)
            .withZone(ZoneId.systemDefault())
            .format(Instant.parse(value))
    }.getOrDefault(value)
}
