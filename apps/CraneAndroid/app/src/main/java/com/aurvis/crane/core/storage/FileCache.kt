package com.aurvis.crane.core.storage

import android.content.Context
import com.aurvis.crane.core.AppLog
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

    /** 写入一段文本，返回写入后的字节数；失败返回 null。 */
    fun write(name: String, content: String): Long? = runCatching {
        directory.mkdirs()
        File(directory, name).apply { writeText(content) }.length()
    }.onFailure {
        AppLog.w("Cache write failed: ${it.message}")
    }.getOrNull()

    /** 读取 [write] 写入的文本，文件不存在时返回 null。 */
    fun read(name: String): String? = runCatching {
        File(directory, name).takeIf { it.exists() }?.readText()
    }.onFailure {
        AppLog.w("Cache read failed: ${it.message}")
    }.getOrNull()
}
