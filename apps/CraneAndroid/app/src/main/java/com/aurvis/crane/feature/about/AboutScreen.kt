package com.aurvis.crane.feature.about

import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.titleRes
import com.aurvis.crane.feature.demo.DemoHeader

/** 关于页：品牌标识 + 版本、包名、接口地址，调试包里额外显示环境。 */
@Composable
fun AboutScreen(
    config: AppConfig,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 8.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        DemoHeader(title = stringResource(R.string.about_title), onBack = onBack)

        Column(
            modifier = Modifier.fillMaxWidth(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Image(
                painter = painterResource(R.drawable.brand_mark),
                contentDescription = null,
                modifier = Modifier
                    .size(76.dp)
                    .clip(RoundedCornerShape(22.dp)),
            )
            Text(
                text = stringResource(R.string.app_name),
                style = MaterialTheme.typography.titleLarge,
                color = MaterialTheme.colorScheme.onBackground,
            )
            Text(
                text = stringResource(R.string.about_slogan),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                textAlign = TextAlign.Center,
            )
        }

        CraneCard {
            InfoRow(
                label = stringResource(R.string.home_version),
                value = config.versionDescription,
            )
            InfoRow(
                label = stringResource(R.string.home_bundle_id),
                value = config.applicationId,
                monospaced = true,
            )
            InfoRow(
                label = stringResource(R.string.home_api_base_url),
                value = config.apiBaseUrl.ifBlank { stringResource(R.string.not_configured) },
                monospaced = true,
            )
            InfoRow(
                label = stringResource(R.string.settings_environment),
                value = stringResource(config.environment.titleRes()),
            )
        }
    }
}
