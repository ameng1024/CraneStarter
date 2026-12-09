package com.aurvis.crane.feature.help

import android.widget.Toast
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
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Email
import androidx.compose.material.icons.filled.Home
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
import com.aurvis.crane.core.design.Success
import com.aurvis.crane.core.design.Warning
import com.aurvis.crane.core.web.WebLinks
import com.aurvis.crane.core.web.openMail
import com.aurvis.crane.core.web.openWebPage
import com.aurvis.crane.feature.demo.DemoHeader

/**
 * 帮助中心：常见问题就地展开，下面给反馈、邮件、官网三个真入口。
 * 问题与答案都是字符串资源，改文案不用动代码。
 */
@Composable
fun HelpScreen(
    config: AppConfig,
    onOpenFeedback: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    val faqs = listOf(
        stringResource(R.string.help_faq_1_q) to stringResource(R.string.help_faq_1_a),
        stringResource(R.string.help_faq_2_q) to stringResource(R.string.help_faq_2_a),
        stringResource(R.string.help_faq_3_q) to stringResource(R.string.help_faq_3_a),
        stringResource(R.string.help_faq_4_q) to stringResource(R.string.help_faq_4_a),
        stringResource(R.string.help_faq_5_q) to stringResource(R.string.help_faq_5_a),
    )
    val mailSubject = stringResource(R.string.help_mail_subject)
    val mailBody = stringResource(
        R.string.feedback_mail_template,
        config.versionDescription,
        "Android",
    )
    val websiteHost = WebLinks.website.removePrefix("https://").removeSuffix("/")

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
            SectionHeader(stringResource(R.string.help_section_more))

            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                SettingsRow(
                    icon = Icons.Filled.Edit,
                    title = stringResource(R.string.profile_service_feedback),
                    subtitle = stringResource(R.string.help_more_feedback_hint),
                    tint = Success,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable(onClick = onOpenFeedback)
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                )
                HorizontalDivider(
                    modifier = Modifier.padding(start = 62.dp),
                    color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                )
                SettingsRow(
                    icon = Icons.Filled.Email,
                    title = stringResource(R.string.help_contact_title),
                    subtitle = config.supportEmail,
                    tint = Warning,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            if (!context.openMail(config.supportEmail, mailSubject, mailBody)) {
                                Toast.makeText(
                                    context,
                                    R.string.error_no_mail_app,
                                    Toast.LENGTH_SHORT,
                                ).show()
                            }
                        }
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                )
                HorizontalDivider(
                    modifier = Modifier.padding(start = 62.dp),
                    color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
                )
                SettingsRow(
                    icon = Icons.Filled.Home,
                    title = stringResource(R.string.help_more_website),
                    subtitle = websiteHost,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            if (!context.openWebPage(WebLinks.website)) {
                                Toast.makeText(
                                    context,
                                    R.string.error_no_browser,
                                    Toast.LENGTH_SHORT,
                                ).show()
                            }
                        }
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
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
