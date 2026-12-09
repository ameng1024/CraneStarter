package com.aurvis.crane.feature.settings

import android.widget.Toast
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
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
import com.aurvis.crane.core.design.DocumentRow
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.SectionHeader
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.Success
import com.aurvis.crane.core.design.titleRes
import com.aurvis.crane.core.settings.AppSettings
import com.aurvis.crane.core.web.WebLinks
import com.aurvis.crane.core.web.openWebPage
import com.aurvis.crane.feature.demo.DemoHeader
import kotlinx.coroutines.launch

/**
 * 设置页：外观、语言、缓存，加支持、协议与关于入口。
 * 清缓存先弹确认，完成后用 Snackbar 反馈，不静默改动数据。
 */
@Composable
fun SettingsScreen(
    container: AppContainer,
    checkingUpdate: Boolean,
    onCheckUpdate: () -> Unit,
    onOpenHelp: () -> Unit,
    onOpenFeedback: () -> Unit,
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
    val context = LocalContext.current
    val snackbarHostState = remember { SnackbarHostState() }
    val clearedMessage = stringResource(R.string.settings_cache_cleared)
    var confirmClearCache by remember { mutableStateOf(false) }

    fun openLegal(slug: String) {
        if (!context.openWebPage(WebLinks.legalUrl(slug))) {
            Toast.makeText(context, R.string.error_no_browser, Toast.LENGTH_SHORT).show()
        }
    }

    Scaffold(
        modifier = modifier.fillMaxSize(),
        containerColor = Color.Transparent,
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        snackbarHost = { SnackbarHost(snackbarHostState) },
    ) { innerPadding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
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
                onClearCache = { confirmClearCache = true },
            )

            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SectionHeader(stringResource(R.string.settings_section_support))

                CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                    SettingsRow(
                        icon = Icons.Filled.Info,
                        title = stringResource(R.string.profile_service_help),
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable(onClick = onOpenHelp)
                            .padding(horizontal = CraneSpacing.card, vertical = 13.dp),
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(start = 62.dp),
                        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                    )
                    SettingsRow(
                        icon = Icons.Filled.Edit,
                        title = stringResource(R.string.profile_service_feedback),
                        tint = Success,
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable(onClick = onOpenFeedback)
                            .padding(horizontal = CraneSpacing.card, vertical = 13.dp),
                    )
                }
            }

            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SectionHeader(stringResource(R.string.settings_section_legal))

                CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                    DocumentRow(
                        title = stringResource(R.string.legal_user_agreement),
                        onClick = { openLegal("user-agreement") },
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(start = CraneSpacing.card),
                        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                    )
                    DocumentRow(
                        title = stringResource(R.string.legal_privacy_policy),
                        onClick = { openLegal("privacy-policy") },
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(start = CraneSpacing.card),
                        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                    )
                    DocumentRow(
                        title = stringResource(R.string.profile_legal_more),
                        onClick = onOpenAbout,
                    )
                }
            }

            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                SectionHeader(stringResource(R.string.settings_section_about))

                CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                    SettingsRow(
                        icon = Icons.Filled.Settings,
                        title = stringResource(R.string.profile_service_about),
                        subtitle = container.config.versionDescription,
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable(onClick = onOpenAbout)
                            .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(start = 62.dp),
                        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                    )
                    SettingsRow(
                        icon = Icons.Filled.Refresh,
                        title = stringResource(R.string.settings_check_update),
                        subtitle = if (checkingUpdate) {
                            stringResource(R.string.settings_check_update_running)
                        } else {
                            container.config.versionDescription
                        },
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable(enabled = !checkingUpdate, onClick = onCheckUpdate)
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

    if (confirmClearCache) {
        AlertDialog(
            onDismissRequest = { confirmClearCache = false },
            title = { Text(stringResource(R.string.settings_clear_cache_title)) },
            text = { Text(stringResource(R.string.settings_clear_cache_message)) },
            confirmButton = {
                TextButton(
                    onClick = {
                        confirmClearCache = false
                        viewModel.clearCache()
                        scope.launch { snackbarHostState.showSnackbar(clearedMessage) }
                    },
                ) {
                    Text(
                        text = stringResource(R.string.action_confirm),
                        color = MaterialTheme.colorScheme.primary,
                    )
                }
            },
            dismissButton = {
                TextButton(onClick = { confirmClearCache = false }) {
                    Text(stringResource(R.string.action_cancel))
                }
            },
        )
    }
}
