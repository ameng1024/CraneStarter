package com.aurvis.crane.feature.demo

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.aurvis.crane.R
import com.aurvis.crane.core.adaptive.Breakpoints
import com.aurvis.crane.core.adaptive.WindowBreakpoint
import com.aurvis.crane.core.adaptive.bp
import com.aurvis.crane.core.adaptive.windowBreakpoint
import com.aurvis.crane.core.adaptive.windowWidthDp
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.InfoRow
import com.aurvis.crane.core.design.SectionHeader
import com.aurvis.crane.core.design.StatusPill

/**
 * 屏幕适配示例：断点判断只看当前窗口宽度，不看设备型号。
 * 页面里所有随窗口变化的值都走 `bp()`，分屏拖动或转屏时 Compose 会重新取一次。
 */
@Composable
fun ScreenAdaptDemoScreen(
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val breakpoint = windowBreakpoint()
    val widthDp = windowWidthDp()
    val columns = bp(xs = 1, sm = 2, md = 3, lg = 4)
    val listColumns = bp(sm = 1, md = 2, lg = 2)
    val titleSize = bp(xs = 16, sm = 18, md = 24, lg = 28)

    DemoPage(
        title = stringResource(R.string.demo_screen_adapt_title),
        onBack = onBack,
        modifier = modifier,
    ) {
        BreakpointSummary(breakpoint = breakpoint, widthDp = widthDp)

        SectionHeader(stringResource(R.string.demo_screen_adapt_grid_section))
        CraneCard {
            Text(
                text = stringResource(R.string.demo_screen_adapt_grid_hint, columns),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Column(
                modifier = Modifier.fillMaxWidth(),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                (1..8).toList().chunked(columns).forEach { rowItems ->
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        rowItems.forEach { index ->
                            Box(
                                modifier = Modifier
                                    .weight(1f)
                                    .height(56.dp)
                                    .clip(RoundedCornerShape(12.dp))
                                    .background(MaterialTheme.colorScheme.secondaryContainer),
                                contentAlignment = Alignment.Center,
                            ) {
                                Text(
                                    text = index.toString(),
                                    style = MaterialTheme.typography.bodyMedium,
                                    color = MaterialTheme.colorScheme.onSecondaryContainer,
                                )
                            }
                        }
                        // 最后一行不足列数时补空位，保持每格等宽。
                        repeat(columns - rowItems.size) {
                            Box(modifier = Modifier.weight(1f))
                        }
                    }
                }
            }
        }

        SectionHeader(stringResource(R.string.demo_screen_adapt_list_section))
        CraneCard {
            Text(
                text = stringResource(R.string.demo_screen_adapt_list_hint, listColumns),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Column(
                modifier = Modifier.fillMaxWidth(),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                (1..4).toList().chunked(listColumns).forEach { rowItems ->
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        rowItems.forEach { index ->
                            Text(
                                text = stringResource(R.string.demo_screen_adapt_item, index),
                                modifier = Modifier
                                    .weight(1f)
                                    .clip(RoundedCornerShape(12.dp))
                                    .background(MaterialTheme.colorScheme.surfaceVariant)
                                    .padding(horizontal = 12.dp, vertical = 14.dp),
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                        repeat(listColumns - rowItems.size) {
                            Box(modifier = Modifier.weight(1f))
                        }
                    }
                }
            }
        }

        SectionHeader(stringResource(R.string.demo_screen_adapt_text_section))
        CraneCard {
            Text(
                text = stringResource(R.string.demo_screen_adapt_text_hint),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Text(
                text = stringResource(R.string.demo_screen_adapt_sample_text),
                fontSize = titleSize.sp,
                lineHeight = (titleSize * 1.3f).sp,
                color = MaterialTheme.colorScheme.onSurface,
            )
            Text(
                text = stringResource(
                    R.string.demo_screen_adapt_size_hint,
                    bp(xs = 80, sm = 80, md = 96, lg = 120),
                ),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Box(
                modifier = Modifier.fillMaxWidth(),
                contentAlignment = Alignment.Center,
            ) {
                Box(
                    modifier = Modifier
                        .size(bp(xs = 80.dp, sm = 80.dp, md = 96.dp, lg = 120.dp))
                        .clip(RoundedCornerShape(20.dp))
                        .background(MaterialTheme.colorScheme.primary.copy(alpha = 0.14f)),
                    contentAlignment = Alignment.Center,
                ) {
                    Text(
                        text = breakpoint.name,
                        style = MaterialTheme.typography.titleMedium,
                        color = MaterialTheme.colorScheme.primary,
                        textAlign = TextAlign.Center,
                    )
                }
            }
        }
    }
}

@Composable
private fun BreakpointSummary(breakpoint: WindowBreakpoint, widthDp: Int) {
    CraneCard {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Text(
                text = stringResource(R.string.demo_screen_adapt_current),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
            )
            StatusPill(
                text = breakpoint.name,
                tint = when (breakpoint) {
                    WindowBreakpoint.XS -> MaterialTheme.colorScheme.error
                    WindowBreakpoint.SM -> MaterialTheme.colorScheme.primary
                    WindowBreakpoint.MD -> MaterialTheme.colorScheme.secondary
                    WindowBreakpoint.LG -> MaterialTheme.colorScheme.tertiary
                },
            )
        }
        InfoRow(
            label = stringResource(R.string.demo_screen_adapt_window_width),
            value = stringResource(R.string.demo_screen_adapt_dp, widthDp),
            monospaced = true,
        )
        InfoRow(
            label = stringResource(R.string.demo_screen_adapt_rule),
            value = stringResource(
                R.string.demo_screen_adapt_rule_value,
                Breakpoints.XS_UPPER_BOUND,
                Breakpoints.SM_UPPER_BOUND,
                Breakpoints.MD_UPPER_BOUND,
            ),
        )
        Text(
            text = stringResource(R.string.demo_screen_adapt_note),
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}
