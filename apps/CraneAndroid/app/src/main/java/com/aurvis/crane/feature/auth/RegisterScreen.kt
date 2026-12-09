package com.aurvis.crane.feature.auth

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Checkbox
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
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
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.PrimaryButton
import com.aurvis.crane.core.design.SecondaryButton

/**
 * 注册页：用户名 + 邮箱 + 邮箱验证码 + 密码，必须勾选协议（后端 `agree` 校验）。
 * 注册成功即登录，切成成功面板，点「开始使用」回到调用方。
 */
@Composable
fun RegisterScreen(
    repository: AuthRepository,
    onBack: () -> Unit,
    onOpenLogin: () -> Unit,
    onDone: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: RegisterViewModel = viewModel(
        factory = viewModelFactory { initializer { RegisterViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    var username by remember { mutableStateOf("") }
    var email by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var confirm by remember { mutableStateOf("") }
    var agreed by remember { mutableStateOf(false) }
    val keyboard = LocalSoftwareKeyboardController.current

    LaunchedEffect(state.debugCode) {
        state.debugCode?.let { code = it }
    }

    AuthScaffold(
        title = stringResource(
            if (state.registered) R.string.auth_register_done_title else R.string.auth_register_title,
        ),
        subtitle = stringResource(
            if (state.registered) R.string.auth_register_done_body else R.string.auth_register_subtitle,
        ),
        onBack = onBack,
        modifier = modifier,
    ) {
        if (state.registered) {
            CraneCard {
                Text(
                    text = stringResource(R.string.auth_register_done_account, state.username),
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurface,
                )
                Spacer(Modifier.height(6.dp))
                Text(
                    text = stringResource(R.string.auth_register_done_hint),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                PrimaryButton(
                    text = stringResource(R.string.auth_start),
                    onClick = onDone,
                    modifier = Modifier.padding(top = 16.dp),
                )
            }
            return@AuthScaffold
        }

        CraneCard {
            AuthField(
                value = username,
                onValueChange = { username = it },
                label = stringResource(R.string.auth_username_label),
                hint = stringResource(R.string.auth_username_hint),
            )
            Spacer(Modifier.height(12.dp))
            AuthField(
                value = email,
                onValueChange = { email = it },
                label = stringResource(R.string.auth_email_label),
                keyboardType = KeyboardType.Email,
            )
            Spacer(Modifier.height(12.dp))
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                AuthField(
                    value = code,
                    onValueChange = { input -> code = input.filter { it.isDigit() }.take(6) },
                    label = stringResource(R.string.auth_register_code_label),
                    keyboardType = KeyboardType.Number,
                    modifier = Modifier.weight(1f),
                )
                SecondaryButton(
                    text = when {
                        state.cooldown > 0 -> stringResource(R.string.auth_register_code_resend, state.cooldown)
                        state.sendingCode -> stringResource(R.string.auth_register_code_sending)
                        else -> stringResource(R.string.auth_register_code_send)
                    },
                    onClick = {
                        keyboard?.hide()
                        viewModel.sendCode(email)
                    },
                    enabled = state.cooldown == 0 && !state.sendingCode,
                )
            }
            Spacer(Modifier.height(12.dp))
            AuthField(
                value = password,
                onValueChange = { password = it },
                label = stringResource(R.string.auth_password_label),
                isPassword = true,
                hint = stringResource(R.string.auth_password_hint),
            )
            Spacer(Modifier.height(12.dp))
            AuthField(
                value = confirm,
                onValueChange = { confirm = it },
                label = stringResource(R.string.auth_confirm_password),
                isPassword = true,
                imeAction = ImeAction.Done,
            )

            AuthAgreementRow(
                checked = agreed,
                onCheckedChange = { agreed = it },
                modifier = Modifier.padding(top = 8.dp),
            )

            if (state.notice != null && state.error == null) {
                Spacer(Modifier.height(8.dp))
                AuthNoticeBanner(state.notice)
            }

            if (state.error != null) {
                Spacer(Modifier.height(8.dp))
                AuthErrorBanner(state.error)
            }

            PrimaryButton(
                text = stringResource(R.string.auth_register_action),
                onClick = {
                    keyboard?.hide()
                    viewModel.submit(username, email, code, password, confirm, agreed)
                },
                modifier = Modifier.padding(top = 10.dp),
                loading = state.submitting,
            )
        }

        AuthSwitchLine(
            text = stringResource(R.string.auth_register_has_account),
            action = stringResource(R.string.auth_go_login),
            onClick = onOpenLogin,
        )
    }
}
