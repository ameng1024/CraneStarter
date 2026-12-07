package com.novlearn.crane.core.storage

import android.content.Context
import com.novlearn.crane.core.AppLog
import java.io.File

/** 应用级磁盘缓存，清除缓存与占用统计都走这里。 */
class FileCache(context: Context) {
    private val directory = File(context.cacheDir, "crane")

    fun sizeBytes(): Long {
        if (!directory.exists()) return 0
        return directory.walkTopDown()
            .filter { it.isFile }
            .sumOf { it.length() }
    }

    fun clear() {
        runCatching {
            directory.deleteRecursively()
        }.onFailure {
            AppLog.w("Cache clear failed: ${it.message}")
        }
        directory.mkdirs()
    }
}
