package com.aurvis.crane

import android.app.Application
import com.aurvis.crane.app.AppContainer
import com.aurvis.crane.core.AppLog

class CraneApplication : Application() {
    lateinit var container: AppContainer
        private set

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
        AppLog.i("Application started (${container.config.environment})")
    }
}
