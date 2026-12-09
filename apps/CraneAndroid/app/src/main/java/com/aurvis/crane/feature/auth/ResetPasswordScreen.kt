package com.aurvis.crane.feature.auth

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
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

/**
 * 找回密码：邮箱收 6 位验证码 → 验证码 + 新密码。
 * 验证码只存哈希、10 分钟有效，60 秒冷却由服务端裁决，本地只做倒计时展示。
 */
@Composable
fun ResetPasswordScreen(
    repository: AuthRepository,
    onBack: () -> Unit,
    onOpenLogin: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: ResetPasswordViewModel = viewModel(
        factory = viewModelFactory { initializer { ResetPasswordViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    var email by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var confirm by remember { mutableStateOf("") }
    val keyboard = LocalSoftwareKeyboardController.current

    AuthScaffold(
        title = stringResource(
            if (state.step == ResetStep.Done) R.string.auth_reset_done_title else R.string.auth_reset_title,
        ),
        subtitle = stringResource(
            if (state.step == ResetStep.Done) R.string.auth_reset_done_body else R.string.auth_reset_subtitle,
        ),
        onBack = onBack,
        modifier = modifier,
    ) {
        when (state.step) {
            ResetStep.Email -> {
                CraneCard {
                    AuthField(
                        value = email,
                        onValueChange = { email = it },
                        label = stringResource(R.string.auth_email_label),
                        keyboardType = KeyboardType.Email,
                        imeAction = ImeAction.Done,
                    )
                    if (state.error != null) {
                        Spacer(Modifier.height(12.dp))
                        AuthErrorBanner(state.error)
                    }
                    Spacer(Modifier.height(4.dp))
                    PrimaryButton(
                        text = stringResource(R.string.auth_send_code),
                        onClick = {
                            keyboard?.hide()
                            viewModel.requestCode(email)
                        },
                        modifier = Modifier.padding(top = 14.dp),
                        loading = state.sending,
                    )
                }
                AuthSwitchLine(
                    text = stringResource(R.string.auth_reset_has_account),
                    action = stringResource(R.string.auth_go_login),
                    onClick = onOpenLogin,
                )
            }

            ResetStep.Code -> {
                CraneCard {
                    Text(
                        text = state.email,
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Spacer(Modifier.height(12.dp))
                    AuthField(
                        value = code,
                        onValueChange = { input -> code = input.filter { it.isDigit() }.take(6) },
                        label = stringResource(R.string.auth_code_label),
                        keyboardType = KeyboardType.NumberPassword,
                        hint = stringResource(R.string.auth_code_hint),
                    )
                    val debugCode = state.debugCode
                    if (debugCode != null) {
                        Spacer(Modifier.height(6.dp))
                        AuthNoticeBanner(stringResource(R.string.auth_debug_code, debugCode))
                    }
                    Spacer(Modifier.height(12.dp))
                    AuthField(
                        value = password,
                        onValueChange = { password = it },
                        label = stringResource(R.string.auth_new_password),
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

                    if (state.notice != null) {
                        Spacer(Modifier.height(12.dp))
                        AuthNoticeBanner(state.notice)
                    }
                    if (state.error != null) {
                        Spacer(Modifier.height(12.dp))
                        AuthErrorBanner(state.error)
                    }

                    PrimaryButton(
                        text = stringResource(R.string.auth_reset_action),
                        onClick = {
                            keyboard?.hide()
                            viewModel.reset(code, password, confirm)
                        },
                        modifier = Modifier.padding(top = 14.dp),
                        loading = state.submitting,
                    )

                    OutlinedButton(
                        onClick = { viewModel.editEmail() },
                        modifier = Modifier.fillMaxWidth().padding(top = 10.dp),
                    ) {
                        Text(stringResource(R.string.auth_change_email))
                    }
                }
            }

            ResetStep.Done -> {
                CraneCard {
                    AuthNoticeBanner(stringResource(R.string.auth_reset_done_notice))
                    PrimaryButton(
                        text = stringResource(R.string.auth_go_login),
                        onClick = onOpenLogin,
                        modifier = Modifier.padding(top = 16.dp),
                    )
                }
            }
        }
    }
}
