package com.aurvis.crane.feature.auth

import android.content.Context

/** 工程里没有 QQ 互联 SDK 时：不提供 QQ 登录通道，入口点了提示「暂未开放」。 */
internal fun qqLoginChannel(context: Context, appId: String): QqLoginChannel? = null
