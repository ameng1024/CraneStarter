package com.aurvis.crane.core.web

import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import com.aurvis.crane.R
import com.aurvis.crane.core.design.ErrorState
import com.aurvis.crane.core.design.PageTopBar

@Composable
internal fun LegalReader(slug: String, onBack: () -> Unit) {
    val document = WebLinks.legalDocuments.firstOrNull { it.slug == slug } ?: return
    val url = WebLinks.legalUrl(document)
    var loading by remember(url) { mutableStateOf(true) }
    var failed by remember(url) { mutableStateOf(false) }

    Dialog(
        onDismissRequest = onBack,
        properties = DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false),
    ) {
        Surface(Modifier.fillMaxSize()) {
            Column(Modifier.safeDrawingPadding()) {
                PageTopBar(title = stringResource(document.titleRes), onBack = onBack)
                Box(Modifier.fillMaxSize()) {
                    if (failed) {
                        ErrorState(
                            message = stringResource(R.string.legal_load_failed),
                            modifier = Modifier.align(Alignment.Center),
                            onRetry = { loading = true; failed = false },
                        )
                    } else {
                        AndroidView(
                            modifier = Modifier.fillMaxSize(),
                            factory = { context ->
                                WebView(context).apply {
                                    settings.allowFileAccess = false
                                    settings.allowContentAccess = false
                                    webViewClient = object : WebViewClient() {
                                        // Allow anchors within this document only. Never launch external apps.
                                        override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean =
                                            request.url.toString().substringBefore('#').trimEnd('/') != url

                                        override fun onPageFinished(view: WebView, url: String) {
                                            loading = false
                                        }

                                        override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                                            if (request.isForMainFrame) failed = true
                                        }

                                        override fun onReceivedHttpError(view: WebView, request: WebResourceRequest, errorResponse: WebResourceResponse) {
                                            if (request.isForMainFrame) failed = true
                                        }
                                    }
                                    loadUrl(url)
                                }
                            },
                            onRelease = { view ->
                                view.stopLoading()
                                view.webViewClient = WebViewClient()
                                view.destroy()
                            },
                        )
                        if (loading) LinearProgressIndicator(Modifier.fillMaxWidth())
                    }
                }
            }
        }
    }
}
