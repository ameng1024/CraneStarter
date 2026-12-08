package com.aurvis.crane.feature.feedback

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.aurvis.crane.R
import com.aurvis.crane.app.AppContainer
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.EmptyState
import com.aurvis.crane.core.design.PrimaryButton
import com.aurvis.crane.feature.demo.DemoHeader

/**
 * 意见反馈：描述 + 联系方式，提交走 `POST /api/v1/feedback`。
 * 成功后清空表单并提示，失败只提示重试，不丢用户已经写的内容。
 */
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
    var content by remember { mutableStateOf("") }
    var contact by remember { mutableStateOf("") }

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
                OutlinedTextField(
                    value = content,
                    onValueChange = { content = it },
                    modifier = Modifier.fillMaxWidth(),
                    label = { Text(stringResource(R.string.feedback_content_label)) },
                    placeholder = { Text(stringResource(R.string.feedback_content_hint)) },
                    minLines = 5,
                )
                OutlinedTextField(
                    value = contact,
                    onValueChange = { contact = it },
                    modifier = Modifier.fillMaxWidth().padding(top = 10.dp),
                    label = { Text(stringResource(R.string.feedback_contact_label)) },
                    placeholder = { Text(stringResource(R.string.feedback_contact_hint)) },
                    singleLine = true,
                )

                if (state.failed) {
                    Text(
                        text = stringResource(R.string.feedback_failed),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.error,
                        modifier = Modifier.padding(top = 10.dp),
                    )
                }

                PrimaryButton(
                    text = stringResource(
                        if (state.submitting) R.string.feedback_submitting else R.string.feedback_submit,
                    ),
                    onClick = { viewModel.submit(content, contact) },
                    modifier = Modifier.padding(top = 16.dp),
                    enabled = content.isNotBlank(),
                    loading = state.submitting,
                )
            }

            Text(
                text = stringResource(R.string.feedback_footer),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(horizontal = 4.dp),
            )
        }
    }
}
