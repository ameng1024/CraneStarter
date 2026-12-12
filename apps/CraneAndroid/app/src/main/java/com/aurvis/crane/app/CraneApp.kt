package com.aurvis.crane.app

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Build
import androidx.compose.material.icons.filled.ShoppingCart
import androidx.compose.material.icons.automirrored.filled.List
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.Icon
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import androidx.navigation.NavDestination
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneBackground
import com.aurvis.crane.core.navigation.AccountSecurityRoute
import com.aurvis.crane.core.navigation.AboutRoute
import com.aurvis.crane.core.navigation.AuthAccountLoginRoute
import com.aurvis.crane.core.navigation.AuthLoginRoute
import com.aurvis.crane.core.navigation.AuthOAuthBindRoute
import com.aurvis.crane.core.navigation.AuthRegisterRoute
import com.aurvis.crane.core.navigation.AuthResetPasswordRoute
import com.aurvis.crane.core.navigation.AuthSmsLoginRoute
import com.aurvis.crane.core.navigation.BusinessRoute
import com.aurvis.crane.core.navigation.ComponentsRoute
import com.aurvis.crane.core.navigation.DatabaseDemoRoute
import com.aurvis.crane.core.navigation.EditProfileRoute
import com.aurvis.crane.core.navigation.FeedbackRoute
import com.aurvis.crane.core.navigation.HelpRoute
import com.aurvis.crane.core.navigation.MemberDemoRoute
import com.aurvis.crane.core.navigation.MessageDetailRoute
import com.aurvis.crane.core.navigation.MessagesRoute
import com.aurvis.crane.core.navigation.NavArgsDemoRoute
import com.aurvis.crane.core.navigation.NavResultDemoRoute
import com.aurvis.crane.core.navigation.ScreenAdaptDemoRoute
import com.aurvis.crane.core.navigation.NetworkDemoRoute
import com.aurvis.crane.core.navigation.PagingDemoRoute
import com.aurvis.crane.core.navigation.PlaygroundRoute
import com.aurvis.crane.core.navigation.ProfileRoute
import com.aurvis.crane.core.navigation.SettingsRoute
import com.aurvis.crane.core.navigation.StorageDemoRoute
import com.aurvis.crane.feature.about.AboutScreen
import com.aurvis.crane.feature.about.AuroraBackground
import com.aurvis.crane.feature.auth.AccountLoginScreen
import com.aurvis.crane.feature.auth.AccountSecurityScreen
import com.aurvis.crane.feature.auth.LoginScreen
import com.aurvis.crane.feature.auth.OAuthBindPhoneScreen
import com.aurvis.crane.feature.auth.RegisterScreen
import com.aurvis.crane.feature.auth.ResetPasswordScreen
import com.aurvis.crane.feature.auth.SmsLoginScreen
import com.aurvis.crane.feature.business.BusinessScreen
import com.aurvis.crane.feature.components.ComponentsScreen
import com.aurvis.crane.feature.demo.DatabaseDemoScreen
import com.aurvis.crane.feature.demo.MemberDemoScreen
import com.aurvis.crane.feature.demo.ScreenAdaptDemoScreen
import com.aurvis.crane.feature.demo.NavArgsDemoScreen
import com.aurvis.crane.feature.demo.NavResultDemoScreen
import com.aurvis.crane.feature.demo.NetworkDemoScreen
import com.aurvis.crane.feature.demo.PagingDemoScreen
import com.aurvis.crane.feature.demo.StorageDemoScreen
import com.aurvis.crane.feature.feedback.FeedbackScreen
import com.aurvis.crane.feature.help.HelpScreen
import com.aurvis.crane.feature.messages.InboxScreen
import com.aurvis.crane.feature.messages.MessageDetailScreen
import com.aurvis.crane.feature.playground.DemoDestination
import com.aurvis.crane.feature.playground.PlaygroundScreen
import com.aurvis.crane.feature.profile.ProfileScreen
import com.aurvis.crane.feature.profile.EditProfileScreen
import com.aurvis.crane.feature.profile.ProfileAccountViewModel
import com.aurvis.crane.feature.settings.SettingsScreen
import com.aurvis.crane.feature.update.AppUpdateHost
import com.aurvis.crane.feature.update.AppUpdateRepository
import com.aurvis.crane.feature.update.AppUpdateViewModel
import kotlinx.coroutines.launch

private const val READ_MESSAGE_RESULT = "read_message_id"

/** 登录相关页面的数量，退登录流程时用它兜底，避免循环退不掉。 */
private const val AUTH_ROUTES = 6

/**
 * 一条导航管全部页面：底部四个 Tab（能力、组件、业务、我的）是一级页面，
 * 示例页、设置页、帮助、反馈、登录都压在同一条返回栈上。
 * 路由用 @Serializable 类声明，参数走类型安全 API，不再拼字符串。
 */
@Composable
fun CraneApp(container: AppContainer) {
    val navController = rememberNavController()
    val session by container.session.snapshot.collectAsStateWithLifecycle(initialValue = null)
    val token = session?.token
    val sessionProfile = session?.profile
    val loggedIn = !token.isNullOrBlank()
    val profileViewModelKey = "profile-${token.hashCode()}"
    val profileViewModelFactory = remember(container.auth) {
        viewModelFactory { initializer { ProfileAccountViewModel(container.auth) } }
    }
    val scope = rememberCoroutineScope()
    val snackbarHostState = remember { SnackbarHostState() }
    var signingOut by remember(token) { mutableStateOf(false) }
    val signOutFailed = stringResource(R.string.profile_logout_failed)
    val sessionExpiredText = stringResource(R.string.auth_session_expired)

    // 任一接口带着 Token 被 401：容器已清登录态，这里只负责提示一次。
    LaunchedEffect(container) {
        container.sessionExpired.collect {
            snackbarHostState.showSnackbar(sessionExpiredText)
        }
    }

    // 在线状态：前台立即心跳、之后每 30s 一次，切后台停止；服务端 TTL 90s 会自动判离线。
    // 未登录时上报器内部直接跳过，不做无意义请求。
    val lifecycleOwner = LocalLifecycleOwner.current
    DisposableEffect(lifecycleOwner) {
        val observer = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_START -> container.presence.start(scope)
                Lifecycle.Event.ON_STOP -> container.presence.stop()
                else -> Unit
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        // 组合可能发生在 ON_START 之后，这里补一次判断，避免第一次心跳要等下一次切前台
        if (lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) {
            container.presence.start(scope)
        }
        onDispose {
            lifecycleOwner.lifecycle.removeObserver(observer)
            container.presence.stop()
        }
    }

    // 版本策略是应用级状态：启动检查一次，设置页手动检查复用同一个 ViewModel。
    val updateViewModel: AppUpdateViewModel = viewModel(
        factory = viewModelFactory {
            initializer { AppUpdateViewModel(AppUpdateRepository(container.api)) }
        },
    )
    val updateState by updateViewModel.state.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { updateViewModel.check() }

    // 结果回传的落点：示例页把值写在这里，能力页直接读，不依赖返回栈时序。
    var lastResult by rememberSaveable { mutableStateOf<String?>(null) }

    val backStackEntry by navController.currentBackStackEntryAsState()
    val currentDestination = backStackEntry?.destination
    val onCapabilities = currentDestination?.hasRoute<PlaygroundRoute>() == true
    val onComponents = currentDestination?.hasRoute<ComponentsRoute>() == true
    val onBusiness = currentDestination?.hasRoute<BusinessRoute>() == true
    val onProfile = currentDestination?.hasRoute<ProfileRoute>() == true
    val showBottomBar = onCapabilities || onComponents || onBusiness || onProfile

    val onAbout = currentDestination?.hasRoute<AboutRoute>() == true
    // 「关于我们」的极光透明度由页面自己算（随滚动淡出、参与入场），这里只负责把它画出来
    val aboutAuroraAlpha = remember { mutableFloatStateOf(0f) }

    // 一级页面互切：保留各自的返回栈与滚动位置，不叠重复页面。
    fun switchTab(route: Any) {
        navController.navigate(route) {
            popUpTo(navController.graph.findStartDestination().id) { saveState = true }
            launchSingleTop = true
            restoreState = true
        }
    }

    // 认证流程结束后回到进入前的页面：登录相关的几个页面全部退掉。
    fun onAuthRoute(route: NavDestination? = navController.currentDestination): Boolean = route?.let { destination ->
        destination.hasRoute<AuthLoginRoute>() ||
            destination.hasRoute<AuthAccountLoginRoute>() ||
            destination.hasRoute<AuthSmsLoginRoute>() ||
            destination.hasRoute<AuthRegisterRoute>() ||
            destination.hasRoute<AuthResetPasswordRoute>() ||
            destination.hasRoute<AuthOAuthBindRoute>()
    } == true


    fun requireLogin(target: String) {
        navController.navigate(AuthLoginRoute) { launchSingleTop = true }
        navController.currentBackStackEntry?.savedStateHandle?.set("afterLogin", target)
    }

    fun leaveAuth() {
        var target: String? = null
        var remaining = AUTH_ROUTES
        while (remaining-- > 0 && onAuthRoute()) {
            val entry = navController.currentBackStackEntry
            if (entry?.destination?.hasRoute<AuthLoginRoute>() == true) {
                target = entry.savedStateHandle.remove<String>("afterLogin")
            }
            if (!navController.popBackStack()) break
        }
        when (target) {
            "security" -> navController.navigate(AccountSecurityRoute)
            "messages" -> navController.navigate(MessagesRoute)
        }
    }

    // 登录、注册成功后的收尾：补一次在线心跳，再退出登录流程
    var completingLogin by rememberSaveable { mutableStateOf(false) }
    val onSignedIn: () -> Unit = { completingLogin = true }
    LaunchedEffect(completingLogin, loggedIn) {
        if (completingLogin && loggedIn) {
            completingLogin = false
            scope.launch { container.presence.beat() }
            leaveAuth()
        }
    }

    CraneBackground {
        // 「关于我们」的极光画在最底层：导航容器给每个页面让出了状态栏，
        // 画在页面里的话极光只能从状态栏下沿开始，顶上会留一条背景色的白边
        AnimatedVisibility(
            visible = onAbout,
            enter = fadeIn(),
            exit = fadeOut(),
            modifier = Modifier.fillMaxSize(),
        ) {
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .graphicsLayer { alpha = aboutAuroraAlpha.floatValue },
            ) {
                AuroraBackground()
            }
        }

        Surface(
            modifier = Modifier.fillMaxSize(),
            // NavHost 在系统栏内布局，认证页的底色需要从外层延伸到系统栏。
            color = if (onAuthRoute(currentDestination)) MaterialTheme.colorScheme.surface else Color.Transparent,
            contentColor = MaterialTheme.colorScheme.onBackground,
        ) {
            Scaffold(
                containerColor = Color.Transparent,
                snackbarHost = { SnackbarHost(snackbarHostState) },
                bottomBar = {
                    if (showBottomBar) {
                        // 选中项的文字取当正文色用的那一阶品牌色，亮色主题下也看得清
                        val itemColors = NavigationBarItemDefaults.colors(
                            selectedIconColor = MaterialTheme.colorScheme.onPrimaryContainer,
                            selectedTextColor = MaterialTheme.colorScheme.secondary,
                            indicatorColor = MaterialTheme.colorScheme.primaryContainer,
                        )
                        Column {
                            HorizontalDivider(
                                color = MaterialTheme.colorScheme.outlineVariant,
                            )
                            NavigationBar(
                                containerColor = MaterialTheme.colorScheme.surfaceContainer,
                                tonalElevation = 0.dp,
                            ) {
                            NavigationBarItem(
                                selected = onCapabilities,
                                onClick = { switchTab(PlaygroundRoute) },
                                icon = { Icon(Icons.AutoMirrored.Filled.List, contentDescription = null) },
                                label = { Text(stringResource(R.string.tab_capabilities)) },
                                colors = itemColors,
                            )
                            NavigationBarItem(
                                selected = onComponents,
                                onClick = { switchTab(ComponentsRoute) },
                                icon = { Icon(Icons.Filled.Build, contentDescription = null) },
                                label = { Text(stringResource(R.string.tab_components)) },
                                colors = itemColors,
                            )
                            NavigationBarItem(
                                selected = onBusiness,
                                onClick = { switchTab(BusinessRoute) },
                                icon = { Icon(Icons.Filled.ShoppingCart, contentDescription = null) },
                                label = { Text(stringResource(R.string.tab_business)) },
                                colors = itemColors,
                            )
                            NavigationBarItem(
                                selected = onProfile,
                                onClick = { switchTab(ProfileRoute) },
                                icon = { Icon(Icons.Filled.Person, contentDescription = null) },
                                label = { Text(stringResource(R.string.tab_profile)) },
                                colors = itemColors,
                            )
                            }
                        }
                    }
                },
            ) { innerPadding ->
                NavHost(
                    navController = navController,
                    startDestination = PlaygroundRoute,
                    modifier = Modifier.fillMaxSize().padding(innerPadding),
                    predictivePopEnterTransition = { fadeIn(tween(durationMillis = 220)) },
                    predictivePopExitTransition = { fadeOut(tween(durationMillis = 220)) },
                ) {
                    composable<PlaygroundRoute> {
                        PlaygroundScreen(
                            container = container,
                            lastResult = lastResult,
                            onOpen = { destination ->
                                when (destination) {
                                    DemoDestination.Network -> navController.navigate(NetworkDemoRoute)
                                    DemoDestination.Paging -> navController.navigate(PagingDemoRoute)
                                    DemoDestination.Database -> navController.navigate(DatabaseDemoRoute)
                                    DemoDestination.Storage -> navController.navigate(StorageDemoRoute)
                                    DemoDestination.NavArgs -> navController.navigate(
                                        NavArgsDemoRoute(source = "playground", step = 1),
                                    )
                                    DemoDestination.NavResult -> navController.navigate(NavResultDemoRoute)
                                    // 登录拦截：未登录先进登录页，登录后回到能力页再点一次即放行。
                                    DemoDestination.LoginGate -> navController.navigate(
                                        if (loggedIn) MemberDemoRoute else AuthLoginRoute,
                                    )
                                    DemoDestination.ScreenAdapt -> navController.navigate(ScreenAdaptDemoRoute)
                                }
                            },
                        )
                    }

                    composable<ComponentsRoute> {
                        ComponentsScreen()
                    }

                    composable<BusinessRoute> {
                        BusinessScreen(
                            repository = container.siteBanners,
                            onOpenAppPage = openAppPage@ { path ->
                                val slug = path.removePrefix("cranestarter://")
                                    .removePrefix("/pages/").removePrefix("/").removeSuffix("/index")
                                when (slug) {
                                    "home", "business" -> switchTab(BusinessRoute)
                                    "profile" -> switchTab(ProfileRoute)
                                    "settings" -> navController.navigate(SettingsRoute) { launchSingleTop = true }
                                    "help" -> navController.navigate(HelpRoute) { launchSingleTop = true }
                                    "feedback" -> navController.navigate(FeedbackRoute) { launchSingleTop = true }
                                    "about" -> navController.navigate(AboutRoute) { launchSingleTop = true }
                                    else -> return@openAppPage false
                                }
                                true
                            },
                        )
                    }

                    composable<ProfileRoute> {
                        ProfileScreen(
                            loggedIn = loggedIn,
                            sessionProfile = sessionProfile,
                            viewModel = viewModel(key = profileViewModelKey, factory = profileViewModelFactory),
                            messages = container.messages,
                            snackbarHostState = snackbarHostState,
                            versionName = container.config.versionName,
                            onSignIn = { navController.navigate(AuthLoginRoute) },
                            signingOut = signingOut,
                            onSignOut = {
                                if (!signingOut && token != null) {
                                    signingOut = true
                                    scope.launch {
                                        try {
                                            container.auth.logout(token)
                                        } catch (cancelled: kotlinx.coroutines.CancellationException) {
                                            throw cancelled
                                        } catch (_: Exception) {
                                            snackbarHostState.showSnackbar(signOutFailed)
                                        } finally {
                                            signingOut = false
                                        }
                                    }
                                }
                            },
                            onEditProfile = {
                                navController.navigate(EditProfileRoute) { launchSingleTop = true }
                            },
                            onOpenMessages = {
                                if (loggedIn) navController.navigate(MessagesRoute)
                                else requireLogin("messages")
                            },
                            onOpenSettings = { navController.navigate(SettingsRoute) },
                            onOpenHelp = { navController.navigate(HelpRoute) },
                            onOpenFeedback = { navController.navigate(FeedbackRoute) },
                            onOpenAbout = { navController.navigate(AboutRoute) },
                        )
                    }

                    composable<EditProfileRoute> { entry ->
                        if (!loggedIn) {
                            LaunchedEffect(session) {
                                if (session != null && navController.currentBackStackEntry == entry) navController.popBackStack()
                            }
                            return@composable
                        }
                        val profileEntry = remember(entry) { navController.getBackStackEntry<ProfileRoute>() }
                        EditProfileScreen(
                            onOpenSecurity = { navController.navigate(AccountSecurityRoute) { launchSingleTop = true } },
                            viewModel = viewModel(
                                viewModelStoreOwner = profileEntry,
                                key = profileViewModelKey,
                                factory = profileViewModelFactory,
                            ),
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<MessagesRoute> { entry ->
                        val readMessageId by entry.savedStateHandle.getStateFlow<String?>(READ_MESSAGE_RESULT, null)
                            .collectAsStateWithLifecycle()
                        InboxScreen(
                            repository = container.messages,
                            token = token,
                            readMessageId = readMessageId,
                            onReadResultConsumed = { entry.savedStateHandle[READ_MESSAGE_RESULT] = null },
                            onOpenMessage = { id -> navController.navigate(MessageDetailRoute(id)) },
                            onSignIn = { navController.navigate(AuthLoginRoute) },
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<MessageDetailRoute> { entry ->
                        MessageDetailScreen(
                            api = container.api,
                            repository = container.messages,
                            messageId = entry.toRoute<MessageDetailRoute>().id,
                            token = token,
                            onMessageRead = { id ->
                                navController.getBackStackEntry<MessagesRoute>().savedStateHandle[READ_MESSAGE_RESULT] = id
                            },
                            onSignIn = { navController.navigate(AuthLoginRoute) },
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<SettingsRoute> {
                        SettingsScreen(
                            container = container,
                            checkingUpdate = updateState.checking,
                            onCheckUpdate = { updateViewModel.check(manual = true) },
                            onOpenAccountSecurity = {
                                if (loggedIn) navController.navigate(AccountSecurityRoute) else requireLogin("security")
                            },
                            onOpenHelp = { navController.navigate(HelpRoute) },
                            // 重看引导页：把「看过」的标记清掉，它就会盖在当前页面上，看完自动回来
                            onOpenGuide = { scope.launch { container.settings.setGuideCompleted(false) } },
                            onOpenFeedback = { navController.navigate(FeedbackRoute) },
                            onOpenAbout = { navController.navigate(AboutRoute) },
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<AboutRoute> {
                        AboutScreen(
                            config = container.config,
                            onAuroraAlpha = { aboutAuroraAlpha.floatValue = it },
                            onOpenFeedback = { navController.navigate(FeedbackRoute) },
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<HelpRoute> {
                        HelpScreen(
                            config = container.config,
                            onOpenFeedback = { navController.navigate(FeedbackRoute) },
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<FeedbackRoute> {
                        FeedbackScreen(
                            container = container,
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<NetworkDemoRoute> {
                        NetworkDemoScreen(
                            repository = container.demo,
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<PagingDemoRoute> {
                        PagingDemoScreen(
                            repository = container.demo,
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<DatabaseDemoRoute> {
                        DatabaseDemoScreen(
                            dao = container.notes,
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<StorageDemoRoute> {
                        StorageDemoScreen(
                            store = container.local,
                            cache = container.cache,
                            session = container.session,
                            onOpenLogin = { navController.navigate(AuthLoginRoute) },
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<NavArgsDemoRoute> { entry ->
                        val route = entry.toRoute<NavArgsDemoRoute>()
                        NavArgsDemoScreen(
                            source = route.source,
                            step = route.step,
                            onBack = { navController.popBackStack() },
                            onNext = { nextStep ->
                                navController.navigate(
                                    NavArgsDemoRoute(source = route.source, step = nextStep),
                                )
                            },
                        )
                    }

                    composable<NavResultDemoRoute> {
                        NavResultDemoScreen(
                            onBack = { navController.popBackStack() },
                            onPick = { value ->
                                lastResult = value
                                navController.popBackStack()
                            },
                        )
                    }

                    composable<AuthLoginRoute> {
                        LoginScreen(
                            onSignedIn = onSignedIn,
                            repository = container.auth,
                            thirdPartyLogin = container.thirdPartyLogin,
                            onBack = { navController.popBackStack() },
                            onOpenSmsLogin = { navController.navigate(AuthSmsLoginRoute) },
                            onOpenAccountLogin = { navController.navigate(AuthAccountLoginRoute) },
                            onOpenBindPhone = { navController.navigate(AuthOAuthBindRoute) },
                        )
                    }

                    composable<AuthAccountLoginRoute> {
                        AccountLoginScreen(
                            consent = rememberSaveable { mutableStateOf(false) },
                            repository = container.auth,
                            onBack = { navController.popBackStack() },
                            onOpenRegister = { navController.navigate(AuthRegisterRoute) },
                            onOpenReset = { navController.navigate(AuthResetPasswordRoute) },
                            onSignedIn = onSignedIn,
                        )
                    }

                    composable<AuthSmsLoginRoute> {
                        SmsLoginScreen(
                            consent = rememberSaveable { mutableStateOf(false) },
                            repository = container.auth,
                            onBack = { navController.popBackStack() },
                            onOpenRegister = { navController.navigate(AuthRegisterRoute) },
                            onOpenReset = { navController.navigate(AuthResetPasswordRoute) },
                            onSignedIn = onSignedIn,
                        )
                    }

                    composable<AuthRegisterRoute> {
                        RegisterScreen(
                            consent = rememberSaveable { mutableStateOf(false) },
                            repository = container.auth,
                            onBack = { navController.popBackStack() },
                            onSignedIn = onSignedIn,
                        )
                    }

                    // 微信、QQ 第一次登录时先绑定手机号，登录态落在这一步
                    composable<AuthOAuthBindRoute> {
                        OAuthBindPhoneScreen(
                            consent = rememberSaveable { mutableStateOf(false) },
                            repository = container.auth,
                            thirdPartyLogin = container.thirdPartyLogin,
                            onBack = { navController.popBackStack() },
                            onSignedIn = onSignedIn,
                        )
                    }

                    composable<AuthResetPasswordRoute> {
                        ResetPasswordScreen(
                            repository = container.auth,
                            onBack = { navController.popBackStack() },
                            // 重置后回到登录页，用新密码重新登录
                            onDone = { navController.popBackStack() },
                        )
                    }

                    composable<AccountSecurityRoute> { entry ->
                        if (session == null) return@composable
                        val passwordChangedText = stringResource(R.string.account_password_changed)
                        val accountDeletedText = stringResource(R.string.account_deleted)
                        AccountSecurityScreen(
                            loggedIn = loggedIn,
                            repository = container.auth,
                            thirdPartyLogin = container.thirdPartyLogin,
                            onBack = { if (navController.currentBackStackEntry == entry) navController.popBackStack() },
                            onPasswordChanged = {
                                // 改密后登录态已经清掉，退回上一层时提示重新登录
                                scope.launch { snackbarHostState.showSnackbar(passwordChangedText) }
                                navController.popBackStack()
                            },
                            onAccountDeleted = {
                                scope.launch { snackbarHostState.showSnackbar(accountDeletedText) }
                                navController.popBackStack()
                            },
                        )
                    }


                    composable<ScreenAdaptDemoRoute> {
                        ScreenAdaptDemoScreen(
                            onBack = { navController.popBackStack() },
                        )
                    }

                    composable<MemberDemoRoute> {
                        if (loggedIn) {
                            MemberDemoScreen(
                                session = container.session,
                                onBack = { navController.popBackStack() },
                            )
                        } else {
                            // 真正的路由拦截点：未登录直接改道登录页，不进业务页面。
                            LaunchedEffect(Unit) {
                                navController.navigate(AuthLoginRoute) {
                                    popUpTo<MemberDemoRoute> { inclusive = true }
                                }
                            }
                        }
                    }
                }
            }
        }

        AppUpdateHost(
            state = updateState,
            onDismiss = updateViewModel::dismissPrompt,
            onResultShown = updateViewModel::consumeManualResult,
        )
    }
}
