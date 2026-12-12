package com.aurvis.crane.feature.auth

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import kotlinx.coroutines.delay

/**
 * 重置密码：账号可以是手机号或邮箱，验证码场景都是 reset。
 * 手机号走 `POST /api/v1/auth/phone/password/reset`，邮箱走 `POST /api/v1/auth/password/reset`。
 * 手机号注册的账号默认没有密码，也是在这里第一次设置密码。
 * 成功后服务端会让旧的登录态全部失效，回到登录页用新密码登录。
 */
@Composable
fun ResetPasswordScreen(
    repository: AuthRepository,
    onBack: () -> Unit,
    onDone: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: ResetPasswordViewModel = viewModel(
        factory = viewModelFactory { initializer { ResetPasswordViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val keyboard = LocalSoftwareKeyboardController.current
    val identity = rememberTextFieldState()
    val code = rememberTextFieldState()
    val newPassword = rememberTextFieldState()
    val confirmPassword = rememberTextFieldState()
    val identityText = identity.text.toString()
    val codeText = code.text.toString()
    val passwordText = newPassword.text.toString()
    val confirmText = confirmPassword.text.toString()

    val identityValid = AuthValidation.identityIssue(identityText) == null
    val codeValid = AuthValidation.codeIssue(codeText) == null
    val passwordValid = AuthValidation.passwordIssue(passwordText) == null
    // 确认框还没填时不报不一致，填了才比对
    val mismatch = AuthValidation.confirmIssue(passwordText, confirmText)
    val canSubmit = identityValid && codeValid && passwordValid && confirmText.isNotEmpty() && mismatch == null

    val resetDoneNotice = stringResource(R.string.auth_reset_done_notice)
    LaunchedEffect(state.done) {
        // 停一下让用户看到成功的提示，再退回登录页
        if (state.done) {
            delay(1500)
            onDone()
        }
    }
    LaunchedEffect(identityText, codeText, passwordText, confirmText) {
        viewModel.clearError()
    }

    val codeActionText = when {
        state.cooldown > 0 -> stringResource(R.string.auth_code_resend, state.cooldown)
        state.sendingCode -> stringResource(R.string.auth_code_sending)
        else -> stringResource(R.string.auth_get_code)
    }

    AuthPage(
        title = stringResource(R.string.auth_reset_title),
        onBack = onBack,
        modifier = modifier,
        withFadeIn = true,
    ) {
        UnderlineField(
            state = identity,
            placeholder = stringResource(R.string.auth_reset_account_hint),
            keyboardType = KeyboardType.Email,
        )
        Spacer(modifier = Modifier.height(30.dp))
        CodeField(
            state = code,
            actionText = codeActionText,
            actionEnabled = identityValid && state.cooldown == 0 && !state.sendingCode,
            onAction = { viewModel.sendCode(identityText) },
            placeholder = stringResource(R.string.auth_code_label),
            imeAction = ImeAction.Next,
        )
        Spacer(modifier = Modifier.height(30.dp))
        PasswordField(
            state = newPassword,
            placeholder = stringResource(R.string.auth_set_new_password),
            imeAction = ImeAction.Next,
        )
        Spacer(modifier = Modifier.height(30.dp))
        PasswordField(
            state = confirmPassword,
            placeholder = stringResource(R.string.auth_confirm_new_password),
        )
        Text(
            text = stringResource(R.string.auth_reset_tip),
            modifier = Modifier.padding(top = 12.dp),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        if (mismatch != null) {
            AuthErrorText(mismatch, modifier = Modifier.padding(top = 8.dp))
        }
        AuthFormNotice(
            state = state,
            notice = if (state.done) resetDoneNotice else null,
        )
        AuthButton(
            text = stringResource(R.string.auth_reset_action),
            onClick = {
                keyboard?.hide()
                viewModel.reset(identityText, codeText, passwordText, confirmText)
            },
            enabled = canSubmit && !state.done,
            loading = state.submitting,
        )
    }
}
