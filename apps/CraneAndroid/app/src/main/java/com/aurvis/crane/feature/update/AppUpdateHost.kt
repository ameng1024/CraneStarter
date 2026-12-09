package com.aurvis.crane.feature.update

import android.widget.Toast
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.web.openWebPage

/**
 * 应用级更新提示：可选更新能「稍后再说」，强制更新只有「立即更新」，
 * 点返回或点外部都关不掉。手动检查的结果用 Toast 反馈，不占用页面状态。
 */
@Composable
fun AppUpdateHost(
    state: AppUpdateUiState,
    onDismiss: () -> Unit,
    onResultShown: () -> Unit,
) {
    val context = LocalContext.current
    val prompt = state.prompt

    if (prompt != null) {
        val currentVersion = prompt.currentVersion.ifBlank { AppConfig.versionName }
        val latestVersion = prompt.latestVersion.ifBlank { prompt.minVersion }
        val noDownloadUrl = stringResource(R.string.update_no_download_url)
        val noBrowser = stringResource(R.string.error_no_browser)

        fun openDownload() {
            if (prompt.downloadUrl.isBlank()) {
                Toast.makeText(context, noDownloadUrl, Toast.LENGTH_SHORT).show()
                return
            }
            if (!context.openWebPage(prompt.downloadUrl)) {
                Toast.makeText(context, noBrowser, Toast.LENGTH_SHORT).show()
                return
            }
            // 可选更新点完就收起；强制更新保留弹窗，用户从浏览器回来仍能看到入口。
            if (!prompt.forceUpdate) onDismiss()
        }

        AlertDialog(
            onDismissRequest = { if (!prompt.forceUpdate) onDismiss() },
            title = {
                Text(
                    stringResource(
                        if (prompt.forceUpdate) R.string.update_force_title else R.string.update_title,
                    )
                )
            },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        text = stringResource(
                            R.string.update_version_line,
                            currentVersion,
                            latestVersion,
                        ),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurface,
                    )
                    if (prompt.forceUpdate) {
                        Text(
                            text = stringResource(R.string.update_force_message),
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.error,
                        )
                    }
                    if (prompt.releaseNote.isNotBlank()) {
                        Text(
                            text = prompt.releaseNote,
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { openDownload() }) {
                    Text(stringResource(R.string.update_now))
                }
            },
            dismissButton = if (prompt.forceUpdate) {
                null
            } else {
                {
                    TextButton(onClick = onDismiss) {
                        Text(stringResource(R.string.update_later))
                    }
                }
            },
        )
    }

    val manualResult = state.manualResult
    LaunchedEffect(manualResult) {
        if (manualResult == null) return@LaunchedEffect
        val message = when (manualResult) {
            ManualCheckResult.UpToDate -> context.getString(R.string.update_up_to_date)
            is ManualCheckResult.Failed ->
                manualResult.detail ?: context.getString(R.string.update_failed)
        }
        Toast.makeText(context, message, Toast.LENGTH_SHORT).show()
        onResultShown()
    }
}
