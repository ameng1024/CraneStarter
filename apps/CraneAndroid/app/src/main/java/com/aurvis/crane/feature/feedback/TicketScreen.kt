package com.aurvis.crane.feature.feedback

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneTextField
import com.aurvis.crane.core.design.PrimaryButton
import com.aurvis.crane.core.network.ApiClient
import com.aurvis.crane.core.network.ApiError
import com.aurvis.crane.feature.demo.DemoPage
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

@Serializable
private data class Ticket(val id: String, val kind: String, val content: String, val status: String)
@Serializable
private data class Tickets(val items: List<Ticket>, val more: Boolean)
@Serializable
private data class Reply(val staff: Boolean, val content: String)

@Composable
internal fun TicketScreen(api: ApiClient, modifier: Modifier, initialTicketId: String? = null, close: () -> Unit) {
    var page by remember { mutableIntStateOf(1) }
    var selected by remember { mutableStateOf<Ticket?>(null) }
    var refresh by remember { mutableIntStateOf(0) }
    var list by remember { mutableStateOf<Tickets?>(null) }
    var replies by remember { mutableStateOf<List<Reply>>(emptyList()) }
    var busy by remember { mutableStateOf(true) }
    var failed by remember { mutableStateOf(false) }
    var sending by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val ticket = selected
    val path = "/api/v1/tickets"
    val thread = "$path/${ticket?.id}/replies"

    LaunchedEffect(page, ticket?.id, refresh) {
        failed = false
        busy = true
        try {
            if (ticket == null && initialTicketId != null) {
                selected = api.get("$path/$initialTicketId", Ticket.serializer())
            } else if (ticket == null) {
                list = null
                list = api.get(path, Tickets.serializer(), mapOf("page" to page.toString()))
            } else {
                if (refresh > 0) {
                    selected = api.get("$path/${ticket.id}", Ticket.serializer())
                }
                replies = api.get(thread, ListSerializer(Reply.serializer()))
            }
        } catch (_: ApiError) {
            failed = true
        } finally {
            busy = false
        }
    }
    fun back() {
        if (sending) return
        if (ticket != null && initialTicketId == null) selected = null else close()
    }
    BackHandler { back() }
    key(ticket?.id, page) {
        DemoPage(stringResource(R.string.ticket_tickets), ::back, modifier.imePadding()) {
            if (busy) CircularProgressIndicator()
            if (failed) Text(stringResource(R.string.ticket_failed), color = MaterialTheme.colorScheme.error)
            if (ticket == null) {
                list?.let { result ->
                    if (result.items.isEmpty()) Text(stringResource(R.string.ticket_empty))
                    result.items.forEach { item ->
                        CraneCard(Modifier.clickable { replies = emptyList(); selected = item }) {
                            val status = if (item.status == "pending") R.string.ticket_open else R.string.ticket_closed
                            Text(item.kind + " · " + stringResource(status), color = MaterialTheme.colorScheme.primary)
                            Text(item.content, maxLines = 3)
                        }
                    }
                    Row {
                        if (page > 1) TextButton({ page-- }) { Text(stringResource(R.string.ticket_prev)) }
                        if (result.more) TextButton({ page++ }) { Text(stringResource(R.string.ticket_next)) }
                    }
                }
            } else {
                CraneCard {
                    Text(stringResource(if (ticket.status == "pending") R.string.ticket_open else R.string.ticket_closed),
                        color = MaterialTheme.colorScheme.primary)
                    Text(ticket.content)
                }
                replies.forEach { reply ->
                    CraneCard {
                        Text(stringResource(if (reply.staff) R.string.ticket_staff else R.string.ticket_me),
                            color = MaterialTheme.colorScheme.primary)
                        Text(reply.content)
                    }
                }
                if (ticket.status == "pending") {
                    var draft by remember { mutableStateOf("") }
                    CraneCard {
                        CraneTextField(value = draft, label = stringResource(R.string.ticket_follow),
                            onValueChange = { if (!sending && it.length <= 1000) draft = it }, minLines = 2)
                        PrimaryButton(text = stringResource(R.string.ticket_send),
                            modifier = Modifier.padding(top = 12.dp),
                            enabled = draft.isNotBlank() && !busy && !sending,
                            loading = sending, onClick = {
                                sending = true
                                scope.launch {
                                    try {
                                        api.postAck(thread, buildJsonObject { put("content", draft.trim()) }.toString())
                                        draft = ""
                                        refresh++
                                    } catch (_: ApiError) {
                                        failed = true
                                    } finally {
                                        sending = false
                                    }
                                }
                            })
                    }
                }
            }
            TextButton({ refresh++ }, enabled = !busy && !sending) { Text(stringResource(R.string.ticket_refresh)) }
        }
    }
}
