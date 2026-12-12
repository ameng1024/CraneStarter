package com.aurvis.crane.feature.profile

import android.icu.text.BreakIterator
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.heightIn
import androidx.compose.material3.SnackbarDuration
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.SnackbarResult
import androidx.compose.ui.graphics.luminance
import androidx.compose.foundation.Image
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.Email
import androidx.compose.material.icons.automirrored.filled.ExitToApp
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Badge
import androidx.compose.material3.BadgedBox
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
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
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.res.vectorResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.repeatOnLifecycle
import com.aurvis.crane.R
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.SectionTitle
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.StatusPill
import com.aurvis.crane.core.design.Success
import com.aurvis.crane.core.design.Warning
import com.aurvis.crane.core.network.ApiError
import com.aurvis.crane.core.storage.AuthProfile
import com.aurvis.crane.feature.auth.AccountProfile
import com.aurvis.crane.feature.messages.MessageRepository

/**
 * 我的：账号、服务入口与版本信息。
 * 未登录点账号卡去登录；登录后展示服务端返回的资料（昵称、邮箱、角色），退出要二次确认。
 * 合规文件统一收在「关于我们」里，这里不再重复列出。
 */
@Composable
fun ProfileScreen(
    loggedIn: Boolean,
    sessionProfile: AuthProfile?,
    viewModel: ProfileAccountViewModel,
    messages: MessageRepository,
    snackbarHostState: SnackbarHostState,
    versionName: String,
    onSignIn: () -> Unit,
    signingOut: Boolean,
    onSignOut: () -> Unit,
    onEditProfile: () -> Unit,
    onOpenMessages: () -> Unit,
    onOpenSettings: () -> Unit,
    onOpenHelp: () -> Unit,
    onOpenFeedback: () -> Unit,
    onOpenAbout: () -> Unit,
    modifier: Modifier = Modifier,
) {
    var confirmSignOut by remember(viewModel) { mutableStateOf(false) }
    val state by viewModel.state.collectAsStateWithLifecycle()
    val lifecycleOwner = LocalLifecycleOwner.current
    var unread by remember(viewModel) { mutableIntStateOf(0) }

    var badgeFailed by remember(viewModel) { mutableStateOf(false) }
    var badgeAttempt by remember(viewModel) { mutableIntStateOf(0) }
    LaunchedEffect(lifecycleOwner, loggedIn, viewModel, badgeAttempt) {
        if (loggedIn) {
            lifecycleOwner.lifecycle.repeatOnLifecycle(Lifecycle.State.RESUMED) {
                try {
                    unread = messages.unreadCount()
                    badgeFailed = false
                } catch (_: ApiError) {
                    badgeFailed = true
                }
            }
        }
    }

    // 登录态变化时重新拉资料：刚登录进来就能看到昵称与邮箱。
    LaunchedEffect(loggedIn, viewModel) {
        if (loggedIn) viewModel.load()
    }

    val retry = stringResource(R.string.retry)
    val profileFailure = stringResource(R.string.profile_retry)
    val badgeFailure = stringResource(R.string.badge_retry)
    LaunchedEffect(loggedIn, state.error, badgeFailed, badgeAttempt) {
        if (loggedIn && (state.error != null || badgeFailed)) {
            val result = snackbarHostState.showSnackbar(
                message = if (state.error != null) profileFailure else badgeFailure,
                actionLabel = retry,
                duration = SnackbarDuration.Long,
            )
            if (result == SnackbarResult.ActionPerformed) {
                if (state.error != null) viewModel.load()
                if (badgeFailed) {
                    badgeFailed = false
                    badgeAttempt++
                }
            }
        }
    }

    BoxWithConstraints(modifier = modifier.fillMaxSize()) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .heightIn(min = maxHeight)
                .padding(horizontal = CraneSpacing.screen)
                .padding(top = 16.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
        ) {
            Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = stringResource(R.string.profile_title),
                    style = MaterialTheme.typography.displaySmall,
                    color = MaterialTheme.colorScheme.onBackground,
                    modifier = Modifier.weight(1f),
                )
                IconButton(onClick = onOpenMessages) {
                    BadgedBox(badge = {
                        if (unread > 0) {
                            Badge { Text(if (unread > 99) "99+" else unread.toString()) }
                        }
                    }) {
                        Icon(
                            imageVector = Icons.Filled.Notifications,
                            contentDescription = if (unread > 0) {
                                stringResource(R.string.messages_bell_unread, unread)
                            } else {
                                stringResource(R.string.messages_title)
                            },
                        )
                    }
                }
            }

            AccountCard(
                loggedIn = loggedIn,
                sessionProfile = sessionProfile,
                remote = state.profile,
                onSignIn = onSignIn,
                onEditProfile = onEditProfile,
            )

            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SectionTitle(stringResource(R.string.profile_section_service))

                CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                    ProfileEntry(
                        icon = Icons.Filled.Settings,
                        title = stringResource(R.string.profile_service_settings),
                        onClick = onOpenSettings,
                        tint = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    EntryDivider()
                    ProfileEntry(
                        icon = ImageVector.vectorResource(R.drawable.ic_profile_help),
                        title = stringResource(R.string.profile_service_help),
                        onClick = onOpenHelp,
                        tint = Warning,
                    )
                    EntryDivider()
                    ProfileEntry(
                        icon = Icons.Filled.Email,
                        title = stringResource(R.string.profile_service_feedback),
                        onClick = onOpenFeedback,
                        tint = Success,
                    )
                    EntryDivider()
                    ProfileEntry(
                        icon = ImageVector.vectorResource(R.drawable.ic_profile_about),
                        title = stringResource(R.string.profile_service_about),
                        onClick = onOpenAbout,
                    )
                }
            }

            if (loggedIn) {
                CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                    ProfileEntry(
                        icon = Icons.AutoMirrored.Filled.ExitToApp,
                        title = stringResource(if (signingOut) R.string.profile_exiting else R.string.profile_sign_out),
                        showArrow = false,
                        enabled = !signingOut,
                        onClick = { confirmSignOut = true },
                        tint = MaterialTheme.colorScheme.error,
                    )
                }
            }

            Spacer(Modifier.weight(1f))
            Column(
                modifier = Modifier.fillMaxWidth(),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(4.dp),
            ) {
                Text(
                    text = stringResource(R.string.app_version_footer, versionName),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    textAlign = TextAlign.Center,
                )
                Text(
                    text = AppConfig.copyright,
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    textAlign = TextAlign.Center,
                )
            }
        }
    }

    if (confirmSignOut) {
        AlertDialog(
            onDismissRequest = { confirmSignOut = false },
            title = { Text(stringResource(R.string.profile_sign_out_title)) },
            text = { Text(stringResource(R.string.profile_sign_out_message)) },
            confirmButton = {
                TextButton(
                    onClick = {
                        confirmSignOut = false
                        onSignOut()
                    },
                ) {
                    Text(
                        text = stringResource(R.string.profile_sign_out_confirm),
                        color = MaterialTheme.colorScheme.error,
                    )
                }
            },
            dismissButton = {
                TextButton(onClick = { confirmSignOut = false }) {
                    Text(stringResource(R.string.action_cancel))
                }
            },
        )
    }
}

@Composable
private fun AccountCard(
    loggedIn: Boolean,
    sessionProfile: AuthProfile?,
    remote: AccountProfile?,
    onSignIn: () -> Unit,
    onEditProfile: () -> Unit,
) {
    val displayName = remote?.nickname?.takeIf { it.isNotBlank() }
        ?: remote?.username?.takeIf { it.isNotBlank() }
        ?: sessionProfile?.username
        ?: stringResource(R.string.profile_name_signed_in)
    val email = remote?.email?.takeIf { it.isNotBlank() } ?: sessionProfile?.email.orEmpty()
    val phone = remote?.phone?.takeIf { it.isNotBlank() }.orEmpty()
    val role = remote?.role?.takeIf { it.isNotBlank() } ?: sessionProfile?.role.orEmpty()
    val isAdmin = role.equals("admin", ignoreCase = true)

    CraneCard(contentPadding = PaddingValues(0.dp)) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .clickable(onClick = if (loggedIn) onEditProfile else onSignIn)
                .padding(CraneSpacing.card),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(15.dp),
        ) {
            val avatar = Modifier.size(64.dp).clip(RoundedCornerShape(18.dp))
            if (loggedIn && displayName.isNotBlank()) {
                val initial = remember(displayName) {
                    val name = displayName.trim()
                    val end = BreakIterator.getCharacterInstance().apply { setText(name) }.next()
                    name.substring(0, end)
                }
                Box(avatar.background(MaterialTheme.colorScheme.primaryContainer), Alignment.Center) {
                    Text(
                        text = initial,
                        style = MaterialTheme.typography.headlineMedium,
                        color = MaterialTheme.colorScheme.onPrimaryContainer,
                    )
                }
            } else {
                Image(painterResource(R.drawable.brand_mark), contentDescription = null, modifier = avatar)
            }

            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(5.dp),
            ) {
                Text(
                    text = if (loggedIn) displayName else stringResource(R.string.profile_name_guest),
                    style = MaterialTheme.typography.titleMedium,
                    color = MaterialTheme.colorScheme.onSurface,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    text = when {
                        loggedIn && email.isNotBlank() -> email
                        loggedIn && phone.isNotBlank() -> phone
                        loggedIn -> stringResource(R.string.profile_hint_signed_in)
                        else -> stringResource(R.string.profile_hint_guest)
                    },
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                if (loggedIn) {
                    val light = MaterialTheme.colorScheme.surface.luminance() > 0.5f
                    StatusPill(
                        text = stringResource(if (isAdmin) R.string.profile_role_admin else R.string.profile_role_user),
                        tint = when {
                            isAdmin && light -> Color(0xFF804800)
                            light -> Color(0xFF246524)
                            isAdmin -> Color(0xFFFFCE75)
                            else -> Color(0xFF96DD75)
                        },
                    )
                }
            }

            Icon(
                imageVector = Icons.AutoMirrored.Filled.KeyboardArrowRight,
                contentDescription = null,
                tint = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun ProfileEntry(
    icon: ImageVector,
    title: String,
    onClick: () -> Unit,
    tint: Color = MaterialTheme.colorScheme.secondary,
    showArrow: Boolean = true,
    enabled: Boolean = true,
) {
    SettingsRow(
        icon = icon,
        title = title,
        iconSize = 20.dp,
        trailing = if (showArrow) {
            {
                Icon(
                    imageVector = Icons.AutoMirrored.Filled.KeyboardArrowRight,
                    contentDescription = null,
                    modifier = Modifier.size(18.dp),
                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        } else null,
        tint = tint,
        modifier = Modifier
            .fillMaxWidth()
            .clickable(enabled = enabled, onClick = onClick)
            .padding(horizontal = CraneSpacing.card, vertical = 13.dp),
    )
}

@Composable
private fun EntryDivider(start: Dp = CraneSpacing.card + 34.dp + CraneSpacing.item) {
    HorizontalDivider(
        modifier = Modifier.padding(start = start),
        color = MaterialTheme.colorScheme.outlineVariant,
    )
}
