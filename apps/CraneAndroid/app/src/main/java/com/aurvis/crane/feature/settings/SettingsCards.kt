package com.aurvis.crane.feature.settings

import android.text.format.Formatter
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.Warning
import com.aurvis.crane.core.settings.AppAppearance
import com.aurvis.crane.core.settings.AppLanguage
import com.aurvis.crane.core.settings.AppSettings

/**
 * 主题、语言、清除缓存三张卡：能力页的拓展章节和「我的」设置页共用这一份实现，
 * 避免两处各写一套开关，改一处即可。
 */
@Composable
fun SettingsCards(
    settings: AppSettings,
    cacheSize: Long,
    onAppearanceChange: (AppAppearance) -> Unit,
    onLanguageChange: (AppLanguage) -> Unit,
    onClearCache: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    var languageExpanded by remember { mutableStateOf(false) }

    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        CraneCard {
            Text(
                text = stringResource(R.string.extension_theme),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            SingleChoiceSegmentedButtonRow(
                modifier = Modifier.fillMaxWidth().padding(top = 10.dp),
            ) {
                AppAppearance.entries.forEachIndexed { index, appearance ->
                    SegmentedButton(
                        selected = settings.appearance == appearance,
                        onClick = { onAppearanceChange(appearance) },
                        shape = SegmentedButtonDefaults.itemShape(
                            index = index,
                            count = AppAppearance.entries.size,
                        ),
                        label = { Text(stringResource(appearance.titleRes)) },
                        colors = SegmentedButtonDefaults.colors(
                            activeContainerColor = MaterialTheme.colorScheme.primaryContainer,
                            activeContentColor = MaterialTheme.colorScheme.onPrimaryContainer,
                            activeBorderColor = MaterialTheme.colorScheme.primaryContainer,
                        ),
                    )
                }
            }
        }

        CraneCard(contentPadding = PaddingValues(CraneSpacing.card)) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                SettingsRow(
                    icon = Icons.Filled.Settings,
                    title = stringResource(R.string.extension_language),
                    modifier = Modifier.weight(1f),
                )
                Box {
                    OutlinedButton(onClick = { languageExpanded = true }) {
                        Text(stringResource(settings.language.titleRes))
                        Icon(
                            Icons.Filled.KeyboardArrowDown,
                            contentDescription = null,
                            modifier = Modifier.size(18.dp),
                        )
                    }
                    DropdownMenu(
                        expanded = languageExpanded,
                        onDismissRequest = { languageExpanded = false },
                        shape = RoundedCornerShape(14.dp),
                        containerColor = MaterialTheme.colorScheme.surface,
                    ) {
                        AppLanguage.entries.forEach { language ->
                            DropdownMenuItem(
                                text = { Text(stringResource(language.titleRes)) },
                                onClick = {
                                    languageExpanded = false
                                    onLanguageChange(language)
                                },
                            )
                        }
                    }
                }
            }
        }

        CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
            SettingsRow(
                icon = Icons.Filled.Delete,
                title = stringResource(R.string.extension_clear_cache),
                subtitle = stringResource(R.string.demo_clear_cache_subtitle),
                tint = Warning,
                modifier = Modifier
                    .fillMaxWidth()
                    .clickable(onClick = onClearCache)
                    .padding(horizontal = CraneSpacing.card, vertical = 10.dp),
                trailing = {
                    Text(
                        text = Formatter.formatShortFileSize(context, cacheSize),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                },
            )
        }
    }
}
