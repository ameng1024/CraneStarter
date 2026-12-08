package com.aurvis.crane.feature.demo

import com.aurvis.crane.core.network.ApiError
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** 示例数据源的空态、失败与分页边界。 */
class DemoRepositoryTest {
    private val repository = DemoRepository()

    @Test
    fun overviewReturnsSixItems() = runBlocking {
        val items = repository.fetchOverview()

        assertEquals(6, items.size)
        assertEquals(listOf(1, 2, 3, 4, 5, 6), items.map(DemoItem::id))
    }

    @Test
    fun overviewCanBeEmpty() = runBlocking {
        assertTrue(repository.fetchOverview(shouldBeEmpty = true).isEmpty())
    }

    @Test
    fun overviewCanFail() = runBlocking {
        val error = runCatching { repository.fetchOverview(shouldFail = true) }.exceptionOrNull()

        assertTrue(error is ApiError.Transport)
    }

    @Test
    fun pageSizeIsHonoured() = runBlocking {
        assertEquals(20, repository.loadPage(page = 1, pageSize = 20).size)
        assertEquals(5, repository.loadPage(page = 2, pageSize = 5).size)
    }

    @Test
    fun pagesPastTheEndAreEmpty() = runBlocking {
        assertTrue(repository.loadPage(page = 7, pageSize = 20).isEmpty())
    }

    @Test
    fun loadPageCanFail() = runBlocking {
        val error = runCatching { repository.loadPage(page = 1, pageSize = 20, shouldFail = true) }
            .exceptionOrNull()

        assertTrue(error is ApiError.Transport)
    }
}
