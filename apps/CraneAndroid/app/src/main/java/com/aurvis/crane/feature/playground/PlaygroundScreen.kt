package com.aurvis.crane.feature.playground

import android.text.format.Formatter
import android.widget.Toast
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.List
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.ArrowForward
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import com.aurvis.crane.app.AppContainer
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.SectionHeader
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.StatusPill
import com.aurvis.crane.core.design.Success
import com.aurvis.crane.core.design.titleRes
import com.aurvis.crane.core.design.Warning
import com.aurvis.crane.core.settings.AppAppearance
import com.aurvis.crane.core.settings.AppThemeColor
import com.aurvis.crane.core.settings.AppLanguage
import com.aurvis.crane.core.settings.AppSettings
import com.aurvis.crane.feature.settings.SettingsCards
import kotlinx.coroutines.launch

/**
 * 能力页：一个页面、一套导航，分核心、导航、拓展三章。
 * 每个条目都能点进一个可运行的示例页，示例页的返回与结果回传都走同一套路由。
 */
@Composable
fun PlaygroundScreen(
    container: AppContainer,
    lastResult: String?,
    onOpen: (DemoDestination) -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: PlaygroundViewModel = viewModel(
        factory = viewModelFactory {
            initializer { PlaygroundViewModel(container.cache, container.session) }
        }
    )
    val cacheSize by viewModel.cacheSizeBytes.collectAsStateWithLifecycle()
    val loggedIn by viewModel.loggedIn.collectAsStateWithLifecycle()
    val settings by container.settings.settings
        .collectAsStateWithLifecycle(initialValue = AppSettings.Default)

    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 16.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        BrandHeader(container.config)

        CoreSection(
            config = container.config,
            cacheSize = cacheSize,
            onOpen = onOpen,
        )

        NavigationSection(
            loggedIn = loggedIn,
            lastResult = lastResult,
            onOpen = onOpen,
        )

        ExtensionSection(
            onOpen = onOpen,
            settings = settings,
            cacheSize = cacheSize,
            onAppearanceChange = { appearance ->
                scope.launch { container.settings.setAppearance(appearance) }
            },
            onThemeColorChange = { themeColor ->
                scope.launch { container.settings.setThemeColor(themeColor) }
            },
            onLanguageChange = { language ->
                // 只写偏好；MainActivity 会把带 locale 的 Context 提供给整个组合。
                scope.launch { container.settings.setLanguage(language) }
            },
            onClearCache = {
                viewModel.clearCache {
                    Toast.makeText(context, R.string.cache_cleared, Toast.LENGTH_SHORT).show()
                }
            },
        )
    }
}

@Composable
private fun BrandHeader(config: AppConfig) {
    Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Image(
                painter = painterResource(R.drawable.brand_mark),
                contentDescription = null,
                modifier = Modifier
                    .size(52.dp)
                    .clip(RoundedCornerShape(15.dp)),
            )
            Spacer(Modifier.width(13.dp))
            Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(
                    text = stringResource(R.string.playground_title),
                    style = MaterialTheme.typography.displaySmall,
                    color = MaterialTheme.colorScheme.onBackground,
                )
                Text(
                    text = stringResource(R.string.playground_subtitle),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            StatusPill(
                text = stringResource(config.environment.titleRes()),
                tint = Success,
            )
        }
    }
}

@Composable
private fun CoreSection(
    config: AppConfig,
    cacheSize: Long,
    onOpen: (DemoDestination) -> Unit,
) {
    val context = LocalContext.current

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        SectionHeader(stringResource(R.string.section_core))

        CraneCard {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                InfoRow(stringResource(R.string.home_version), config.versionDescription)
                InfoRow(stringResource(R.string.home_bundle_id), config.applicationId, monospaced = true)
                InfoRow(
                    stringResource(R.string.home_api_base_url),
                    config.apiBaseUrl.ifBlank { stringResource(R.string.not_configured) },
                    monospaced = true,
                )
                InfoRow(
                    stringResource(R.string.home_cache),
                    Formatter.formatShortFileSize(context, cacheSize),
                )
            }
        }

        DemoRowsCard(
            rows = listOf(
                DemoRowSpec(
                    icon = Icons.Filled.Refresh,
                    title = R.string.demo_network_title,
                    subtitleRes = R.string.demo_network_subtitle,
                    tint = MaterialTheme.colorScheme.secondary,
                    onClick = { onOpen(DemoDestination.Network) },
                ),
                DemoRowSpec(
                    icon = Icons.Filled.List,
                    title = R.string.demo_paging_title,
                    subtitleRes = R.string.demo_paging_subtitle,
                    tint = MaterialTheme.colorScheme.primary,
                    onClick = { onOpen(DemoDestination.Paging) },
                ),
                DemoRowSpec(
                    icon = Icons.Filled.Edit,
                    title = R.string.demo_database_title,
                    subtitleRes = R.string.demo_database_subtitle,
                    tint = Warning,
                    onClick = { onOpen(DemoDestination.Database) },
                ),
                DemoRowSpec(
                    icon = Icons.Filled.Settings,
                    title = R.string.demo_storage_title,
                    subtitleRes = R.string.demo_storage_subtitle,
                    tint = Success,
                    onClick = { onOpen(DemoDestination.Storage) },
                ),
            ),
        )
    }
}

@Composable
private fun NavigationSection(
    loggedIn: Boolean,
    lastResult: String?,
    onOpen: (DemoDestination) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        SectionHeader(stringResource(R.string.section_navigation))

        DemoRowsCard(
            rows = listOf(
                DemoRowSpec(
                    icon = Icons.Filled.ArrowForward,
                    title = R.string.demo_nav_args_title,
                    subtitleRes = R.string.demo_nav_args_subtitle,
                    tint = MaterialTheme.colorScheme.primary,
                    onClick = { onOpen(DemoDestination.NavArgs) },
                ),
                DemoRowSpec(
                    icon = Icons.Filled.Refresh,
                    title = R.string.demo_nav_result_title,
                    subtitleRes = null,
                    subtitleText = lastResult
                        ?.let { stringResource(R.string.demo_nav_result_value, it) }
                        ?: stringResource(R.string.demo_nav_result_empty),
                    tint = MaterialTheme.colorScheme.tertiary,
                    onClick = { onOpen(DemoDestination.NavResult) },
                ),
                DemoRowSpec(
                    icon = Icons.Filled.Lock,
                    title = R.string.demo_login_title,
                    subtitleRes = null,
                    subtitleText = stringResource(
                        if (loggedIn) R.string.status_logged_in else R.string.status_guest,
                    ),
                    tint = if (loggedIn) Success else Warning,
                    onClick = { onOpen(DemoDestination.LoginGate) },
                ),
            ),
        )
    }
}

@Composable
private fun ExtensionSection(
    onOpen: (DemoDestination) -> Unit,
    settings: AppSettings,
    cacheSize: Long,
    onAppearanceChange: (AppAppearance) -> Unit,
    onThemeColorChange: (AppThemeColor) -> Unit,
    onLanguageChange: (AppLanguage) -> Unit,
    onClearCache: () -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        SectionHeader(stringResource(R.string.section_extension))

        // 拓展章第一行是屏幕适配示例，下面是主题、主题颜色、语言、清缓存四张卡。
        DemoRowsCard(
            rows = listOf(
                DemoRowSpec(
                    icon = Icons.Filled.List,
                    title = R.string.demo_screen_adapt_title,
                    subtitleRes = R.string.demo_screen_adapt_subtitle,
                    tint = MaterialTheme.colorScheme.secondary,
                    onClick = { onOpen(DemoDestination.ScreenAdapt) },
                ),
            ),
        )

        SettingsCards(
            settings = settings,
            cacheSize = cacheSize,
            onAppearanceChange = onAppearanceChange,
            onThemeColorChange = onThemeColorChange,
            onLanguageChange = onLanguageChange,
            onClearCache = onClearCache,
        )
    }
}

private data class DemoRowSpec(
    val icon: ImageVector,
    @androidx.annotation.StringRes val title: Int,
    @androidx.annotation.StringRes val subtitleRes: Int? = null,
    val subtitleText: String? = null,
    val tint: Color,
    val trailingText: String? = null,
    val onClick: () -> Unit,
)

@Composable
private fun DemoRowsCard(
    rows: List<DemoRowSpec>,
    divided: Boolean = true,
) {
    CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
        rows.forEachIndexed { index, row ->
            DemoRow(row)
            if (divided && index < rows.lastIndex) {
                HorizontalDivider(
                    modifier = Modifier.padding(start = 62.dp),
                    color = MaterialTheme.colorScheme.outlineVariant,
                )
            }
        }
    }
}

@Composable
private fun DemoRow(spec: DemoRowSpec) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = spec.onClick)
            .padding(horizontal = CraneSpacing.card, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Box(
            modifier = Modifier
                .size(34.dp)
                .clip(MaterialTheme.shapes.small)
                .background(spec.tint.copy(alpha = 0.12f)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                imageVector = spec.icon,
                contentDescription = null,
                tint = spec.tint,
                modifier = Modifier.size(17.dp),
            )
        }

        Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(1.dp)) {
            Text(
                text = stringResource(spec.title),
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurface,
            )
            val subtitle = spec.subtitleText ?: spec.subtitleRes?.let { stringResource(it) }
            if (subtitle != null) {
                Text(
                    text = subtitle,
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }

        if (spec.trailingText != null) {
            Text(
                text = spec.trailingText,
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        } else {
            Icon(
                imageVector = Icons.Filled.KeyboardArrowRight,
                contentDescription = null,
                tint = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}
