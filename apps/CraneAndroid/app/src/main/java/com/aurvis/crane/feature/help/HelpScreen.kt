package com.aurvis.crane.feature.help

import android.content.Intent
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Email
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material.icons.filled.KeyboardArrowRight
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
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
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.SectionHeader
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.Warning
import com.aurvis.crane.feature.demo.DemoHeader

/**
 * 帮助中心：常见问题就地展开，最后给一个能直接发邮件的联系入口。
 * 问题与答案都是字符串资源，改文案不用动代码。
 */
@Composable
fun HelpScreen(
    config: AppConfig,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    val faqs = listOf(
        stringResource(R.string.help_faq_1_q) to stringResource(R.string.help_faq_1_a),
        stringResource(R.string.help_faq_2_q) to stringResource(R.string.help_faq_2_a),
        stringResource(R.string.help_faq_3_q) to stringResource(R.string.help_faq_3_a),
    )

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 8.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        DemoHeader(title = stringResource(R.string.help_title), onBack = onBack)

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.help_section_faq))

            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                faqs.forEachIndexed { index, (question, answer) ->
                    FaqRow(question = question, answer = answer)
                    if (index < faqs.lastIndex) {
                        HorizontalDivider(
                            modifier = Modifier.padding(start = CraneSpacing.card),
                            color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                        )
                    }
                }
            }
        }

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.help_section_contact))

            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                SettingsRow(
                    icon = Icons.Filled.Email,
                    title = stringResource(R.string.help_contact_title),
                    subtitle = config.supportEmail,
                    tint = Warning,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            val intent = Intent(Intent.ACTION_SENDTO).apply {
                                data = android.net.Uri.parse("mailto:${config.supportEmail}")
                                putExtra(Intent.EXTRA_SUBJECT, context.getString(R.string.help_mail_subject))
                            }
                            runCatching { context.startActivity(intent) }
                        }
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                    trailing = {
                        Icon(
                            imageVector = Icons.Filled.KeyboardArrowRight,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    },
                )
            }
        }
    }
}

@Composable
private fun FaqRow(question: String, answer: String) {
    var expanded by remember { mutableStateOf(false) }

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clickable { expanded = !expanded }
            .padding(horizontal = CraneSpacing.card, vertical = 14.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = question,
                modifier = Modifier.weight(1f),
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurface,
            )
            Icon(
                imageVector = if (expanded) Icons.Filled.KeyboardArrowDown
                else Icons.Filled.KeyboardArrowRight,
                contentDescription = null,
                modifier = Modifier.size(20.dp),
                tint = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        if (expanded) {
            Text(
                text = answer,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}
