package com.aurvis.crane.feature.auth

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R

/**
 * 账号密码登录：用户名、邮箱或手机号加密码，走 `POST /api/v1/auth/login`（audience=web）。
 * 手机号注册的账号默认没有密码，要先走一次重置密码设置后才能用这里登录。
 */
@Composable
fun AccountLoginScreen(
    repository: AuthRepository,
    onBack: () -> Unit,
    onOpenRegister: () -> Unit,
    onOpenReset: () -> Unit,
    onSignedIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: AccountLoginViewModel = viewModel(
        factory = viewModelFactory { initializer { AccountLoginViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val keyboard = LocalSoftwareKeyboardController.current
    val account = rememberTextFieldState()
    val password = rememberTextFieldState()
    val accountText = account.text.toString()
    val passwordText = password.text.toString()

    LaunchedEffect(state.done) {
        if (state.done) onSignedIn()
    }
    // 改了输入就把上一次的报错清掉
    LaunchedEffect(accountText, passwordText) {
        viewModel.clearError()
    }

    val agreementPrefix = stringResource(R.string.auth_agreement_login_prefix)

    AuthPage(
        title = stringResource(R.string.auth_welcome_login, stringResource(R.string.app_name)),
        onBack = onBack,
        modifier = modifier,
    ) {
        UnderlineField(
            state = account,
            placeholder = stringResource(R.string.auth_login_account_hint),
            keyboardType = KeyboardType.Email,
        )
        Spacer(modifier = Modifier.height(42.dp))
        PasswordField(
            state = password,
            placeholder = stringResource(R.string.auth_password_hint),
        )
        AuthFormNotice(state)
        AuthAgreement(prefix = agreementPrefix)
        Spacer(modifier = Modifier.height(32.dp))
        AuthButton(
            text = stringResource(R.string.auth_login_action),
            onClick = {
                keyboard?.hide()
                viewModel.login(accountText, passwordText)
            },
            enabled = accountText.isNotBlank() && passwordText.isNotEmpty(),
            loading = state.submitting,
        )
        AuthTextLinks(
            message = stringResource(R.string.auth_go_register),
            onMessage = onOpenRegister,
            action = stringResource(R.string.auth_forgot_password),
            onAction = onOpenReset,
        )
    }
}
