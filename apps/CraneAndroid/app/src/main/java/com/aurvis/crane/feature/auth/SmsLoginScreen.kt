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
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R

/**
 * 手机号验证码登录：先 `POST /api/v1/auth/phone/code`（scene=login）发码，
 * 再 `POST /api/v1/auth/phone/login`。本地没配短信通道时后端会在 debug_code 里回验证码，页面直接回显。
 */
@Composable
fun SmsLoginScreen(
    repository: AuthRepository,
    onBack: () -> Unit,
    onOpenRegister: () -> Unit,
    onOpenReset: () -> Unit,
    onSignedIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: SmsLoginViewModel = viewModel(
        factory = viewModelFactory { initializer { SmsLoginViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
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

    val agreementPrefix = stringResource(R.string.auth_agreement_login_prefix)
    val codeActionText = when {
        state.cooldown > 0 -> stringResource(R.string.auth_code_resend, state.cooldown)
        state.sendingCode -> stringResource(R.string.auth_code_sending)
        else -> stringResource(R.string.auth_get_code)
    }

    AuthPage(
        title = stringResource(R.string.auth_welcome_login, stringResource(R.string.app_name)),
        onBack = onBack,
        modifier = modifier,
    ) {
        PhoneField(
            state = phone,
            placeholder = stringResource(R.string.auth_phone_hint),
        )
        Spacer(modifier = Modifier.height(42.dp))
        CodeField(
            state = code,
            actionText = codeActionText,
            actionEnabled = phoneValid && state.cooldown == 0 && !state.sendingCode,
            onAction = { viewModel.sendCode(phoneText) },
            placeholder = stringResource(R.string.auth_code_label),
        )
        AuthFormNotice(state)
        AuthAgreement(prefix = agreementPrefix)
        Spacer(modifier = Modifier.height(32.dp))
        AuthButton(
            text = stringResource(R.string.auth_login_action),
            onClick = {
                keyboard?.hide()
                viewModel.login(phoneText, codeText)
            },
            enabled = phoneValid && codeValid,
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
