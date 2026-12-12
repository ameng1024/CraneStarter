package com.aurvis.crane.feature.auth

/**
 * 第一次第三方登录拿到、还没用掉的绑定凭据。
 * 只放内存：进程被回收就得重新授权，它本身也只有 10 分钟有效。
 */
internal class OAuthBindSession {
    private var pending: PendingOAuthBind? = null

    fun save(bind: PendingOAuthBind) {
        pending = bind
    }

    /** 拿当前还能用的那一份；已经过期的当作没有。 */
    fun peek(now: Long = System.currentTimeMillis()): PendingOAuthBind? =
        pending?.takeIf { now < it.expiresAtMillis }

    fun clear() {
        pending = null
    }
}

/** 后端已经核实过的第三方身份，加上绑定手机号要用的 ticket。 */
data class PendingOAuthBind(
    val provider: ThirdPartyProvider,
    val nickname: String,
    val ticket: String,
    val expiresAtMillis: Long,
) {
    companion object {
        /** 后端的 ticket 有效期是 10 分钟；客户端按短一点算，避免卡在最后一秒。 */
        const val VALID_MILLIS = 9 * 60 * 1000L
    }
}
