package com.aurvis.crane.feature.auth

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.content.Intent
import com.aurvis.crane.BuildConfig
import com.tencent.mm.opensdk.modelbase.BaseResp
import com.tencent.mm.opensdk.modelmsg.SendAuth
import com.tencent.mm.opensdk.openapi.IWXAPI
import com.tencent.mm.opensdk.openapi.IWXAPIEventHandler
import com.tencent.mm.opensdk.openapi.WXAPIFactory
import kotlinx.coroutines.CancellableContinuation
import kotlinx.coroutines.suspendCancellableCoroutine
import java.util.UUID
import kotlin.coroutines.resume

/**
 * 第三方登录里 SDK 这一层：判断渠道能不能用、拉起授权、接住 SDK 的回调。
 * 这里只产出 [ThirdPartyCredentials]，身份核实全在后端，所以客户端不碰任何密钥。
 */
class ThirdPartyLogin(context: Context) {
    private val appContext = context.applicationContext
    private val qq: QqLoginChannel? = qqLoginChannel(appContext, BuildConfig.QQ_APP_ID)

    /** 第一次第三方登录拿到、还没用掉的绑定凭据，登录入口页写、绑定手机号页读。 */
    internal val pendingBind = OAuthBindSession()

    /** 这个渠道现在能不能发起登录：能就返回 null，不能就返回原因。 */
    fun failureOf(provider: ThirdPartyProvider): ThirdPartyFailure? = when (provider) {
        ThirdPartyProvider.WeChat -> when {
            BuildConfig.WECHAT_APP_ID.isBlank() -> ThirdPartyFailure.NotConfigured
            !WeChatAuth.isInstalled(appContext) -> ThirdPartyFailure.NotInstalled
            else -> null
        }
        ThirdPartyProvider.QQ -> when {
            qq == null -> ThirdPartyFailure.NotConfigured
            !qq.isInstalled() -> ThirdPartyFailure.NotInstalled
            else -> null
        }
    }

    /** 拉起授权，等到凭据或者失败原因才返回。调用前先用 [failureOf] 确认渠道可用。 */
    suspend fun authorize(provider: ThirdPartyProvider, activity: Activity): ThirdPartyAuth = when (provider) {
        ThirdPartyProvider.WeChat -> WeChatAuth.authorize(appContext)
        ThirdPartyProvider.QQ -> qq?.authorize(activity) ?: ThirdPartyAuth.Failed(ThirdPartyFailure.NotConfigured)
    }

    /**
     * QQ 的授权结果不经过单独的回调页，SDK 要求把 Activity 的 onActivityResult 转交给它。
     * 返回 true 表示这次结果属于 QQ 登录。
     */
    fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?): Boolean =
        qq?.onActivityResult(requestCode, resultCode, data) == true
}

/**
 * 微信授权。授权页在微信里，结果由 `WXEntryActivity` 收到后交给 [deliver]，
 * 所以等结果的那一端挂在这里，不跟着页面走。
 */
internal object WeChatAuth {
    // SendAuth.Resp.errCode 的取值，SDK 没有提供常量
    private const val ERR_OK = 0
    private const val ERR_USER_CANCEL = -2

    private var api: IWXAPI? = null
    private var waiting: CancellableContinuation<ThirdPartyAuth>? = null

    /** 发起授权时带过去的随机串，回来时原样比对，别人的回应冒充不了这一次授权。 */
    private var expectedState: String = ""

    private fun api(context: Context): IWXAPI? {
        val appId = BuildConfig.WECHAT_APP_ID
        if (appId.isBlank()) return null
        return api ?: WXAPIFactory.createWXAPI(context.applicationContext, appId, true).also { created ->
            created.registerApp(appId)
            api = created
        }
    }

    fun isInstalled(context: Context): Boolean = api(context)?.isWXAppInstalled() == true

    /** 给 WXEntryActivity 用：把微信带回来的 Intent 交给 SDK 解析。 */
    fun handleIntent(context: Context, intent: Intent, handler: IWXAPIEventHandler): Boolean =
        api(context)?.handleIntent(intent, handler) == true

    suspend fun authorize(context: Context): ThirdPartyAuth {
        val weChat = api(context) ?: return ThirdPartyAuth.Failed(ThirdPartyFailure.NotConfigured)
        expectedState = UUID.randomUUID().toString()
        return suspendCancellableCoroutine { continuation ->
            continuation.invokeOnCancellation { if (waiting === continuation) waiting = null }
            waiting = continuation
            val request = SendAuth.Req().apply {
                scope = "snsapi_userinfo"
                state = expectedState
            }
            // 微信没装、版本太低这些情况 sendReq 会直接返回 false
            if (!weChat.sendReq(request)) {
                waiting = null
                continuation.resume(ThirdPartyAuth.Failed(ThirdPartyFailure.Failed))
            }
        }
    }

    /** WXEntryActivity 收到微信的回应后调用。没有在等授权，或者不是这次授权的回应，就忽略。 */
    fun deliver(resp: BaseResp) {
        val continuation = waiting ?: return
        waiting = null
        val result = when {
            resp !is SendAuth.Resp -> ThirdPartyAuth.Failed(ThirdPartyFailure.Failed)
            resp.errCode == ERR_USER_CANCEL -> ThirdPartyAuth.Failed(ThirdPartyFailure.Cancelled)
            resp.errCode == ERR_OK && resp.code.isNotBlank() && resp.state == expectedState ->
                ThirdPartyAuth.Granted(ThirdPartyCredentials.WeChatCode(resp.code))
            // 用户拒绝了授权，或者安装包的签名和开放平台登记的对不上
            else -> ThirdPartyAuth.Failed(ThirdPartyFailure.Failed)
        }
        continuation.resume(result)
    }
}

/**
 * 从一份 Context 拆出宿主 Activity。只能对根视图的 Context 用：
 * 应用为了切语言提供给组合的 LocalContext 是一份新建的配置上下文，和 Activity 之间没有链条。
 */
internal fun Context.activityOrNull(): Activity? {
    var current = this
    while (current is ContextWrapper) {
        if (current is Activity) return current
        current = current.baseContext
    }
    return null
}
