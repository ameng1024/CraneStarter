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
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R

/**
 * 手机号注册：`POST /api/v1/auth/phone/code`（scene=register）发码后
 * `POST /api/v1/auth/phone/register`，注册即登录。
 * 这一步不设密码，要用密码登录得先走一次重置密码。
 */
@Composable
fun RegisterScreen(
    repository: AuthRepository,
    onBack: () -> Unit,
    onSignedIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: RegisterViewModel = viewModel(
        factory = viewModelFactory { initializer { RegisterViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val keyboard = LocalSoftwareKeyboardController.current
    val phone = rememberTextFieldState()
    val code = rememberTextFieldState()
    val nickname = rememberTextFieldState()
    val phoneText = phone.text.toString()
    val codeText = code.text.toString()
    val phoneValid = AuthValidation.phoneIssue(phoneText) == null
    val codeValid = AuthValidation.codeIssue(codeText) == null

    LaunchedEffect(state.done) {
        if (state.done) onSignedIn()
    }
    LaunchedEffect(phoneText, codeText, nickname.text.toString()) {
        viewModel.clearError()
    }

    val agreementPrefix = stringResource(R.string.auth_agreement_register_prefix)
    val codeActionText = when {
        state.cooldown > 0 -> stringResource(R.string.auth_code_resend, state.cooldown)
        state.sendingCode -> stringResource(R.string.auth_code_sending)
        else -> stringResource(R.string.auth_get_code)
    }

    AuthPage(
        title = stringResource(R.string.auth_welcome_register, stringResource(R.string.app_name)),
        onBack = onBack,
        modifier = modifier,
        withFadeIn = true,
    ) {
        PhoneField(
            state = phone,
            placeholder = stringResource(R.string.auth_phone_hint),
        )
        Spacer(modifier = Modifier.height(30.dp))
        CodeField(
            state = code,
            actionText = codeActionText,
            actionEnabled = phoneValid && state.cooldown == 0 && !state.sendingCode,
            onAction = { viewModel.sendCode(phoneText) },
            placeholder = stringResource(R.string.auth_code_label),
            imeAction = ImeAction.Next,
        )
        Spacer(modifier = Modifier.height(30.dp))
        PlainField(
            state = nickname,
            placeholder = stringResource(R.string.auth_nickname_hint),
            maxLength = NICKNAME_MAX_LENGTH,
        )
        AuthFormNotice(state)
        AuthAgreement(prefix = agreementPrefix)
        Spacer(modifier = Modifier.height(32.dp))
        AuthButton(
            text = stringResource(R.string.auth_register_button),
            onClick = {
                keyboard?.hide()
                viewModel.register(phoneText, codeText, nickname.text.toString())
            },
            enabled = phoneValid && codeValid,
            loading = state.submitting,
        )
        AuthTextLinks(
            message = stringResource(R.string.auth_register_has_account),
            action = stringResource(R.string.auth_go_login),
            onAction = onBack,
        )
    }
}

/** 昵称长度上限，与后端 `nickname` 的 binding 一致。 */
private const val NICKNAME_MAX_LENGTH = 24
