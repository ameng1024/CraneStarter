package com.novlearn.crane.feature.home

import androidx.annotation.StringRes
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Build
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Menu
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import android.text.format.Formatter
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.novlearn.crane.R
import com.novlearn.crane.app.AppContainer
import com.novlearn.crane.core.AppConfig
import com.novlearn.crane.core.design.CraneCard
import com.novlearn.crane.core.design.CraneSpacing
import com.novlearn.crane.core.design.InfoRow
import com.novlearn.crane.core.design.SectionHeader
import com.novlearn.crane.core.design.StatusPill
import com.novlearn.crane.core.design.Success
import com.novlearn.crane.core.design.Warning

@Composable
fun HomeScreen(
    container: AppContainer,
    modifier: Modifier = Modifier,
) {
    val viewModel: HomeViewModel = viewModel(
        factory = viewModelFactory {
            initializer { HomeViewModel(container.cache) }
        }
    )
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 16.dp, bottom = 24.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        BrandHeader()
        CurrentProjectCard(container.config, state)
        CapabilitiesSection()
        NextStepsSection()
    }
}

@Composable
private fun BrandHeader() {
    Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Image(
                painter = painterResource(R.drawable.brand_mark),
                contentDescription = null,
                modifier = Modifier
                    .size(56.dp)
                    .clip(RoundedCornerShape(16.dp)),
            )
            Spacer(Modifier.width(14.dp))
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(
                    text = stringResource(R.string.app_name),
                    style = MaterialTheme.typography.displaySmall,
                    color = MaterialTheme.colorScheme.onBackground,
                )
                Text(
                    text = stringResource(R.string.home_subtitle),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }

        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            StatusPill("SwiftUI", MaterialTheme.colorScheme.primary)
            StatusPill("Compose", MaterialTheme.colorScheme.secondary)
            StatusPill("ArkUI", Warning)
        }
    }
}

@Composable
private fun CurrentProjectCard(config: AppConfig, state: HomeUiState) {
    val context = LocalContext.current
    CraneCard {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Text(
                text = stringResource(R.string.home_current_project),
                style = MaterialTheme.typography.titleMedium,
                color = MaterialTheme.colorScheme.onSurface,
            )
            StatusPill(
                text = stringResource(config.environment.titleRes()),
                tint = Success,
            )
        }

        HorizontalDivider(
            modifier = Modifier.padding(vertical = 12.dp),
            color = MaterialTheme.colorScheme.outline.copy(alpha = 0.7f),
        )

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            InfoRow(stringResource(R.string.home_version), config.versionDescription)
            InfoRow(stringResource(R.string.home_cache), Formatter.formatShortFileSize(context, state.cacheSizeBytes))
            InfoRow(stringResource(R.string.home_bundle_id), config.applicationId, monospaced = true)
            InfoRow(
                stringResource(R.string.home_api_base_url),
                config.apiBaseUrl.ifBlank { stringResource(R.string.not_configured) },
                monospaced = true,
            )
        }
    }
}

@Composable
private fun CapabilitiesSection() {
    val capabilities = listOf(
        Capability(Icons.Filled.Menu, R.string.home_cap_config, R.string.home_cap_config_detail, MaterialTheme.colorScheme.tertiary),
        Capability(Icons.Filled.Refresh, R.string.home_cap_network, R.string.home_cap_network_detail, MaterialTheme.colorScheme.secondary),
        Capability(Icons.Filled.Lock, R.string.home_cap_storage, R.string.home_cap_storage_detail, MaterialTheme.colorScheme.primary),
        Capability(Icons.Filled.Build, R.string.home_cap_design, R.string.home_cap_design_detail, Warning),
        Capability(Icons.Filled.Star, R.string.home_cap_theme, R.string.home_cap_theme_detail, Success),
        Capability(Icons.Filled.Info, R.string.home_cap_observability, R.string.home_cap_observability_detail, MaterialTheme.colorScheme.onSurfaceVariant),
    )

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        SectionHeader(stringResource(R.string.home_capabilities))

        CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
            capabilities.forEachIndexed { index, capability ->
                CapabilityRow(capability)
                if (index < capabilities.lastIndex) {
                    HorizontalDivider(
                        modifier = Modifier.padding(start = 62.dp),
                        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                    )
                }
            }
        }
    }
}

@Composable
private fun CapabilityRow(capability: Capability) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = CraneSpacing.card, vertical = 11.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Box(
            modifier = Modifier
                .size(34.dp)
                .clip(RoundedCornerShape(10.dp))
                .background(capability.tint.copy(alpha = 0.12f)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                imageVector = capability.icon,
                contentDescription = null,
                tint = capability.tint,
                modifier = Modifier.size(17.dp),
            )
        }

        Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(1.dp)) {
            Text(
                text = stringResource(capability.titleRes),
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurface,
            )
            Text(
                text = stringResource(capability.detailRes),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun NextStepsSection() {
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        SectionHeader(stringResource(R.string.home_start_building))

        CraneCard {
            Text(
                text = stringResource(R.string.home_intro),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Spacer(Modifier.size(12.dp))
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                StepRow(1, R.string.home_step_config, R.string.home_step_config_detail)
                StepRow(2, R.string.home_step_feature, R.string.home_step_feature_detail)
                StepRow(3, R.string.home_step_script, R.string.home_step_script_detail)
            }
        }
    }
}

@Composable
private fun StepRow(index: Int, @StringRes titleRes: Int, @StringRes detailRes: Int) {
    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Box(
            modifier = Modifier
                .size(20.dp)
                .clip(CircleShape)
                .background(MaterialTheme.colorScheme.primary),
            contentAlignment = Alignment.Center,
        ) {
            Text(
                text = index.toString(),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onPrimary,
            )
        }
        Column(verticalArrangement = Arrangement.spacedBy(1.dp)) {
            Text(
                text = stringResource(titleRes),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
            )
            Text(
                text = stringResource(detailRes),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

private data class Capability(
    val icon: ImageVector,
    @StringRes val titleRes: Int,
    @StringRes val detailRes: Int,
    val tint: Color,
)

@StringRes
private fun AppConfig.Environment.titleRes(): Int = when (this) {
    AppConfig.Environment.Debug -> R.string.env_debug
    AppConfig.Environment.Staging -> R.string.env_staging
    AppConfig.Environment.Release -> R.string.env_release
}
