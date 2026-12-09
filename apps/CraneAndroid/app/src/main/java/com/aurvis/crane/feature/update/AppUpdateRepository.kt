package com.aurvis.crane.feature.update

import com.aurvis.crane.core.network.ApiClient

/** 版本检查的数据源；抽成接口是为了让 ViewModel 能在单测里替换成假实现。 */
fun interface AppUpdateChecker {
    suspend fun check(version: String): AppUpdateCheck
}

/** 走公开接口，不需要登录态。 */
class AppUpdateRepository(private val api: ApiClient) : AppUpdateChecker {
    override suspend fun check(version: String): AppUpdateCheck = api.get(
        path = CHECK_PATH,
        deserializer = AppUpdateCheck.serializer(),
        query = mapOf("platform" to PLATFORM, "version" to version),
    )

    companion object {
        const val CHECK_PATH = "/api/v1/app/version/check"
        const val PLATFORM = "android"
    }
}
