package com.aurvis.crane.feature.auth

import android.app.Activity
import android.content.Context
import android.content.Intent

/** 支持的第三方登录渠道；[id] 就是后端 `provider` 字段的取值。 */
enum class ThirdPartyProvider(val id: String) {
    WeChat("wechat"),
    QQ("qq"),
}

/** 客户端 SDK 授权后拿到的凭据，原样交给后端去平台核实。应用的密钥都不在客户端。 */
sealed interface ThirdPartyCredentials {
    /** 微信：一次性授权码，后端拿它和 AppSecret 换 openid。 */
    data class WeChatCode(val code: String) : ThirdPartyCredentials

    /** QQ：SDK 直接给出访问令牌和 openid，后端向 QQ 确认它们确实是发给本应用的。 */
    data class QQToken(val accessToken: String, val openId: String) : ThirdPartyCredentials
}

/** 没拿到凭据的原因；文案由页面按资源取。 */
enum class ThirdPartyFailure {
    /** 这个渠道还没配 AppID，或者工程里没有它的 SDK。 */
    NotConfigured,
    /** 手机上没装对应的 App。 */
    NotInstalled,
    /** 用户在授权页点了返回或取消。 */
    Cancelled,
    /** 平台拒绝了授权，或者 SDK 调用没有成功。 */
    Failed,
}

/** 授权这一步的结果。 */
sealed interface ThirdPartyAuth {
    data class Granted(val credentials: ThirdPartyCredentials) : ThirdPartyAuth
    data class Failed(val reason: ThirdPartyFailure) : ThirdPartyAuth
}

/** 页面要提示的一次授权失败：哪个渠道、什么原因。 */
data class ThirdPartyFailureInfo(
    val provider: ThirdPartyProvider,
    val reason: ThirdPartyFailure,
)

/**
 * QQ 登录通道。实现在 `src/qq` 下，只有工程里放了 QQ 互联官方 SDK 的 jar 才会编进来；
 * 没放时走 `src/noqq` 的空实现，QQ 入口点了提示「暂未开放」。
 *
 * 两个目录各提供一份同名的 `qqLoginChannel(context, appId)`，按 AppID 创建通道，AppID 为空时返回 null。
 */
internal interface QqLoginChannel {
    fun isInstalled(): Boolean

    suspend fun authorize(activity: Activity): ThirdPartyAuth

    /** 是这次授权的回调就交给 SDK 处理并返回 true。 */
    fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?): Boolean
}
