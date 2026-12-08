package com.aurvis.crane.feature.business

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Home
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.EmptyState

/**
 * 业务页：产品真正的主流程落在这里，直接接 Repository 和路由。
 * 目前先留空，等业务页面定下来再填。
 */
@Composable
fun BusinessScreen(modifier: Modifier = Modifier) {
    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 16.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(
                text = stringResource(R.string.business_title),
                style = MaterialTheme.typography.displaySmall,
                color = MaterialTheme.colorScheme.onBackground,
            )
            Text(
                text = stringResource(R.string.business_subtitle),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }

        CraneCard {
            EmptyState(
                icon = Icons.Filled.Home,
                title = stringResource(R.string.business_empty_title),
                message = stringResource(R.string.business_empty_message),
            )
        }
    }
}
