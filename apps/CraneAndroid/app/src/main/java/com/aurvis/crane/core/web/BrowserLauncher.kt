package com.aurvis.crane.core.web

import android.app.Activity
import android.content.Context
import android.content.Intent
import androidx.core.net.toUri
import com.aurvis.crane.core.AppLog

/**
 * 用系统浏览器打开网页。返回 false 表示设备上没有可用的浏览器，
 * 调用方负责给出「没有可用浏览器」的提示，避免静默失败。
 */
fun Context.openWebPage(url: String): Boolean {
    val intent = Intent(Intent.ACTION_VIEW, url.toUri()).apply {
        addCategory(Intent.CATEGORY_BROWSABLE)
        // 组合里的 Context 常常是包裹 Activity 的 ContextThemeWrapper，无法直接判断，
        // 这里按非 Activity 处理，浏览器会在自己的任务栈里打开，返回键仍能回到应用。
        if (this@openWebPage !is Activity) addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
    }
    return runCatching { startActivity(intent) }
        .onFailure { AppLog.w("Open url failed: $url (${it.message})") }
        .isSuccess
}

/** 把收件人、主题、正文都拼进 mailto，交给系统邮件客户端预填。 */
fun Context.openMail(
    address: String,
    subject: String,
    body: String,
): Boolean {
    val uri = "mailto:$address".toUri().buildUpon()
        .appendQueryParameter("subject", subject)
        .appendQueryParameter("body", body)
        .build()
    val intent = Intent(Intent.ACTION_SENDTO, uri).apply {
        if (this@openMail !is Activity) addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
    }
    return runCatching { startActivity(intent) }
        .onFailure { AppLog.w("Open mail failed: $address (${it.message})") }
        .isSuccess
}
