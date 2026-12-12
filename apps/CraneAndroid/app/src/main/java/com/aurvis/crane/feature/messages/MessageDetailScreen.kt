package com.aurvis.crane.feature.messages

import com.aurvis.crane.feature.feedback.TicketScreen
import com.aurvis.crane.core.network.ApiClient
import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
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
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.ErrorState
import com.aurvis.crane.core.design.LoadingState
import com.aurvis.crane.core.network.ApiError
import com.aurvis.crane.core.design.PageTopBar
import java.time.Instant
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

@Composable
fun MessageDetailScreen(
    api: ApiClient,
    repository: MessageRepository,
    messageId: String,
    token: String?,
    onMessageRead: (String) -> Unit,
    onSignIn: () -> Unit,
    onBack: () -> Unit,
) {
    val detail = if (!token.isNullOrBlank()) {
        viewModel<MessageDetailViewModel>(
            key = "message-$messageId-${token.hashCode()}",
            factory = viewModelFactory { initializer { MessageDetailViewModel(repository, messageId) } },
        )
    } else null
    val state = detail?.state?.collectAsStateWithLifecycle()?.value
    val message = state?.message
    LaunchedEffect(message?.readAt) {
        if (message?.readAt != null) onMessageRead(message.id)
    }
    val linked = message?.ticketId
    if (!linked.isNullOrBlank() && state?.error == null) {
        androidx.compose.runtime.key(token, linked) {
            TicketScreen(api, Modifier.fillMaxSize(), linked, onBack)
        }
        return
    }
    Column(modifier = Modifier.fillMaxSize()) {
        PageTopBar(title = stringResource(R.string.messages_detail), onBack = onBack)
        Column(
            modifier = Modifier.fillMaxSize().padding(horizontal = CraneSpacing.screen).padding(top = 8.dp),
            verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
        ) {
            if (detail == null || state == null) {
                SignInPrompt(onSignIn)
                return
            }
            val error = state.error
            when {
                state.signInRequired -> SignInPrompt(onSignIn)
                message != null -> Column(
                    modifier = Modifier.fillMaxWidth().weight(1f).verticalScroll(rememberScrollState()).padding(bottom = 28.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Text(message.title, style = MaterialTheme.typography.headlineSmall)
                    Text(
                        formatTime(message.createdAt),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Text(message.content, style = MaterialTheme.typography.bodyLarge)
                    if (error == R.string.messages_read_failed) {
                        Text(stringResource(R.string.messages_read_failed), color = MaterialTheme.colorScheme.error)
                        TextButton(onClick = detail::markRead) { Text(stringResource(R.string.retry)) }
                    }
                }
                error != null -> ErrorState(
                    message = stringResource(error),
                    onRetry = if (error == R.string.messages_not_found) null else detail::load,
                )
                else -> LoadingState()
            }
        }
    }
}

private data class MessageDetailState(
    val message: MessageDetail? = null,
    val busy: Boolean = false,
    val signInRequired: Boolean = false,
    @get:StringRes val error: Int? = null,
)

private class MessageDetailViewModel(private val repository: MessageRepository, private val id: String) : ViewModel() {
    private val _state = MutableStateFlow(MessageDetailState())
    val state = _state.asStateFlow()

    init { load() }

    fun load() {
        if (_state.value.busy) return
        _state.value = MessageDetailState(busy = true)
        viewModelScope.launch {
            try {
                val message = repository.detail(id)
                _state.value = MessageDetailState(message = message)
                if (message.readAt == null) markRead()
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                _state.value = when {
                    error.requiresMessageSignIn() -> MessageDetailState(signInRequired = true)
                    error is ApiError.Business && error.code == 404 -> MessageDetailState(error = R.string.messages_not_found)
                    else -> MessageDetailState(error = R.string.messages_load_failed)
                }
            }
        }
    }

    fun markRead() {
        val current = _state.value
        val message = current.message ?: return
        if (current.busy || message.readAt != null) return
        _state.value = current.copy(busy = true, error = null)
        viewModelScope.launch {
            try {
                repository.markRead(id)
                _state.value = MessageDetailState(message = message.copy(readAt = Instant.now().toString()))
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                _state.value = if (error.requiresMessageSignIn()) MessageDetailState(signInRequired = true)
                else current.copy(error = R.string.messages_read_failed)
            }
        }
    }
}
