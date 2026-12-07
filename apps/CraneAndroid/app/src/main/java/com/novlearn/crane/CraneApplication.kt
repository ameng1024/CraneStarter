package com.novlearn.crane

import android.app.Application
import com.novlearn.crane.app.AppContainer
import com.novlearn.crane.core.AppLog

class CraneApplication : Application() {
    lateinit var container: AppContainer
        private set

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
        AppLog.i("Application started (${container.config.environment})")
    }
}
