package com.novlearn.crane

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.novlearn.crane.app.AppContainer
import com.novlearn.crane.app.CraneApp
import com.novlearn.crane.core.design.CraneTheme
import com.novlearn.crane.core.settings.AppSettings

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        val container: AppContainer = (application as CraneApplication).container

        setContent {
            val settings by container.settings.settings
                .collectAsStateWithLifecycle(initialValue = AppSettings.Default)

            CraneTheme(appearance = settings.appearance) {
                CraneApp(container = container)
            }
        }
    }
}
