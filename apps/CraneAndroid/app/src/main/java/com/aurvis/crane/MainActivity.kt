package com.aurvis.crane

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.aurvis.crane.app.AppContainer
import com.aurvis.crane.app.CraneApp
import com.aurvis.crane.core.design.CraneTheme
import com.aurvis.crane.core.localization.withAppLanguage
import com.aurvis.crane.core.settings.AppSettings

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        val container: AppContainer = (application as CraneApplication).container

        setContent {
            val settings by container.settings.settings
                .collectAsStateWithLifecycle(initialValue = AppSettings.Default)
            val context = LocalContext.current
            val localizedContext = remember(settings.language, context) {
                context.withAppLanguage(settings.language)
            }

            // 语言切换只替换组合里的 Context，界面即时换文案，Activity 不重建。
            CompositionLocalProvider(LocalContext provides localizedContext) {
                CraneTheme(appearance = settings.appearance) {
                    CraneApp(container = container)
                }
            }
        }
    }
}
