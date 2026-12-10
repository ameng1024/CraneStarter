package com.aurvis.crane.feature.messages

import com.aurvis.crane.core.network.ApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class InboxMessage(
    val id: String,
    val kind: String,
    val title: String,
    val content: String,
    @SerialName("created_at") val createdAt: String,
    @SerialName("read_at") val readAt: String? = null,
) {
    val isRead: Boolean get() = readAt != null
}

@Serializable
data class InboxPage(val items: List<InboxMessage>, val total: Int, val unread: Int)

class MessageRepository(private val api: ApiClient) {
    suspend fun inbox(page: Int) = api.get(
        PATH,
        InboxPage.serializer(),
        mapOf("page" to page.toString(), "page_size" to PAGE_SIZE.toString()),
    )

    suspend fun unreadCount(): Int = api.get(
        PATH,
        InboxPage.serializer(),
        mapOf("page_size" to "1"),
    ).unread

    suspend fun markRead(id: String) = api.patchAck("$PATH/$id/read")

    suspend fun markAllRead() = api.patchAck("$PATH/read-all")

    companion object {
        const val PAGE_SIZE = 20
        private const val PATH = "/api/v1/messages"
    }
}
