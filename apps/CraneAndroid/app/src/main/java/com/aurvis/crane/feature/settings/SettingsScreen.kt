package com.aurvis.crane.feature.settings

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Info
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.BuildConfig
import com.aurvis.crane.R
import com.aurvis.crane.app.AppContainer
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.SectionHeader
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.titleRes
import com.aurvis.crane.core.settings.AppSettings
import com.aurvis.crane.feature.demo.DemoHeader
import kotlinx.coroutines.launch

/**
 * 设置页：外观、语言、缓存 + 关于入口。
 * 三个开关本身在 [SettingsCards] 里，和能力页拓展章节共用同一份实现。
 */
@Composable
fun SettingsScreen(
    container: AppContainer,
    onOpenAbout: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: SettingsViewModel = viewModel(
        factory = viewModelFactory { initializer { SettingsViewModel(container.cache) } }
    )
    val cacheSize by viewModel.cacheSizeBytes.collectAsStateWithLifecycle()
    val settings by container.settings.settings
        .collectAsStateWithLifecycle(initialValue = AppSettings.Default)
    val scope = rememberCoroutineScope()

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 8.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        DemoHeader(title = stringResource(R.string.settings_title), onBack = onBack)

        SettingsCards(
            settings = settings,
            cacheSize = cacheSize,
            onAppearanceChange = { appearance ->
                scope.launch { container.settings.setAppearance(appearance) }
            },
            onLanguageChange = { language ->
                // 只写偏好；MainActivity 会把带 locale 的 Context 提供给整个组合。
                scope.launch { container.settings.setLanguage(language) }
            },
            onClearCache = { viewModel.clearCache() },
        )

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.settings_section_about))

            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                SettingsRow(
                    icon = Icons.Filled.Info,
                    title = stringResource(R.string.profile_service_about),
                    subtitle = container.config.versionDescription,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable(onClick = onOpenAbout)
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                )
            }
        }

        if (BuildConfig.DEBUG) {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SectionHeader(stringResource(R.string.settings_section_developer))

                CraneCard {
                    InfoRow(
                        label = stringResource(R.string.settings_environment),
                        value = stringResource(container.config.environment.titleRes()),
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(vertical = 8.dp),
                        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                    )
                    InfoRow(
                        label = stringResource(R.string.home_api_base_url),
                        value = container.config.apiBaseUrl
                            .ifBlank { stringResource(R.string.not_configured) },
                        monospaced = true,
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(vertical = 8.dp),
                        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                    )
                    InfoRow(
                        label = stringResource(R.string.home_bundle_id),
                        value = container.config.applicationId,
                        monospaced = true,
                    )
                }
            }
        }

        Text(
            text = stringResource(R.string.app_version_footer, container.config.versionDescription),
            modifier = Modifier.padding(horizontal = 4.dp),
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}
