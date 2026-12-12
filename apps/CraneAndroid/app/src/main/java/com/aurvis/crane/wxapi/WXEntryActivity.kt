package com.aurvis.crane.wxapi

import android.app.Activity
import android.content.Intent
import android.os.Bundle
import com.aurvis.crane.feature.auth.WeChatAuth
import com.tencent.mm.opensdk.modelbase.BaseReq
import com.tencent.mm.opensdk.modelbase.BaseResp
import com.tencent.mm.opensdk.openapi.IWXAPIEventHandler

/**
 * 微信开放平台指定的回调入口：必须放在「应用包名.wxapi」下，授权完成后微信会拉起它。
 * 这里不显示任何内容，把结果交给 [WeChatAuth] 就结束。
 */
class WXEntryActivity : Activity(), IWXAPIEventHandler {

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        handle(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handle(intent)
    }

    /** SDK 认下这个 Intent 时会在返回前同步回调 [onResp]，所以处理完直接结束。 */
    private fun handle(intent: Intent) {
        WeChatAuth.handleIntent(this, intent, this)
        finish()
    }

    /** 本应用只向微信发请求，不接收微信发来的请求。 */
    override fun onReq(req: BaseReq) = Unit

    override fun onResp(resp: BaseResp) {
        WeChatAuth.deliver(resp)
    }
}
