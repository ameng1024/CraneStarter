package com.aurvis.crane.core.navigation

import kotlinx.serialization.Serializable

/**
 * 类型安全路由：每个页面一个可序列化对象或数据类，参数跟着类走。
 * 新增页面时在这里加一个路由，再在 `CraneApp` 的 NavHost 里注册。
 *
 * 四个一级页面（能力、组件、业务、我的）挂在底部导航上，其余页面都压在同一条返回栈上。
 */
@Serializable
data object PlaygroundRoute

@Serializable
data object ComponentsRoute

@Serializable
data object BusinessRoute

@Serializable
data object ProfileRoute

@Serializable
data object EditProfileRoute

@Serializable
data object MessagesRoute

@Serializable
data class MessageDetailRoute(val id: String)

@Serializable
data object SettingsRoute

@Serializable
data object HelpRoute

@Serializable
data object FeedbackRoute

@Serializable
data object AboutRoute

@Serializable
data object NetworkDemoRoute

@Serializable
data object PagingDemoRoute

@Serializable
data object DatabaseDemoRoute

@Serializable
data object StorageDemoRoute

@Serializable
data class NavArgsDemoRoute(
    val source: String = "playground",
    val step: Int = 1,
)

@Serializable
data object NavResultDemoRoute

@Serializable
data object AuthLoginRoute

/** 登录的几个子页面，都压在 [AuthLoginRoute] 上面，登录或注册成功后一起退掉。 */
@Serializable
data object AuthAccountLoginRoute

@Serializable
data object AuthSmsLoginRoute

@Serializable
data object AuthRegisterRoute

@Serializable
data object AuthResetPasswordRoute

/** 微信、QQ 第一次登录时要先绑定手机号。 */
@Serializable
data object AuthOAuthBindRoute

@Serializable
data object AccountSecurityRoute

@Serializable
data object MemberDemoRoute

@Serializable
data object ScreenAdaptDemoRoute
