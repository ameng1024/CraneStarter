package com.aurvis.crane.feature.auth

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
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

/** 登录方式：密码（账号/邮箱）或手机号验证码。 */
private enum class LoginMode { Password, Phone }

/**
 * 登录页：密码登录走 `POST /api/v1/auth/login`（audience=web），
 * 验证码登录走 `POST /api/v1/auth/phone/code` + `/auth/phone/login`。
 * 成功后 Token 与账号摘要写进 SessionStore，页面直接返回调用方。
 */
@Composable
fun LoginScreen(
    repository: AuthRepository,
    onBack: () -> Unit,
    onOpenRegister: () -> Unit,
    onOpenReset: () -> Unit,
    onSignedIn: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: LoginViewModel = viewModel(
        factory = viewModelFactory { initializer { LoginViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    var modeIndex by remember { mutableIntStateOf(0) }
    var account by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var phone by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var agreed by remember { mutableStateOf(false) }
    var showAgreeDialog by remember { mutableStateOf(false) }
    val keyboard = LocalSoftwareKeyboardController.current
    val mode = if (modeIndex == 1) LoginMode.Phone else LoginMode.Password

    LaunchedEffect(state.signedIn) {
        if (state.signedIn) onSignedIn()
    }
    // 本地未配短信通道时后端回显 debug_code，直接填进输入框，省得手抄
    LaunchedEffect(state.debugCode) {
        state.debugCode?.let { code = it }
    }

    AuthScaffold(
        title = stringResource(R.string.auth_login_title),
        subtitle = stringResource(
            if (mode == LoginMode.Phone) R.string.auth_login_phone_subtitle else R.string.auth_login_subtitle,
        ),
        onBack = onBack,
        modifier = modifier,
    ) {
        AuthModeTabs(
            options = listOf(
                stringResource(R.string.auth_login_tab_password),
                stringResource(R.string.auth_login_tab_phone),
            ),
            selectedIndex = modeIndex,
            onSelect = { index ->
                if (index != modeIndex) {
                    modeIndex = index
                    viewModel.clearError()
                }
            },
        )

        CraneCard {
            if (mode == LoginMode.Password) {
                AuthField(
                    value = account,
                    onValueChange = { account = it },
                    label = stringResource(R.string.auth_account_label),
                    keyboardType = KeyboardType.Email,
                    hint = stringResource(R.string.auth_account_hint),
                )
                Spacer(Modifier.height(12.dp))
                AuthField(
                    value = password,
                    onValueChange = { password = it },
                    label = stringResource(R.string.auth_password_label),
                    isPassword = true,
                    imeAction = ImeAction.Done,
                )
            } else {
                AuthField(
                    value = phone,
                    onValueChange = { input -> phone = input.filter { it.isDigit() }.take(11) },
                    label = stringResource(R.string.auth_phone_label),
                    keyboardType = KeyboardType.Phone,
                    hint = stringResource(R.string.auth_phone_hint),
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
                        label = stringResource(R.string.auth_code_label),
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
                            viewModel.sendPhoneCode(phone)
                        },
                        enabled = state.cooldown == 0 && !state.sendingCode,
                    )
                }
                if (state.debugCode != null) {
                    Spacer(Modifier.height(8.dp))
                    AuthNoticeBanner(stringResource(R.string.auth_debug_code, state.debugCode.orEmpty()))
                }
            }

            if (state.error != null) {
                Spacer(Modifier.height(12.dp))
                AuthErrorBanner(state.error)
            }

            AuthAgreementRow(
                checked = agreed,
                onCheckedChange = { agreed = it },
                modifier = Modifier.padding(top = 4.dp),
            )

            Spacer(Modifier.height(10.dp))
            PrimaryButton(
                text = stringResource(R.string.auth_login_action),
                onClick = {
                    if (!agreed) {
                        showAgreeDialog = true
                    } else {
                        keyboard?.hide()
                        if (mode == LoginMode.Password) {
                            viewModel.submit(account, password)
                        } else {
                            viewModel.submitPhone(phone, code)
                        }
                    }
                },
                modifier = Modifier.height(50.dp),
                loading = state.submitting,
            )
        }

        AuthLinkRow(
            startText = stringResource(R.string.auth_forgot),
            onStart = onOpenReset,
            endText = stringResource(R.string.auth_register),
            onEnd = onOpenRegister,
        )
    }

    if (showAgreeDialog) {
        AlertDialog(
            onDismissRequest = { showAgreeDialog = false },
            title = { Text(stringResource(R.string.auth_agree_dialog_title)) },
            text = { Text(stringResource(R.string.auth_agree_dialog_body)) },
            confirmButton = {
                TextButton(
                    onClick = {
                        agreed = true
                        showAgreeDialog = false
                        keyboard?.hide()
                        if (mode == LoginMode.Password) {
                            viewModel.submit(account, password)
                        } else {
                            viewModel.submitPhone(phone, code)
                        }
                    },
                ) {
                    Text(stringResource(R.string.auth_agree_dialog_confirm))
                }
            },
            dismissButton = {
                TextButton(onClick = { showAgreeDialog = false }) {
                    Text(stringResource(R.string.action_cancel))
                }
            },
        )
    }
}
