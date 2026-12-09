package com.aurvis.crane.feature.auth

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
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
 * 登录页：账号或邮箱 + 密码，走 `POST /api/v1/auth/login`（audience=web）。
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
    var account by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    val keyboard = LocalSoftwareKeyboardController.current

    LaunchedEffect(state.signedIn) {
        if (state.signedIn) onSignedIn()
    }

    AuthScaffold(
        title = stringResource(R.string.auth_login_title),
        subtitle = stringResource(R.string.auth_login_subtitle),
        onBack = onBack,
        modifier = modifier,
    ) {
        CraneCard {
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

            if (state.error != null) {
                Spacer(Modifier.height(12.dp))
                AuthErrorBanner(state.error)
            }

            Spacer(Modifier.height(14.dp))
            PrimaryButton(
                text = stringResource(R.string.auth_login_action),
                onClick = {
                    keyboard?.hide()
                    viewModel.submit(account, password)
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

        AuthAgreement()

        Text(
            text = stringResource(R.string.auth_login_sync_hint),
            style = MaterialTheme.typography.labelSmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.8f),
        )
    }
}
