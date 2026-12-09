package com.aurvis.crane.feature.about

import android.widget.Toast
import androidx.compose.foundation.Image
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Create
import androidx.compose.material.icons.filled.Build
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Share
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Email
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.DocumentRow
import com.aurvis.crane.core.design.SectionHeader
import com.aurvis.crane.core.design.SettingsRow
import com.aurvis.crane.core.design.Success
import com.aurvis.crane.core.design.Warning
import com.aurvis.crane.core.store.StoreReview
import com.aurvis.crane.core.web.WebLinks
import com.aurvis.crane.core.web.openMail
import com.aurvis.crane.core.web.openWebPage
import com.aurvis.crane.feature.demo.DemoHeader

/** 合规文件图标，顺序与 WebLinks.legalDocuments 一一对应。 */
private val documentIcons = listOf(
    Icons.Filled.Create, // 用户协议
    Icons.Filled.Lock, // 隐私政策
    Icons.Filled.Star, // 会员服务协议
    Icons.Filled.Person, // 已收集个人信息清单
    Icons.Filled.Share, // 第三方信息共享清单
    Icons.Filled.Settings, // 应用权限说明
    Icons.Filled.Build, // 开源软件声明
)

/**
 * 关于我们：品牌信息、支持入口（官网 / 邮件 / 反馈 / 好评）与全部合规文件。
 * 协议正文只维护在官网，App 里点开会用浏览器打开对应页面。
 */
@Composable
fun AboutScreen(
    config: AppConfig,
    onOpenFeedback: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    val websiteHost = WebLinks.website.removePrefix("https://").removeSuffix("/")
    val mailSubject = stringResource(R.string.help_mail_subject)
    val mailBody = stringResource(
        R.string.feedback_mail_template,
        config.versionDescription,
        "Android",
    )

    fun failureHint() {
        Toast.makeText(context, R.string.error_no_browser, Toast.LENGTH_SHORT).show()
    }

    fun mailFailureHint() {
        Toast.makeText(context, R.string.error_no_mail_app, Toast.LENGTH_SHORT).show()
    }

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

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.about_section_support))

            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                SettingsRow(
                    icon = Icons.Filled.Star,
                    title = stringResource(R.string.about_rate_us),
                    subtitle = stringResource(R.string.about_rate_hint),
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            if (!StoreReview.open(context)) {
                                Toast.makeText(context, R.string.error_no_app_store, Toast.LENGTH_SHORT).show()
                            }
                        }
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                )
                RowDivider()
                SettingsRow(
                    icon = Icons.Filled.Home,
                    title = stringResource(R.string.about_website),
                    subtitle = websiteHost,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            if (!context.openWebPage(WebLinks.website)) failureHint()
                        }
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                )
                RowDivider()
                SettingsRow(
                    icon = Icons.Filled.Email,
                    title = stringResource(R.string.about_email),
                    subtitle = config.supportEmail,
                    tint = Warning,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            if (!context.openMail(config.supportEmail, mailSubject, mailBody)) {
                                mailFailureHint()
                            }
                        }
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                )
                RowDivider()
                SettingsRow(
                    icon = Icons.Filled.Edit,
                    title = stringResource(R.string.profile_service_feedback),
                    subtitle = stringResource(R.string.about_feedback_hint),
                    tint = Success,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable(onClick = onOpenFeedback)
                        .padding(horizontal = CraneSpacing.card, vertical = 12.dp),
                )
            }
        }

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionHeader(stringResource(R.string.about_section_legal))

            CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
                val documents = WebLinks.legalDocuments
                documents.forEachIndexed { index, document ->
                    DocumentRow(
                        icon = documentIcons.getOrNull(index),
                        iconTint = when (index) {
                            1, 5 -> Success
                            2, 4 -> Warning
                            else -> MaterialTheme.colorScheme.secondary
                        },
                        title = stringResource(document.titleRes),
                        onClick = {
                            if (!context.openWebPage(WebLinks.legalUrl(document))) failureHint()
                        },
                    )
                    if (index < documents.lastIndex) {
                        RowDivider(start = 62.dp)
                    }
                }
            }
        }

        Column(
            modifier = Modifier.fillMaxWidth(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(2.dp),
        ) {
            FilingLine(
                text = AppConfig.icpLicense,
                onClick = { if (!context.openWebPage(WebLinks.icpQuery)) failureHint() },
            )
            FilingLine(
                text = AppConfig.policeRecord,
                onClick = { if (!context.openWebPage(WebLinks.policeQuery)) failureHint() },
            )
            Text(
                text = stringResource(R.string.about_copyright, AppConfig.copyright),
                modifier = Modifier.padding(top = 6.dp),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f),
                textAlign = TextAlign.Center,
            )
        }
    }
}

@Composable
private fun RowDivider(start: androidx.compose.ui.unit.Dp = 62.dp) {
    HorizontalDivider(
        modifier = Modifier.padding(start = start),
        color = MaterialTheme.colorScheme.outline.copy(alpha = 0.55f),
    )
}

/** 备案号一行，点击去官方查询页；灰度过低，做成可点也没抢视觉。 */
@Composable
private fun FilingLine(text: String, onClick: () -> Unit) {
    Text(
        text = text,
        style = MaterialTheme.typography.labelSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f),
        textAlign = TextAlign.Center,
        modifier = Modifier
            .clip(RoundedCornerShape(6.dp))
            .clickable(onClick = onClick)
            .padding(horizontal = 8.dp, vertical = 3.dp),
    )
}
