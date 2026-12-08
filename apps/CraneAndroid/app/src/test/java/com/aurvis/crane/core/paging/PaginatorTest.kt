package com.aurvis.crane.core.paging

import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** 分页器的页码、拼接、到底与失败恢复规则。 */
class PaginatorTest {
    private fun pages(totalPages: Int, pageSize: Int = 3): suspend (Int, Int) -> List<Int> =
        { page, _ ->
            if (page > totalPages) emptyList() else (1..pageSize).map { (page - 1) * pageSize + it }
        }

    @Test
    fun refreshLoadsFirstPage() = runBlocking {
        val paginator = Paginator<String>(pageSize = 3) { page, pageSize ->
            pages(2, 3)(page, pageSize).map(Int::toString)
        }

        paginator.refresh()

        val state = paginator.state.value
        assertEquals(listOf("1", "2", "3"), state.items)
        assertFalse(state.isLoading)
        assertFalse(state.endReached)
        assertNull(state.error)
    }

    @Test
    fun loadMoreAppendsAndStopsAtEnd() = runBlocking {
        val paginator = Paginator<Int>(pageSize = 3, loader = pages(totalPages = 2))

        paginator.refresh()
        paginator.loadMore()

        assertEquals((1..6).toList(), paginator.state.value.items)
        // 满页不判断到底，要靠下一页返回空才知道。
        assertFalse(paginator.state.value.endReached)

        paginator.loadMore()
        assertTrue(paginator.state.value.endReached)
        assertEquals((1..6).toList(), paginator.state.value.items)

        // 到底之后再滚也不发请求。
        paginator.loadMore()
        assertEquals((1..6).toList(), paginator.state.value.items)
    }

    @Test
    fun shortPageMarksEndReached() = runBlocking {
        val paginator = Paginator<Int>(pageSize = 4) { page, _ ->
            if (page == 1) listOf(1, 2) else emptyList()
        }

        paginator.refresh()

        assertTrue(paginator.state.value.endReached)
        assertEquals(listOf(1, 2), paginator.state.value.items)
    }

    @Test
    fun failureKeepsLoadedItemsAndRetries() = runBlocking {
        var failNext = false
        val paginator = Paginator<Int>(pageSize = 2) { page, _ ->
            if (failNext) error("网络断了")
            (1..2).map { (page - 1) * 2 + it }
        }

        paginator.refresh()
        failNext = true
        paginator.loadMore()

        val failed = paginator.state.value
        assertEquals(listOf(1, 2), failed.items)
        assertEquals("网络断了", failed.error)
        assertFalse(failed.isLoading)

        // 失败后重试：页码没有前进，补的是第 2 页。
        failNext = false
        paginator.loadMore()
        assertEquals(listOf(1, 2, 3, 4), paginator.state.value.items)
        assertNull(paginator.state.value.error)
    }

    @Test
    fun refreshDropsPreviousPages() = runBlocking {
        val paginator = Paginator<Int>(pageSize = 2, loader = pages(totalPages = 3, pageSize = 2))

        paginator.refresh()
        paginator.loadMore()
        assertEquals(4, paginator.state.value.items.size)

        paginator.refresh()
        assertEquals(listOf(1, 2), paginator.state.value.items)
    }
}
