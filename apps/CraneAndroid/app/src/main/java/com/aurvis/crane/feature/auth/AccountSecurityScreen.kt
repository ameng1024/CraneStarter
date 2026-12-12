package com.aurvis.crane.feature.auth

import android.util.Patterns
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Email
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Phone
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.res.vectorResource
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.ErrorState
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.PageTopBar
import com.aurvis.crane.core.design.ListRow
import com.aurvis.crane.core.design.ListRowDivider
import com.aurvis.crane.core.design.LoadingState
import com.aurvis.crane.core.design.SectionTitle
import com.aurvis.crane.core.design.Success
import kotlinx.coroutines.launch

/**
 * 账号安全页：账号信息（用户名、手机号、邮箱、最近登录）加两个动作，修改密码和绑定手机。
 * 数据来自 `GET /api/v1/account/overview`。
 * 改密码成功后服务端会让所有登录态失效，页面通过 [onPasswordChanged] 交回外层带回登录状态。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AccountSecurityScreen(
    loggedIn: Boolean,
    repository: AuthRepository,
    thirdPartyLogin: ThirdPartyLogin,
    onBack: () -> Unit,
    onPasswordChanged: () -> Unit,
    onAccountDeleted: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: AccountSecurityViewModel = viewModel(
        factory = viewModelFactory { initializer { AccountSecurityViewModel(repository) } },
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val snackbarHostState = remember { SnackbarHostState() }
    val boundMessage = stringResource(R.string.account_binding_success)
    val context = LocalContext.current
    val activity = LocalView.current.context.activityOrNull()
    val scope = rememberCoroutineScope()
    var authorizing by remember { mutableStateOf(false) }
    var showPasswordDialog by rememberSaveable { mutableStateOf(false) }
    var showBindDialog by rememberSaveable { mutableStateOf(false) }
    var showEmailDialog by rememberSaveable { mutableStateOf(false) }
    var showDeleteDialog by rememberSaveable { mutableStateOf(false) }

    fun authorize(provider: ThirdPartyProvider, providerName: String) {
        if (authorizing || state.submitting) return
        if (state.overview?.security?.phone.isNullOrBlank()) {
            scope.launch { snackbarHostState.showSnackbar(context.getString(R.string.account_oauth_phone_required)) }
            return
        }
        viewModel.clearError()
        authorizing = true
        scope.launch {
            try {
                val failure = thirdPartyLogin.failureOf(provider)
                val result = when {
                    failure != null -> ThirdPartyAuth.Failed(failure)
                    activity == null -> ThirdPartyAuth.Failed(ThirdPartyFailure.Failed)
                    else -> thirdPartyLogin.authorize(provider, activity)
                }
                when (result) {
                    is ThirdPartyAuth.Granted -> viewModel.bindOAuth(provider, result.credentials)
                    is ThirdPartyAuth.Failed -> {
                        val message = when (result.reason) {
                            ThirdPartyFailure.NotConfigured -> context.getString(R.string.auth_third_party_unavailable, providerName)
                            ThirdPartyFailure.NotInstalled -> context.getString(R.string.auth_third_party_not_installed, providerName)
                            ThirdPartyFailure.Failed -> context.getString(R.string.auth_third_party_failed)
                            ThirdPartyFailure.Cancelled -> null
                        }
                        if (message != null) snackbarHostState.showSnackbar(message)
                    }
                }
            } finally {
                authorizing = false
            }
        }
    }

    LaunchedEffect(state.notice) {
        when (state.notice) {
            AccountNotice.PasswordChanged -> onPasswordChanged()
            AccountNotice.Bound -> {
                showBindDialog = false
                showEmailDialog = false
                viewModel.consumeNotice()
                snackbarHostState.showSnackbar(boundMessage)
            }
            AccountNotice.Deleted -> {
                viewModel.consumeNotice()
                onAccountDeleted()
            }
            null -> Unit
        }
    }

    if (!loggedIn) {
        LaunchedEffect(state.submitting, state.notice) {
            if (!state.submitting && state.notice != AccountNotice.PasswordChanged &&
                state.notice != AccountNotice.Deleted
            ) onBack()
        }
        return
    }

    Scaffold(
        modifier = modifier.fillMaxSize(),
        containerColor = Color.Transparent,
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        topBar = {
            PageTopBar(title = stringResource(R.string.account_security_title), onBack = onBack)
        },
        snackbarHost = { SnackbarHost(snackbarHostState) },
    ) { innerPadding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = CraneSpacing.screen)
                .padding(top = 4.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
        ) {
            val overview = state.overview
            when {
                state.loading && overview == null -> LoadingState(modifier = Modifier.padding(top = 80.dp))
                overview == null -> ErrorState(
                    message = state.error ?: stringResource(R.string.auth_error_generic),
                    modifier = Modifier.padding(top = 80.dp),
                    onRetry = viewModel::load,
                )
                else -> {
                    val profile = overview.profile
                    val security = overview.security
                    val notBound = stringResource(R.string.account_not_bound)

                    Column(
                        modifier = Modifier.fillMaxWidth(),
                        verticalArrangement = Arrangement.spacedBy(10.dp),
                    ) {
                        SectionTitle(stringResource(R.string.account_section_profile))
                        CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                            AccountInfo(stringResource(R.string.account_username), profile.username.ifBlank { "—" })
                            ListRowDivider()
                            AccountInfo(stringResource(R.string.account_nickname), profile.nickname.ifBlank { "—" })
                            ListRowDivider()
                            AccountInfo(stringResource(R.string.account_phone), security.phone.ifBlank { notBound })
                            ListRowDivider()
                            AccountInfo(
                                stringResource(R.string.account_last_login),
                                // 后端给的是 RFC 3339，截到秒、把 T 换成空格就够看
                                security.lastLoginAt.take(19).replace('T', ' ').ifBlank { "—" },
                            )
                        }
                    }

                    Column(
                        modifier = Modifier.fillMaxWidth(),
                        verticalArrangement = Arrangement.spacedBy(10.dp),
                    ) {
                        SectionTitle(stringResource(R.string.account_section_security))
                        CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                            val actionsEnabled = !authorizing && !state.submitting && !state.sendingCode
                            val qqLabel = ThirdPartyProvider.QQ.label()
                            val weChatLabel = ThirdPartyProvider.WeChat.label()
                            SecurityBindingRow(
                                title = stringResource(R.string.account_bind_phone),
                                icon = Icons.Filled.Phone,
                                bound = security.phoneBound || security.phone.isNotBlank(),
                                enabled = actionsEnabled,
                                onClick = {
                                    viewModel.clearError()
                                    showBindDialog = true
                                },
                            )
                            ListRowDivider()
                            SecurityBindingRow(
                                title = stringResource(R.string.account_bind_email),
                                icon = Icons.Filled.Email,
                                bound = security.email.isNotBlank(),
                                detail = security.email.ifBlank { null },
                                enabled = actionsEnabled,
                                onClick = {
                                    viewModel.clearError()
                                    showEmailDialog = true
                                },
                            )
                            ListRowDivider()
                            SecurityBindingRow(
                                title = stringResource(R.string.account_bind_qq),
                                icon = ImageVector.vectorResource(R.drawable.ic_account_qq),
                                tint = Color(0xFF1689DB),
                                bound = overview.bindings.any { it.provider == ThirdPartyProvider.QQ.id && it.bound },
                                enabled = actionsEnabled,
                                onClick = { authorize(ThirdPartyProvider.QQ, qqLabel) },
                            )
                            ListRowDivider()
                            SecurityBindingRow(
                                title = stringResource(R.string.account_bind_wechat),
                                icon = ImageVector.vectorResource(R.drawable.ic_account_wechat),
                                tint = Success,
                                bound = overview.bindings.any { it.provider == ThirdPartyProvider.WeChat.id && it.bound },
                                enabled = actionsEnabled,
                                onClick = { authorize(ThirdPartyProvider.WeChat, weChatLabel) },
                            )
                            ListRowDivider()
                            ListRow(
                                title = stringResource(R.string.account_change_password),
                                icon = Icons.Filled.Lock,
                                iconWithBackground = true,
                                onClick = {
                                    viewModel.clearError()
                                    showPasswordDialog = true
                                }.takeIf { actionsEnabled },
                            )
                        }
                    }

                    if (!showBindDialog && !showEmailDialog && !showPasswordDialog && !showDeleteDialog) {
                        state.error?.let { AuthErrorText(it) }
                    }

                    CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                        ListRow(
                            title = stringResource(R.string.account_delete),
                            icon = Icons.Filled.Delete,
                            iconTint = MaterialTheme.colorScheme.error,
                            iconWithBackground = true,
                            onClick = {
                                viewModel.clearError()
                                showDeleteDialog = true
                            }.takeIf { !authorizing && !state.submitting },
                        )
                    }
                }
            }
        }
    }

    if (showPasswordDialog) {
        ChangePasswordDialog(
            state = state,
            onConfirm = viewModel::changePassword,
            onDismiss = {
                showPasswordDialog = false
                viewModel.clearError()
            },
        )
    }
    if (showBindDialog) {
        BindContactDialog(
            state = state,
            email = false,
            onSendCode = viewModel::sendBindCode,
            onBind = viewModel::bindPhone,
            onDismiss = {
                showBindDialog = false
                viewModel.clearError()
            },
        )
    }
    if (showEmailDialog) {
        BindContactDialog(
            state = state,
            email = true,
            onSendCode = viewModel::sendBindEmailCode,
            onBind = viewModel::bindEmail,
            onDismiss = {
                showEmailDialog = false
                viewModel.clearError()
            },
        )
    }
    if (showDeleteDialog) {
        DeleteAccountDialog(
            username = state.overview?.profile?.username.orEmpty(),
            state = state,
            onConfirm = viewModel::deleteAccount,
            onDismiss = {
                showDeleteDialog = false
                viewModel.clearError()
            },
        )
    }
}

@Composable
private fun SecurityBindingRow(
    title: String,
    icon: ImageVector,
    bound: Boolean,
    enabled: Boolean,
    detail: String? = null,
    tint: Color = MaterialTheme.colorScheme.secondary,
    onClick: () -> Unit,
) {
    ListRow(
        title = title,
        icon = icon,
        iconTint = tint,
        iconWithBackground = true,
        description = detail,
        trailingText = stringResource(if (bound) R.string.account_bound else R.string.account_not_bound),
        onClick = onClick.takeIf { enabled && !bound },
    )
}

@Composable
private fun AccountInfo(label: String, value: String) {
    InfoRow(
        label = label,
        value = value,
        modifier = Modifier.padding(horizontal = CraneSpacing.card, vertical = 14.dp),
        labelStyle = MaterialTheme.typography.bodyLarge,
    )
}

/**
 * 表单弹窗：标题、下面一列输入框和报错、右下角取消和确定。
 * 提交中禁掉确定，避免重复发请求。
 */
@Composable
private fun AuthFormDialog(
    title: String,
    confirmText: String,
    confirmEnabled: Boolean,
    confirming: Boolean,
    error: String?,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    destructive: Boolean = false,
    content: @Composable () -> Unit,
) {
    AlertDialog(
        onDismissRequest = {
            if (!confirming) onDismiss()
        },
        title = { Text(title) },
        text = {
            Column {
                content()
                if (error != null) {
                    AuthErrorText(error, modifier = Modifier.padding(top = 12.dp))
                }
            }
        },
        confirmButton = {
            TextButton(onClick = onConfirm, enabled = confirmEnabled && !confirming) {
                if (confirming) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(16.dp),
                        strokeWidth = 2.dp,
                        color = MaterialTheme.colorScheme.primary,
                    )
                    Spacer(modifier = Modifier.width(8.dp))
                }
                Text(
                    confirmText,
                    color = if (destructive && confirmEnabled && !confirming) {
                        MaterialTheme.colorScheme.error
                    } else {
                        Color.Unspecified
                    },
                )
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss, enabled = !confirming) {
                Text(stringResource(R.string.action_cancel))
            }
        },
    )
}

@Composable
private fun ChangePasswordDialog(
    state: AccountSecurityUiState,
    onConfirm: (oldPassword: String, newPassword: String, confirmPassword: String) -> Unit,
    onDismiss: () -> Unit,
) {
    val oldPassword = rememberTextFieldState()
    val newPassword = rememberTextFieldState()
    val confirmPassword = rememberTextFieldState()
    val oldText = oldPassword.text.toString()
    val newText = newPassword.text.toString()
    val confirmText = confirmPassword.text.toString()

    AuthFormDialog(
        title = stringResource(R.string.account_change_password),
        confirmText = stringResource(R.string.action_confirm),
        confirmEnabled = oldText.isNotEmpty()
            && AuthValidation.passwordIssue(newText) == null
            && confirmText.isNotEmpty()
            && newText == confirmText,
        confirming = state.submitting,
        error = state.error,
        onConfirm = { onConfirm(oldText, newText, confirmText) },
        onDismiss = onDismiss,
    ) {
        PasswordField(
            state = oldPassword,
            placeholder = stringResource(R.string.account_current_password),
            imeAction = ImeAction.Next,
        )
        Spacer(modifier = Modifier.height(12.dp))
        PasswordField(
            state = newPassword,
            placeholder = stringResource(R.string.auth_set_new_password),
            imeAction = ImeAction.Next,
        )
        Spacer(modifier = Modifier.height(12.dp))
        PasswordField(
            state = confirmPassword,
            placeholder = stringResource(R.string.auth_confirm_new_password),
        )
    }
}

@Composable
private fun BindContactDialog(
    state: AccountSecurityUiState,
    email: Boolean,
    onSendCode: (String) -> Unit,
    onBind: (phone: String, code: String) -> Unit,
    onDismiss: () -> Unit,
) {
    val phone = rememberTextFieldState()
    val code = rememberTextFieldState()
    val phoneText = phone.text.toString()
    val codeText = code.text.toString()
    val contactValid = if (email) {
        Patterns.EMAIL_ADDRESS.matcher(phoneText.trim()).matches()
    } else {
        AuthValidation.phoneIssue(phoneText) == null
    }
    val codeActionText = when {
        state.cooldown > 0 -> stringResource(R.string.auth_code_resend, state.cooldown)
        state.sendingCode -> stringResource(R.string.auth_code_sending)
        else -> stringResource(R.string.auth_get_code)
    }

    AuthFormDialog(
        title = stringResource(if (email) R.string.account_bind_email else R.string.account_bind_phone),
        confirmText = stringResource(R.string.action_confirm),
        confirmEnabled = contactValid && AuthValidation.codeIssue(codeText) == null,
        confirming = state.submitting,
        error = state.error,
        onConfirm = { onBind(phoneText, codeText) },
        onDismiss = onDismiss,
    ) {
        if (email) {
            PlainField(
                state = phone,
                placeholder = stringResource(R.string.account_email_hint),
                maxLength = 100,
                keyboardType = KeyboardType.Email,
                imeAction = ImeAction.Next,
            )
        } else {
            PhoneField(
                state = phone,
                placeholder = stringResource(R.string.auth_phone_hint),
                imeAction = ImeAction.Next,
            )
        }
        Spacer(modifier = Modifier.height(12.dp))
        CodeField(
            state = code,
            actionText = codeActionText,
            actionEnabled = contactValid && state.cooldown == 0 && !state.sendingCode,
            onAction = { onSendCode(phoneText) },
            placeholder = stringResource(R.string.auth_code_label),
        )
        val debugCode = state.debugCode
        if (debugCode != null) {
            AuthNoticeBanner(
                message = stringResource(R.string.auth_debug_code, debugCode),
                modifier = Modifier.padding(top = 12.dp),
            )
        }
    }
}


@Composable
private fun DeleteAccountDialog(
    username: String,
    state: AccountSecurityUiState,
    onConfirm: (String, String) -> Unit,
    onDismiss: () -> Unit,
) {
    val name = rememberTextFieldState()
    val password = remember { TextFieldState() }
    val nameText = name.text.toString()
    val passwordText = password.text.toString()
    AuthFormDialog(
        title = stringResource(R.string.account_delete),
        confirmText = stringResource(R.string.account_delete),
        confirmEnabled = username.isNotEmpty() && nameText == username && passwordText.isNotEmpty(),
        confirming = state.submitting,
        error = state.error,
        onConfirm = { onConfirm(nameText, passwordText) },
        onDismiss = onDismiss,
        destructive = true,
    ) {
        Text(stringResource(R.string.account_delete_warning, username))
        Spacer(modifier = Modifier.height(12.dp))
        PlainField(
            state = name,
            placeholder = stringResource(R.string.account_delete_confirm_name),
            maxLength = 50,
            imeAction = ImeAction.Next,
        )
        Spacer(modifier = Modifier.height(12.dp))
        PasswordField(state = password, placeholder = stringResource(R.string.account_current_password))
    }
}
