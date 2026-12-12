package com.aurvis.crane.feature.profile

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.material3.Button
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.CraneTextField
import com.aurvis.crane.core.design.ErrorState
import com.aurvis.crane.core.design.ListRow
import com.aurvis.crane.core.design.ListRowDivider
import com.aurvis.crane.core.design.LoadingState
import com.aurvis.crane.core.design.PageTopBar

@Composable
fun EditProfileScreen(onOpenSecurity: () -> Unit, viewModel: ProfileAccountViewModel, onBack: () -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    LaunchedEffect(viewModel) { viewModel.loadDetails() }

    val profile = state.profile
    val security = state.security
    val detailsError = state.detailsError
    val saveError = state.saveError
    Column(Modifier.fillMaxSize()) {
        PageTopBar(title = stringResource(R.string.profile_edit_title), onBack = onBack)
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = CraneSpacing.screen)
                .padding(top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
        ) {
            when {
                profile != null -> {
                    CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                        ProfileDetailRow(stringResource(R.string.account_username), profile.username.ifBlank { "—" })
                        ListRowDivider()
                        ProfileDetailRow(
                            title = stringResource(R.string.account_nickname),
                            value = profile.nickname.ifBlank { "—" },
                            onClick = { viewModel.editNickname(profile.nickname) },
                        )
                        ListRowDivider()
                        ProfileDetailRow(
                            stringResource(R.string.account_phone),
                            (security?.phone ?: profile.phone).ifBlank { stringResource(R.string.account_bind_phone) },
                            onClick = onOpenSecurity.takeIf { (security?.phone ?: profile.phone).isBlank() },
                        )
                        ListRowDivider()
                        ProfileDetailRow(
                            stringResource(R.string.account_security_email),
                            (security?.email ?: profile.email).ifBlank { stringResource(R.string.account_bind_email) },
                            onClick = onOpenSecurity.takeIf { (security?.email ?: profile.email).isBlank() },
                        )
                        ListRowDivider()
                        ProfileDetailRow(
                            stringResource(R.string.account_last_login),
                            (security?.lastLoginAt ?: profile.lastLoginAt)
                                .take(19).replace('T', ' ').ifBlank { "—" },
                        )
                    }
                    if (detailsError != null) {
                        ErrorState(message = detailsError, onRetry = viewModel::loadDetails)
                    }
                }
                detailsError != null -> ErrorState(message = detailsError, onRetry = viewModel::loadDetails)
                else -> LoadingState()
            }
        }
    }

    if (profile != null && state.nicknameDraft != null) {
        NicknameSheet(
            value = state.nicknameDraft ?: profile.nickname,
            currentNickname = profile.nickname,
            saving = state.saving || state.loading,
            error = saveError,
            onValueChange = viewModel::editNickname,
            onSave = viewModel::saveNickname,
            onDismiss = { viewModel.editNickname(null) },
        )
    }
}

@Composable
private fun ProfileDetailRow(title: String, value: String, onClick: (() -> Unit)? = null) {
    ListRow(
        title = title,
        trailing = {
            Text(
                text = value,
                modifier = Modifier.widthIn(max = 168.dp).padding(end = if (onClick != null) 4.dp else 0.dp),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                maxLines = if (onClick != null) 1 else 2,
                textAlign = TextAlign.End,
                overflow = TextOverflow.Ellipsis,
            )
        },
        onClick = onClick,
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun NicknameSheet(
    value: String,
    currentNickname: String,
    saving: Boolean,
    error: String?,
    onValueChange: (String) -> Unit,
    onSave: () -> Unit,
    onDismiss: () -> Unit,
) {
    val invalid = value.trim() != currentNickname && !value.isValidNickname()
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
        containerColor = MaterialTheme.colorScheme.background,
    ) {
        Column(
            modifier = Modifier.padding(horizontal = CraneSpacing.screen).padding(bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Text(
                text = stringResource(R.string.profile_edit_nickname),
                modifier = Modifier.fillMaxWidth(),
                style = MaterialTheme.typography.titleMedium,
                textAlign = TextAlign.Center,
            )
            CraneTextField(
                value = value,
                onValueChange = onValueChange,
                singleLine = true,
                isError = invalid,
                supportingText = if (invalid) stringResource(R.string.profile_edit_invalid_nickname) else null,
            )
            if (saving) {
                Text(stringResource(R.string.profile_edit_saving), style = MaterialTheme.typography.labelMedium)
            }
            if (error != null) {
                Text(error, color = MaterialTheme.colorScheme.error)
            }
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                TextButton(onClick = onDismiss, enabled = !saving) { Text(stringResource(R.string.action_cancel)) }
                Button(
                    onClick = onSave,
                    enabled = !saving && !invalid && value.trim() != currentNickname,
                ) { Text(stringResource(R.string.profile_save)) }
            }
        }
    }
}
