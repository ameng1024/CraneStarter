package com.aurvis.crane.feature.settings

import android.text.format.Formatter
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ExperimentalMaterial3Api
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
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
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
import com.aurvis.crane.core.design.ChoiceOption
import com.aurvis.crane.core.design.ChoiceSheet
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.PageTopBar
import com.aurvis.crane.core.design.ListRow
import com.aurvis.crane.core.design.ListRowDivider
import com.aurvis.crane.core.design.SectionTitle
import com.aurvis.crane.core.design.swatch
import com.aurvis.crane.core.design.titleRes
import com.aurvis.crane.core.settings.AppSettings
import com.aurvis.crane.core.settings.AppAppearance
import com.aurvis.crane.core.settings.AppLanguage
import com.aurvis.crane.core.settings.AppThemeColor
import kotlinx.coroutines.launch

/**
 * 设置页，分三组卡片：账号与安全；外观与语言（夜间模式、主题颜色、语言）；
 * 通用（清除缓存、意见反馈、帮助中心、检查更新、关于应用）。
 * 三个外观选项都从底部弹层里选，选完立刻生效并存到本机。
 * 协议文件不在这里重复列，统一收在「关于我们」。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SettingsScreen(
    container: AppContainer,
    checkingUpdate: Boolean,
    onCheckUpdate: () -> Unit,
    onOpenAccountSecurity: () -> Unit,
    onOpenHelp: () -> Unit,
    onOpenGuide: () -> Unit,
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
    val failedMessage = stringResource(R.string.cache_clear_failed)
    var clearing by remember { mutableStateOf(false) }
    var confirmClearCache by rememberSaveable { mutableStateOf(false) }
    var showAppearanceSheet by rememberSaveable { mutableStateOf(false) }
    var showThemeColorSheet by rememberSaveable { mutableStateOf(false) }
    var showLanguageSheet by rememberSaveable { mutableStateOf(false) }

    Scaffold(
        modifier = modifier.fillMaxSize(),
        containerColor = Color.Transparent,
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        topBar = {
            PageTopBar(
                title = stringResource(R.string.settings_title),
                onBack = onBack,
            )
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
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                ListRow(
                    title = stringResource(R.string.account_security_title),
                    onClick = onOpenAccountSecurity,
                )
            }

            SectionTitle(
                text = stringResource(R.string.settings_section_appearance),
                modifier = Modifier.padding(top = 12.dp),
            )
            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                ListRow(
                    title = stringResource(R.string.settings_dark_mode),
                    trailingText = stringResource(settings.appearance.titleRes),
                    onClick = { showAppearanceSheet = true },
                )
                ListRowDivider()
                ListRow(
                    title = stringResource(R.string.settings_theme_color),
                    trailing = { ColorDot(settings.themeColor.swatch()) },
                    onClick = { showThemeColorSheet = true },
                )
                ListRowDivider()
                ListRow(
                    title = stringResource(R.string.settings_language),
                    trailingText = stringResource(settings.language.titleRes),
                    onClick = { showLanguageSheet = true },
                )
            }

            SectionTitle(
                text = stringResource(R.string.settings_section_general),
                modifier = Modifier.padding(top = 12.dp),
            )
            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                ListRow(
                    title = stringResource(R.string.extension_clear_cache),
                    trailingText = Formatter.formatShortFileSize(context, cacheSize),
                    onClick = { if (!clearing) confirmClearCache = true },
                )
                ListRowDivider()
                ListRow(
                    title = stringResource(R.string.profile_service_feedback),
                    onClick = onOpenFeedback,
                )
                ListRowDivider()
                ListRow(
                    title = stringResource(R.string.profile_service_help),
                    onClick = onOpenHelp,
                )
                ListRowDivider()
                ListRow(
                    title = stringResource(R.string.settings_guide),
                    onClick = onOpenGuide,
                )
                ListRowDivider()
                ListRow(
                    title = stringResource(R.string.settings_check_update),
                    trailingText = if (checkingUpdate) {
                        stringResource(R.string.settings_check_update_running)
                    } else {
                        container.config.versionDescription
                    },
                    // 检查中不响应点击，也不显示箭头
                    onClick = if (checkingUpdate) null else onCheckUpdate,
                )
                ListRowDivider()
                ListRow(
                    title = stringResource(R.string.profile_service_about),
                    onClick = onOpenAbout,
                )
            }

            if (BuildConfig.DEBUG) {
                SectionTitle(
                    text = stringResource(R.string.settings_section_developer),
                    modifier = Modifier.padding(top = 12.dp),
                )
                CraneCard {
                    val labelStyle = MaterialTheme.typography.bodyLarge
                    InfoRow(
                        label = stringResource(R.string.settings_environment),
                        value = stringResource(container.config.environment.titleRes()),
                        labelStyle = labelStyle,
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(vertical = 8.dp),
                        color = MaterialTheme.colorScheme.outlineVariant,
                    )
                    InfoRow(
                        label = stringResource(R.string.home_api_base_url),
                        value = container.config.apiBaseUrl
                            .ifBlank { stringResource(R.string.not_configured) },
                        monospaced = true,
                        labelStyle = labelStyle,
                    )
                    HorizontalDivider(
                        modifier = Modifier.padding(vertical = 8.dp),
                        color = MaterialTheme.colorScheme.outlineVariant,
                    )
                    InfoRow(
                        label = stringResource(R.string.home_bundle_id),
                        value = container.config.applicationId,
                        monospaced = true,
                        labelStyle = labelStyle,
                    )
                }
            }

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
                        clearing = true
                        scope.launch {
                            val success = try { viewModel.clearCache() } finally { clearing = false }
                            snackbarHostState.showSnackbar(if (success) clearedMessage else failedMessage)
                        }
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

    if (showAppearanceSheet) {
        ChoiceSheet(
            title = stringResource(R.string.settings_dark_mode),
            options = AppAppearance.entries.map { ChoiceOption(it, stringResource(it.titleRes)) },
            selected = settings.appearance,
            onSelect = { appearance ->
                showAppearanceSheet = false
                scope.launch { container.settings.setAppearance(appearance) }
            },
            onDismiss = { showAppearanceSheet = false },
        )
    }
    if (showThemeColorSheet) {
        ChoiceSheet(
            title = stringResource(R.string.settings_theme_color),
            options = AppThemeColor.entries.map {
                ChoiceOption(it, stringResource(it.titleRes), it.swatch())
            },
            selected = settings.themeColor,
            onSelect = { themeColor ->
                showThemeColorSheet = false
                scope.launch { container.settings.setThemeColor(themeColor) }
            },
            onDismiss = { showThemeColorSheet = false },
        )
    }
    if (showLanguageSheet) {
        ChoiceSheet(
            title = stringResource(R.string.settings_language),
            options = AppLanguage.entries.map { ChoiceOption(it, stringResource(it.titleRes)) },
            selected = settings.language,
            onSelect = { language ->
                showLanguageSheet = false
                // 只写偏好；MainActivity 会把带 locale 的 Context 提供给整个组合。
                scope.launch { container.settings.setLanguage(language) }
            },
            onDismiss = { showLanguageSheet = false },
        )
    }
}

/** 主题颜色那一行尾部的小圆点。 */
@Composable
private fun ColorDot(color: Color) {
    Box(
        modifier = Modifier
            .size(20.dp)
            .clip(CircleShape)
            .background(color),
    )
}
