package com.aurvis.crane.feature.auth

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.MutableState
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R

/** 渠道在界面上显示的名字。 */
@Composable
internal fun ThirdPartyProvider.label(): String = stringResource(
    when (this) {
        ThirdPartyProvider.WeChat -> R.string.auth_third_party_wechat
        ThirdPartyProvider.QQ -> R.string.auth_third_party_qq
    },
)

/**
 * 第三方登录第一次使用：用短信验证码把微信 / QQ 的身份绑到一个手机号上，绑定即登录。
 * 发码 `POST /api/v1/auth/oauth/phone/code`，绑定 `POST /api/v1/auth/oauth/bind`，
 * 两步都带上登录时拿到的 ticket。
 */
@Composable
fun OAuthBindPhoneScreen(
    consent: MutableState<Boolean>,
    repository: AuthRepository,
    thirdPartyLogin: ThirdPartyLogin,
    onBack: () -> Unit,
    onSignedIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: OAuthBindViewModel = viewModel(
        factory = viewModelFactory { initializer { OAuthBindViewModel(repository, thirdPartyLogin.pendingBind) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val bind = viewModel.bindInfo
    val keyboard = LocalSoftwareKeyboardController.current
    val phone = rememberTextFieldState()
    val code = rememberTextFieldState()
    val phoneText = phone.text.toString()
    val codeText = code.text.toString()
    val phoneValid = AuthValidation.phoneIssue(phoneText) == null
    val codeValid = AuthValidation.codeIssue(codeText) == null

    LaunchedEffect(state.done) {
        if (state.done) onSignedIn()
    }
    LaunchedEffect(phoneText, codeText) {
        viewModel.clearError()
    }

    val codeActionText = when {
        state.cooldown > 0 -> stringResource(R.string.auth_code_resend, state.cooldown)
        state.sendingCode -> stringResource(R.string.auth_code_sending)
        else -> stringResource(R.string.auth_get_code)
    }

    AuthPage(
        title = stringResource(R.string.auth_oauth_bind_title),
        onBack = onBack,
        modifier = modifier,
        withFadeIn = true,
    ) {
        if (bind == null) {
            // 进页面时授权已经过期，或者进程被回收过：这张 ticket 用不了了，回去重新授权
            AuthNoticeBanner(stringResource(R.string.auth_oauth_expired))
            Spacer(modifier = Modifier.height(32.dp))
            AuthButton(text = stringResource(R.string.auth_oauth_back_to_login), onClick = onBack)
        } else {
            if (bind.nickname.isNotBlank()) {
                Text(
                    text = stringResource(R.string.auth_oauth_bind_greeting, bind.nickname),
                    style = MaterialTheme.typography.titleMedium,
                    color = MaterialTheme.colorScheme.onSurface,
                )
                Spacer(modifier = Modifier.height(6.dp))
            }
            Text(
                text = stringResource(R.string.auth_oauth_bind_tip, bind.provider.label()),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.fillMaxWidth(),
            )
            Spacer(modifier = Modifier.height(30.dp))
            PhoneField(
                state = phone,
                placeholder = stringResource(R.string.auth_phone_hint),
            )
            Spacer(modifier = Modifier.height(30.dp))
            CodeField(
                state = code,
                actionText = codeActionText,
                actionEnabled = consent.value && phoneValid && state.cooldown == 0 && !state.sendingCode,
                onAction = { viewModel.sendCode(phoneText) },
                placeholder = stringResource(R.string.auth_code_label),
                imeAction = ImeAction.Done,
            )
            AuthFormNotice(state)
            AuthAgreement(consent)
            Spacer(modifier = Modifier.height(32.dp))
            AuthButton(
                text = stringResource(R.string.auth_oauth_bind_button),
                onClick = {
                    keyboard?.hide()
                    viewModel.bind(phoneText, codeText)
                },
                enabled = consent.value && phoneValid && codeValid,
                loading = state.submitting,
            )
        }
    }
}
