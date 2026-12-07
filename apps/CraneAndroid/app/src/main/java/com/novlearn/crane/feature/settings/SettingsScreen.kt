package com.novlearn.crane.feature.settings

import android.text.format.Formatter
import android.widget.Toast
import androidx.appcompat.app.AppCompatDelegate
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material.icons.filled.KeyboardArrowRight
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
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.core.os.LocaleListCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.novlearn.crane.BuildConfig
import com.novlearn.crane.R
import com.novlearn.crane.app.AppContainer
import com.novlearn.crane.core.design.CraneCard
import com.novlearn.crane.core.design.CraneSpacing
import com.novlearn.crane.core.design.InfoRow
import com.novlearn.crane.core.design.SectionHeader
import com.novlearn.crane.core.design.SettingsRow
import com.novlearn.crane.core.design.Warning
import com.novlearn.crane.core.settings.AppAppearance
import com.novlearn.crane.core.settings.AppLanguage
import com.novlearn.crane.core.settings.AppSettings
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

@Composable
fun SettingsScreen(
    container: AppContainer,
    onOpenAbout: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val settings by container.settings.settings
        .collectAsStateWithLifecycle(initialValue = AppSettings.Default)

    var cacheSize by remember { mutableLongStateOf(0L) }
    var languageExpanded by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) {
        cacheSize = withContext(Dispatchers.IO) { container.cache.sizeBytes() }
    }

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 16.dp, bottom = 24.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        Text(
            text = stringResource(R.string.tab_settings),
            style = MaterialTheme.typography.displaySmall,
            color = MaterialTheme.colorScheme.onBackground,
        )

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.settings_appearance))
            CraneCard {
                Text(
                    text = stringResource(R.string.settings_theme),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                SingleChoiceSegmentedButtonRow(modifier = Modifier.fillMaxWidth().padding(top = 10.dp)) {
                    AppAppearance.entries.forEachIndexed { index, appearance ->
                        SegmentedButton(
                            selected = settings.appearance == appearance,
                            onClick = {
                                scope.launch { container.settings.setAppearance(appearance) }
                            },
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
        }

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.settings_language))
            CraneCard {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    SettingsRow(
                        icon = Icons.Filled.Settings,
                        title = stringResource(R.string.settings_interface_language),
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
                                        scope.launch { container.settings.setLanguage(language) }
                                        AppCompatDelegate.setApplicationLocales(
                                            if (language.languageTag == null) {
                                                LocaleListCompat.getEmptyLocaleList()
                                            } else {
                                                LocaleListCompat.forLanguageTags(language.languageTag)
                                            }
                                        )
                                    },
                                )
                            }
                        }
                    }
                }
            }
        }

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.settings_general))
            CraneCard {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            scope.launch {
                                withContext(Dispatchers.IO) { container.cache.clear() }
                                cacheSize = withContext(Dispatchers.IO) { container.cache.sizeBytes() }
                                Toast.makeText(context, R.string.cache_cleared, Toast.LENGTH_SHORT).show()
                            }
                        },
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    SettingsRow(
                        icon = Icons.Filled.Delete,
                        title = stringResource(R.string.settings_clear_cache),
                        subtitle = stringResource(R.string.settings_clear_cache_detail),
                        tint = Warning,
                        modifier = Modifier.weight(1f),
                    )
                    Text(
                        text = Formatter.formatShortFileSize(context, cacheSize),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.settings_about))
            CraneCard {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable(onClick = onOpenAbout),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    SettingsRow(
                        icon = Icons.Filled.Info,
                        title = stringResource(R.string.settings_about),
                        subtitle = container.config.versionDescription,
                        modifier = Modifier.weight(1f),
                    )
                    Icon(
                        Icons.Filled.KeyboardArrowRight,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }

        if (BuildConfig.DEBUG) {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SectionHeader(stringResource(R.string.settings_developer))
                CraneCard {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        InfoRow(
                            stringResource(R.string.settings_environment),
                            container.config.environment.name,
                        )
                        InfoRow(
                            stringResource(R.string.home_api_base_url),
                            container.config.apiBaseUrl,
                            monospaced = true,
                        )
                        InfoRow(
                            stringResource(R.string.home_bundle_id),
                            container.config.applicationId,
                            monospaced = true,
                        )
                    }
                }
            }
        }

        Spacer(Modifier.size(8.dp))
    }
}
