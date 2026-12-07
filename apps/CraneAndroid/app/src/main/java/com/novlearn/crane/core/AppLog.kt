package com.novlearn.crane.core

import android.util.Log
import com.novlearn.crane.BuildConfig

/** 统一日志入口，Debug 输出，Release 静默。 */
object AppLog {
    private const val DEFAULT_TAG = "CraneKit"

    fun d(message: String, tag: String = DEFAULT_TAG) {
        if (BuildConfig.DEBUG) Log.d(tag, message)
    }

    fun i(message: String, tag: String = DEFAULT_TAG) {
        if (BuildConfig.DEBUG) Log.i(tag, message)
    }

    fun w(message: String, throwable: Throwable? = null, tag: String = DEFAULT_TAG) {
        if (BuildConfig.DEBUG) Log.w(tag, message, throwable)
    }

    fun e(message: String, throwable: Throwable? = null, tag: String = DEFAULT_TAG) {
        if (BuildConfig.DEBUG) Log.e(tag, message, throwable)
    }
}
