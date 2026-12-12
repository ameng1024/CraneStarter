package com.aurvis.crane.feature.auth

import android.app.Activity
import android.content.Context
import android.content.Intent
import com.tencent.connect.common.Constants
import com.tencent.tauth.IUiListener
import com.tencent.tauth.Tencent
import com.tencent.tauth.UiError
import kotlinx.coroutines.CancellableContinuation
import kotlinx.coroutines.suspendCancellableCoroutine
import org.json.JSONObject
import kotlin.coroutines.resume

/** 工程里放了 QQ 互联官方 SDK 时：用它拉起授权。 */
internal fun qqLoginChannel(context: Context, appId: String): QqLoginChannel? =
    if (appId.isBlank()) null else QqSdkChannel(appId, context.applicationContext)

private class QqSdkChannel(appId: String, private val context: Context) : QqLoginChannel {
    private val tencent: Tencent = Tencent.createInstance(appId, context)

    /** SDK 回调时要找回发起登录时的监听器；同一时间只允许一次授权在途。 */
    private var listener: QqAuthListener? = null

    override fun isInstalled(): Boolean = tencent.isQQInstalled(context)

    override suspend fun authorize(activity: Activity): ThirdPartyAuth =
        suspendCancellableCoroutine { continuation ->
            val current = QqAuthListener(continuation)
            continuation.invokeOnCancellation { if (listener === current) listener = null }
            listener = current
            // get_user_info：登录用的 access_token / openid，加上昵称和头像，新建账号时拿昵称用
            tencent.login(activity, "get_user_info", current)
        }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?): Boolean {
        val current = listener ?: return false
        if (requestCode != Constants.REQUEST_LOGIN && requestCode != Constants.REQUEST_APPBAR) return false
        Tencent.onActivityResultData(requestCode, resultCode, data, current)
        return true
    }

    private inner class QqAuthListener(
        private val continuation: CancellableContinuation<ThirdPartyAuth>,
    ) : IUiListener {
        private var finished = false

        override fun onComplete(response: Any?) {
            val result = response as? JSONObject
            val accessToken = result?.optString(Constants.PARAM_ACCESS_TOKEN).orEmpty()
            val openId = result?.optString(Constants.PARAM_OPEN_ID).orEmpty()
            finish(
                if (accessToken.isBlank() || openId.isBlank()) {
                    ThirdPartyAuth.Failed(ThirdPartyFailure.Failed)
                } else {
                    ThirdPartyAuth.Granted(ThirdPartyCredentials.QQToken(accessToken, openId))
                },
            )
        }

        override fun onError(error: UiError?) = finish(ThirdPartyAuth.Failed(ThirdPartyFailure.Failed))

        override fun onCancel() = finish(ThirdPartyAuth.Failed(ThirdPartyFailure.Cancelled))

        override fun onWarning(code: Int) = Unit

        /** SDK 的几个回调有可能连着来，只认第一个。 */
        private fun finish(result: ThirdPartyAuth) {
            if (finished) return
            finished = true
            if (listener === this) listener = null
            continuation.resume(result)
        }
    }
}
