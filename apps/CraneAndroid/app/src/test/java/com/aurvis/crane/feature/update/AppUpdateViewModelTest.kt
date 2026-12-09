@file:OptIn(kotlinx.coroutines.ExperimentalCoroutinesApi::class)

package com.aurvis.crane.feature.update

import com.aurvis.crane.core.network.ApiError
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.test.TestDispatcher
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TestWatcher
import org.junit.runner.Description

class AppUpdateViewModelTest {
    @get:Rule
    val mainDispatcher = MainDispatcherRule()

    private val forceUpdate = AppUpdateCheck(
        configured = true,
        enabled = true,
        forceUpdate = true,
        hasUpdate = true,
        minVersion = "1.1.0",
        latestVersion = "1.2.0",
        downloadUrl = "https://example.com/app.apk",
        releaseNote = "修复若干问题",
    )

    private val optionalUpdate = forceUpdate.copy(
        forceUpdate = false,
        minVersion = "1.0.0",
    )

    @Test
    fun `强制更新弹窗不可关闭`() = runTest {
        val viewModel = AppUpdateViewModel(FakeChecker { forceUpdate }, currentVersion = "1.0.0")

        viewModel.check()
        assertTrue(viewModel.state.value.prompt?.forceUpdate == true)

        viewModel.dismissPrompt()
        assertNotNull(viewModel.state.value.prompt)
    }

    @Test
    fun `可选更新可以稍后再说`() = runTest {
        val viewModel = AppUpdateViewModel(FakeChecker { optionalUpdate }, currentVersion = "1.0.0")

        viewModel.check()
        assertNotNull(viewModel.state.value.prompt)

        viewModel.dismissPrompt()
        assertNull(viewModel.state.value.prompt)
    }

    @Test
    fun `手动检查无更新时提示已是最新`() = runTest {
        val upToDate = optionalUpdate.copy(hasUpdate = false, latestVersion = "1.0.0")
        val viewModel = AppUpdateViewModel(FakeChecker { upToDate }, currentVersion = "1.0.0")

        viewModel.check(manual = true)

        assertEquals(ManualCheckResult.UpToDate, viewModel.state.value.manualResult)
        assertNull(viewModel.state.value.prompt)
    }

    @Test
    fun `手动检查失败时带出服务端文案`() = runTest {
        val viewModel = AppUpdateViewModel(
            FakeChecker { throw ApiError.Business(400, "版本号格式不正确") },
            currentVersion = "1.0.0",
        )

        viewModel.check(manual = true)

        assertEquals(
            ManualCheckResult.Failed("版本号格式不正确"),
            viewModel.state.value.manualResult,
        )
    }

    @Test
    fun `启动检查失败静默不打扰`() = runTest {
        val viewModel = AppUpdateViewModel(
            FakeChecker { throw ApiError.Transport("network down") },
            currentVersion = "1.0.0",
        )

        viewModel.check()

        assertNull(viewModel.state.value.prompt)
        assertNull(viewModel.state.value.manualResult)
    }
}

private class FakeChecker(private val block: suspend (String) -> AppUpdateCheck) : AppUpdateChecker {
    override suspend fun check(version: String): AppUpdateCheck = block(version)
}

class MainDispatcherRule(
    val dispatcher: TestDispatcher = UnconfinedTestDispatcher(),
) : TestWatcher() {
    override fun starting(description: Description) {
        Dispatchers.setMain(dispatcher)
    }

    override fun finished(description: Description) {
        Dispatchers.resetMain()
    }
}
