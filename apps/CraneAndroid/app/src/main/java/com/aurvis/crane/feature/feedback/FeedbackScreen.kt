package com.aurvis.crane.feature.feedback

import android.widget.Toast
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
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
import com.aurvis.crane.core.design.EmptyState
import com.aurvis.crane.core.design.PrimaryButton
import com.aurvis.crane.core.web.openMail
import com.aurvis.crane.feature.demo.DemoHeader

/**
 * 意见反馈：类型 + 描述 + 联系方式，提交走 `POST /api/v1/feedback`。
 * 成功后清空表单；失败保留内容并给两条退路——重试，或者改用系统邮件发出去。
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun FeedbackScreen(
    container: AppContainer,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val viewModel: FeedbackViewModel = viewModel(
        factory = viewModelFactory {
            initializer { FeedbackViewModel(FeedbackRepository(container.api)) }
        }
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    var kind by remember { mutableStateOf(FeedbackKind.Suggestion) }
    var content by remember { mutableStateOf("") }
    var contact by remember { mutableStateOf("") }

    val version = container.config.versionDescription
    val length = content.codePointCount(0, content.length)
    val tooLong = length > FeedbackRepository.MAX_CONTENT_CHARS
    val canSubmit = length >= FeedbackRepository.MIN_CONTENT_CHARS && !tooLong

    val mailSubject = stringResource(R.string.help_mail_subject)
    val mailTemplate = stringResource(R.string.feedback_mail_template, version, "Android")

    fun sendByMail() {
        val body = if (content.isBlank()) {
            mailTemplate
        } else {
            content.trim() + "\n\n——\n${AppConfig.appName} $version · Android"
        }
        if (!context.openMail(container.config.supportEmail, mailSubject, body)) {
            Toast.makeText(context, R.string.error_no_mail_app, Toast.LENGTH_SHORT).show()
        }
    }

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 8.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(CraneSpacing.section),
    ) {
        DemoHeader(title = stringResource(R.string.feedback_title), onBack = onBack)

        if (state.submitted) {
            CraneCard {
                EmptyState(
                    icon = Icons.Filled.CheckCircle,
                    title = stringResource(R.string.feedback_success_title),
                    message = stringResource(R.string.feedback_success_message),
                )
                PrimaryButton(
                    text = stringResource(R.string.feedback_again),
                    onClick = {
                        content = ""
                        contact = ""
                        kind = FeedbackKind.Suggestion
                        viewModel.reset()
                    },
                )
            }
        } else {
            Text(
                text = stringResource(R.string.feedback_intro),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(horizontal = 4.dp),
            )

            CraneCard {
                Text(
                    text = stringResource(R.string.feedback_kind_label),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                FlowRow(
                    modifier = Modifier.fillMaxWidth().padding(top = 6.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    FeedbackKind.entries.forEach { item ->
                        FilterChip(
                            selected = kind == item,
                            onClick = { kind = item },
                            label = { Text(stringResource(item.labelRes)) },
                        )
                    }
                }

                OutlinedTextField(
                    value = content,
                    onValueChange = { content = it },
                    modifier = Modifier.fillMaxWidth().padding(top = 12.dp),
                    label = { Text(stringResource(R.string.feedback_content_label)) },
                    placeholder = { Text(stringResource(R.string.feedback_content_hint)) },
                    minLines = 5,
                    isError = tooLong,
                    supportingText = {
                        Text(
                            stringResource(
                                R.string.feedback_counter,
                                length,
                                FeedbackRepository.MAX_CONTENT_CHARS,
                            ),
                        )
                    },
                )
                OutlinedTextField(
                    value = contact,
                    onValueChange = { contact = it },
                    modifier = Modifier.fillMaxWidth().padding(top = 4.dp),
                    label = { Text(stringResource(R.string.feedback_contact_label)) },
                    placeholder = { Text(stringResource(R.string.feedback_contact_hint)) },
                    singleLine = true,
                )

                Text(
                    text = stringResource(R.string.feedback_rule_hint),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(top = 8.dp),
                )

                if (state.failed) {
                    Text(
                        text = state.errorDetail ?: stringResource(R.string.feedback_failed),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.error,
                        modifier = Modifier.padding(top = 12.dp),
                    )
                    Text(
                        text = stringResource(R.string.feedback_mail_hint, container.config.supportEmail),
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(top = 4.dp),
                    )
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(top = 2.dp),
                        horizontalArrangement = Arrangement.spacedBy(4.dp),
                    ) {
                        TextButton(onClick = { viewModel.submit(kind, content, contact) }) {
                            Text(stringResource(R.string.feedback_retry))
                        }
                        TextButton(onClick = { sendByMail() }) {
                            Text(stringResource(R.string.feedback_mail_send))
                        }
                    }
                }

                PrimaryButton(
                    text = stringResource(
                        if (state.submitting) R.string.feedback_submitting else R.string.feedback_submit,
                    ),
                    onClick = { viewModel.submit(kind, content, contact) },
                    modifier = Modifier.padding(top = 16.dp),
                    enabled = canSubmit,
                    loading = state.submitting,
                )
            }
        }
    }
}
