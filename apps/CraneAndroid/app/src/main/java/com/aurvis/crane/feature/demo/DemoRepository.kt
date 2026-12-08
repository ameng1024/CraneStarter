package com.aurvis.crane.feature.demo

import androidx.annotation.StringRes
import com.aurvis.crane.R
import com.aurvis.crane.core.network.ApiError
import kotlinx.coroutines.delay

/** 示例数据，仅用于演示列表、分页与状态页，不参与真实业务。文案走字符串资源，中英文都跟得上。 */
data class DemoItem(
    val id: Int,
    @StringRes val titleRes: Int,
    @StringRes val detailRes: Int,
)

/**
 * 示例数据源。真实项目里换成 Repository 调 [com.aurvis.crane.core.network.ApiClient]，
 * 页面、状态与分页器都不用改。
 */
class DemoRepository {
    private val entries = listOf(
        R.string.demo_item_envelope_title to R.string.demo_item_envelope_detail,
        R.string.demo_item_token_title to R.string.demo_item_token_detail,
        R.string.demo_item_paging_title to R.string.demo_item_paging_detail,
        R.string.demo_item_database_title to R.string.demo_item_database_detail,
        R.string.demo_item_storage_title to R.string.demo_item_storage_detail,
        R.string.demo_item_state_title to R.string.demo_item_state_detail,
        R.string.demo_item_route_title to R.string.demo_item_route_detail,
        R.string.demo_item_guard_title to R.string.demo_item_guard_detail,
        R.string.demo_item_result_title to R.string.demo_item_result_detail,
        R.string.demo_item_locale_title to R.string.demo_item_locale_detail,
    )

    /** 模拟一次会失败或成功的请求。 */
    suspend fun fetchOverview(
        shouldFail: Boolean = false,
        shouldBeEmpty: Boolean = false,
    ): List<DemoItem> {
        delay(700)
        if (shouldFail) throw ApiError.Transport("模拟的请求失败")
        if (shouldBeEmpty) return emptyList()
        return entries.take(6).mapIndexed { index, (title, detail) ->
            DemoItem(index + 1, title, detail)
        }
    }

    /** 模拟分页接口，第 6 页之后返回空表示到底。 */
    suspend fun loadPage(page: Int, pageSize: Int, shouldFail: Boolean = false): List<DemoItem> {
        delay(500)
        if (shouldFail) throw ApiError.Transport("模拟的加载失败")
        if (page > 6) return emptyList()
        val start = (page - 1) * pageSize
        return (start until start + pageSize).map { index ->
            val (title, detail) = entries[index % entries.size]
            DemoItem(index + 1, title, detail)
        }
    }
}
