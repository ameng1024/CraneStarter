package com.aurvis.crane.feature.settings

import android.text.format.Formatter
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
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
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.Warning
import com.aurvis.crane.core.design.swatch
import com.aurvis.crane.core.settings.AppAppearance
import com.aurvis.crane.core.settings.AppLanguage
import com.aurvis.crane.core.settings.AppSettings
import com.aurvis.crane.core.settings.AppThemeColor

/**
 * 能力页「拓展」一章用的四张卡：主题、主题颜色、语言、清除缓存。
 * 这里直接把开关摆在卡片上，方便逐个演示；「我的 → 设置」是另一套列表式的呈现，不共用。
 */
@Composable
fun SettingsCards(
    settings: AppSettings,
    cacheSize: Long,
    onAppearanceChange: (AppAppearance) -> Unit,
    onThemeColorChange: (AppThemeColor) -> Unit,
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

        CraneCard {
            Text(
                text = stringResource(R.string.settings_theme_color),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            ThemeColorDots(
                selected = settings.themeColor,
                onSelect = onThemeColorChange,
                modifier = Modifier.padding(top = 12.dp),
            )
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
                        shape = MaterialTheme.shapes.extraSmall,
                        containerColor = MaterialTheme.colorScheme.surfaceContainerHigh,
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

/**
 * 一排主题色小圆点，均分一行。选中的那颗外面多一圈同色的浅底。
 * 每颗按单选项暴露给无障碍服务，读出来是颜色名。
 */
@Composable
fun ThemeColorDots(
    selected: AppThemeColor,
    onSelect: (AppThemeColor) -> Unit,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .selectableGroup(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        AppThemeColor.entries.forEach { color ->
            val tint = color.swatch()
            val label = stringResource(color.titleRes)
            Box(
                modifier = Modifier
                    .size(36.dp)
                    .clip(CircleShape)
                    .background(if (color == selected) tint.copy(alpha = 0.18f) else Color.Transparent)
                    .selectable(
                        selected = color == selected,
                        role = Role.RadioButton,
                        onClick = { onSelect(color) },
                    )
                    .padding(8.dp),
                contentAlignment = Alignment.Center,
            ) {
                Spacer(
                    modifier = Modifier
                        .size(20.dp)
                        .clip(CircleShape)
                        .background(tint),
                )
            }
        }
    }
}
