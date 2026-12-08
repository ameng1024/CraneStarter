package com.aurvis.crane.feature.profile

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
import androidx.compose.material.icons.filled.Email
import androidx.compose.material.icons.filled.ExitToApp
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.StatusPill
import com.aurvis.crane.core.design.Success
import com.aurvis.crane.core.design.Warning

/**
 * 我的：可直接上线的个人信息页。
 * 未登录点卡片去登录，登录后同位置展示昵称与状态；服务入口只放真实可用的页面。
 */
@Composable
fun ProfileScreen(
    loggedIn: Boolean,
    versionDescription: String,
    onSignIn: () -> Unit,
    onSignOut: () -> Unit,
    onOpenSettings: () -> Unit,
    onOpenHelp: () -> Unit,
    onOpenFeedback: () -> Unit,
    onOpenAbout: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 16.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        Text(
            text = stringResource(R.string.profile_title),
            style = MaterialTheme.typography.displaySmall,
            color = MaterialTheme.colorScheme.onBackground,
        )

        AccountCard(loggedIn = loggedIn, onSignIn = onSignIn)

        CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
            ProfileEntry(
                icon = Icons.Filled.Settings,
                title = stringResource(R.string.profile_service_settings),
                onClick = onOpenSettings,
            )
            EntryDivider()
            ProfileEntry(
                icon = Icons.Filled.Info,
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
                icon = Icons.Filled.Info,
                title = stringResource(R.string.profile_service_about),
                onClick = onOpenAbout,
            )
        }

        if (loggedIn) {
            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                ProfileEntry(
                    icon = Icons.Filled.ExitToApp,
                    title = stringResource(R.string.profile_sign_out),
                    onClick = onSignOut,
                    tint = Warning,
                )
            }
        }

        Text(
            text = stringResource(R.string.app_version_footer, versionDescription),
            modifier = Modifier.fillMaxWidth(),
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
        )
    }
}

@Composable
private fun AccountCard(loggedIn: Boolean, onSignIn: () -> Unit) {
    CraneCard(contentPadding = PaddingValues(0.dp)) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .then(if (loggedIn) Modifier else Modifier.clickable(onClick = onSignIn))
                .padding(CraneSpacing.card),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(15.dp),
        ) {
            Image(
                painter = painterResource(R.drawable.brand_mark),
                contentDescription = null,
                modifier = Modifier
                    .size(64.dp)
                    .clip(RoundedCornerShape(18.dp)),
            )

            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(5.dp),
            ) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    Text(
                        text = stringResource(
                            if (loggedIn) R.string.profile_name_signed_in
                            else R.string.profile_name_guest,
                        ),
                        style = MaterialTheme.typography.titleMedium,
                        color = MaterialTheme.colorScheme.onSurface,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    if (loggedIn) {
                        StatusPill(
                            text = stringResource(R.string.status_logged_in),
                            tint = Success,
                        )
                    }
                }
                Text(
                    text = stringResource(
                        if (loggedIn) R.string.profile_hint_signed_in
                        else R.string.profile_hint_guest,
                    ),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }

            if (!loggedIn) {
                Icon(
                    imageVector = Icons.Filled.KeyboardArrowRight,
                    contentDescription = null,
                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
private fun ProfileEntry(
    icon: ImageVector,
    title: String,
    onClick: () -> Unit,
    tint: Color = MaterialTheme.colorScheme.secondary,
) {
    SettingsRow(
        icon = icon,
        title = title,
        tint = tint,
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(horizontal = CraneSpacing.card, vertical = 13.dp),
    )
}

@Composable
private fun EntryDivider() {
    HorizontalDivider(
        modifier = Modifier.padding(start = 62.dp),
        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
    )
}
