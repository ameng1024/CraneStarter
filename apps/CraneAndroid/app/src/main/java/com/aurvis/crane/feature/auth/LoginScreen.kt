package com.aurvis.crane.feature.auth

import android.widget.Toast
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.slideInVertically
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.TextButton
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import com.aurvis.crane.core.design.PageTopBar

/**
 * 登录入口页：Logo 从上方落下来，底部的入口区从下方升上去。
 * 验证码登录是主按钮，账号密码登录是描边按钮，底部是第三方登录。
 *
 * 微信、QQ 走的是真实登录：SDK 授权后把凭据交给后端核实。这个身份第一次使用时要先绑定手机号，
 * 由 [onOpenBindPhone] 去绑定页。没配 AppID 的渠道点了给提示。
 */
@Composable
fun LoginScreen(
    repository: AuthRepository,
    thirdPartyLogin: ThirdPartyLogin,
    onBack: () -> Unit,
    onOpenSmsLogin: () -> Unit,
    onOpenAccountLogin: () -> Unit,
    onOpenBindPhone: () -> Unit,
    onSignedIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: ThirdPartyLoginViewModel = viewModel(
        factory = viewModelFactory { initializer { ThirdPartyLoginViewModel(repository, thirdPartyLogin) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    // 拉起授权要用宿主 Activity。只认根视图的 Context：应用为了切语言会把 LocalContext 换成一份
    // 和 Activity 没有链条关系的 Context，LocalActivity 的默认查找也会因此落空
    val activity = LocalView.current.context.activityOrNull()
    // 进页面只播一次入场动画；旋转或进程重建后不再重播
    var played by rememberSaveable { mutableStateOf(false) }
    val animationState = remember { MutableTransitionState(played) }
    LaunchedEffect(Unit) {
        animationState.targetState = true
        played = true
    }

    LaunchedEffect(state.done) { if (state.done) onSignedIn() }

    LaunchedEffect(state.bindRequired) {
        if (state.bindRequired) {
            viewModel.consumeBindRequired()
            onOpenBindPhone()
        }
    }

    // 没拿到凭据的原因用 Toast 提示一次；用户自己取消的就不打扰了
    val failure = state.failure
    val failureText = when (failure?.reason) {
        ThirdPartyFailure.NotConfigured ->
            context.getString(R.string.auth_third_party_unavailable, failure.provider.label())
        ThirdPartyFailure.NotInstalled ->
            context.getString(R.string.auth_third_party_not_installed, failure.provider.label())
        ThirdPartyFailure.Failed -> context.getString(R.string.auth_third_party_failed)
        ThirdPartyFailure.Cancelled, null -> null
    }
    LaunchedEffect(failure) {
        if (failure != null) {
            failureText?.let { Toast.makeText(context, it, Toast.LENGTH_SHORT).show() }
            viewModel.consumeFailure()
        }
    }

    var pendingProvider by rememberSaveable { mutableStateOf<ThirdPartyProvider?>(null) }
    pendingProvider?.let { provider ->
        AlertDialog(
            onDismissRequest = { pendingProvider = null },
            title = { Text(stringResource(R.string.auth_provider_title, provider.label())) },
            text = { AuthAgreementText(stringResource(R.string.auth_provider_agreement)) },
            confirmButton = {
                TextButton(
                    enabled = !state.authorizing,
                    onClick = {
                        pendingProvider = null
                        viewModel.login(activity, provider)
                    },
                ) { Text(stringResource(R.string.auth_agree_and_login)) }
            },
            dismissButton = {
                TextButton(onClick = { pendingProvider = null }) { Text(stringResource(R.string.action_cancel)) }
            },
        )
    }

    BoxWithConstraints(
        modifier = modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.surface),
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .heightIn(min = maxHeight)
                .padding(horizontal = 24.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            AnimatedVisibility(
                visibleState = animationState,
                enter = slideInVertically(
                    initialOffsetY = { -it },
                    animationSpec = spring(
                        dampingRatio = Spring.DampingRatioMediumBouncy,
                        stiffness = Spring.StiffnessLow,
                    ),
                ),
            ) {
                Column(
                    modifier = Modifier.padding(top = 80.dp, bottom = 24.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    Image(
                        painter = painterResource(R.drawable.brand_mark),
                        contentDescription = null,
                        modifier = Modifier.size(120.dp).clip(MaterialTheme.shapes.extraLarge),
                    )
                    Spacer(Modifier.height(20.dp))
                    Text(
                        text = stringResource(R.string.app_name),
                        style = MaterialTheme.typography.headlineMedium,
                        color = MaterialTheme.colorScheme.onSurface,
                    )
                    Spacer(Modifier.height(8.dp))
                    Text(
                        text = stringResource(R.string.auth_login_subtitle),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        textAlign = TextAlign.Center,
                    )
                }
            }

            Spacer(modifier = Modifier.weight(1f))

            AnimatedVisibility(
                visibleState = animationState,
                enter = slideInVertically(
                    initialOffsetY = { it },
                    animationSpec = tween(durationMillis = 500, delayMillis = 100),
                ),
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(bottom = 24.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    AuthButton(
                        text = stringResource(R.string.auth_sms_login),
                        enabled = !state.authorizing,
                        onClick = onOpenSmsLogin,
                    )
                    Spacer(modifier = Modifier.height(20.dp))
                    AuthButton(
                        text = stringResource(R.string.auth_account_login),
                        enabled = !state.authorizing,
                        onClick = onOpenAccountLogin,
                        outlined = true,
                    )
                }
            }

            Spacer(modifier = Modifier.weight(1f))

            AnimatedVisibility(
                visibleState = animationState,
                enter = slideInVertically(
                    initialOffsetY = { it },
                    animationSpec = tween(durationMillis = 500, delayMillis = 100),
                ),
            ) {
                Column(
                    modifier = Modifier.fillMaxWidth().padding(bottom = 24.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    Text(
                        text = stringResource(R.string.auth_other_login_methods),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Spacer(modifier = Modifier.height(16.dp))

                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(
                            space = 64.dp,
                            alignment = Alignment.CenterHorizontally,
                        ),
                    ) {
                        ThirdPartyLoginButton(
                            icon = R.drawable.ic_login_wechat,
                            name = stringResource(R.string.auth_third_party_wechat),
                            enabled = !state.authorizing,
                            onClick = { pendingProvider = ThirdPartyProvider.WeChat },
                        )
                        ThirdPartyLoginButton(
                            icon = R.drawable.ic_login_qq,
                            name = stringResource(R.string.auth_third_party_qq),
                            enabled = !state.authorizing,
                            onClick = { pendingProvider = ThirdPartyProvider.QQ },
                        )
                    }
                }
            }
        }

        PageTopBar(title = null, onBack = onBack)
    }
}

/** 第三方登录入口：图标在上、名字在下。 */
@Composable
private fun ThirdPartyLoginButton(icon: Int, name: String, enabled: Boolean, onClick: () -> Unit) {
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        IconButton(enabled = enabled, onClick = onClick) {
            Image(
                painter = painterResource(icon),
                alpha = if (enabled) 1f else 0.4f,
                contentDescription = name,
                contentScale = ContentScale.Fit,
                modifier = Modifier.size(32.dp),
            )
        }
        Text(
            text = name,
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}
