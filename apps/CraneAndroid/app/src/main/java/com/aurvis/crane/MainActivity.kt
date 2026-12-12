package com.aurvis.crane

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.SideEffect
import androidx.compose.material3.MaterialTheme
import androidx.compose.ui.graphics.luminance
import androidx.core.view.WindowCompat
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.aurvis.crane.app.AppContainer
import com.aurvis.crane.app.CraneApp
import com.aurvis.crane.core.design.CraneTheme
import com.aurvis.crane.core.localization.withAppLanguage
import com.aurvis.crane.feature.guide.GuideScreen
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    private val container: AppContainer get() = (application as CraneApplication).container

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        setContent {
            val scope = rememberCoroutineScope()

            // 主界面在这个 Activity 里启动过没有，和「看没看过引导页」是两回事：
            // 首次启动时先只放引导页，不让主界面在底下白跑一遍；
            // 从设置里重看引导时主界面已经在了，盖上去就好，看完还回到原来的页面。
            var mainStarted by rememberSaveable { mutableStateOf(false) }

            // 等磁盘上的设置读出来再画第一帧：显不显示引导页、外观和语言都以它为准。
            // 先按默认值画一帧再改，会闪一下。
            val settings by container.settings.settings.collectAsStateWithLifecycle(initialValue = null)
            val loaded = settings ?: return@setContent
            val showMain = mainStarted || loaded.guideCompleted
            LaunchedEffect(showMain) {
                if (showMain) mainStarted = true
            }

            val context = LocalContext.current
            val localizedContext = remember(loaded.language, context) {
                context.withAppLanguage(loaded.language)
            }

            // 语言切换只替换组合里的 Context，界面即时换文案，Activity 不重建。
            CompositionLocalProvider(LocalContext provides localizedContext) {
                CraneTheme(appearance = loaded.appearance, themeColor = loaded.themeColor) {
                    val lightBackground = MaterialTheme.colorScheme.background.luminance() > 0.5f
                    SideEffect {
                        WindowCompat.getInsetsController(window, window.decorView).apply {
                            isAppearanceLightStatusBars = lightBackground
                            isAppearanceLightNavigationBars = lightBackground
                        }
                    }
                    Box(modifier = Modifier.fillMaxSize()) {
                        if (showMain) CraneApp(container = container)
                        // 还没看过引导页：首次启动时它就是全部，从设置里重看时盖在主界面上
                        if (!loaded.guideCompleted) {
                            GuideScreen(
                                onFinished = {
                                    scope.launch { container.settings.setGuideCompleted(true) }
                                },
                            )
                        }
                    }
                }
            }
        }
    }

    // QQ 登录的授权结果不经过单独的回调页，QQ 互联 SDK 只支持在这里把结果交回给它
    @Deprecated("QQ 互联 SDK 只支持在 onActivityResult 里接收授权结果")
    @Suppress("DEPRECATION")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        container.thirdPartyLogin.onActivityResult(requestCode, resultCode, data)
    }
}
