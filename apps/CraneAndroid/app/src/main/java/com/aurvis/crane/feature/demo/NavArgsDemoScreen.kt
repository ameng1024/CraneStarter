package com.aurvis.crane.feature.demo

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.PrimaryButton

/**
 * 带参跳转示例：参数写在路由类里，页面只接收已经解析好的值。
 */
@Composable
fun NavArgsDemoScreen(
    source: String,
    step: Int,
    onBack: () -> Unit,
    onNext: (Int) -> Unit,
    modifier: Modifier = Modifier,
) {
    DemoPage(title = stringResource(R.string.demo_nav_args_title), onBack = onBack, modifier = modifier) {
        CraneCard {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                InfoRow(stringResource(R.string.demo_nav_args_source), source)
                InfoRow(stringResource(R.string.demo_nav_args_step), step.toString())
            }
        }

        PrimaryButton(
            text = stringResource(R.string.demo_nav_args_next),
            onClick = { onNext(step + 1) },
        )
    }
}

/**
 * 结果回传示例：选一个值，返回上一页时由调用方接收。
 */
@Composable
fun NavResultDemoScreen(
    onBack: () -> Unit,
    onPick: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    DemoPage(title = stringResource(R.string.demo_nav_result_title), onBack = onBack, modifier = modifier) {
        CraneCard {
            Text(
                text = stringResource(R.string.demo_nav_result_hint),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            listOf("A", "B", "C").forEach { value ->
                OutlinedButton(
                    onClick = { onPick(value) },
                    modifier = Modifier.fillMaxWidth().padding(top = 10.dp),
                ) {
                    Text(stringResource(R.string.demo_nav_result_option, value))
                }
            }
        }
    }
}
