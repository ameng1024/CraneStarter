package com.aurvis.crane.core.design

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch

/** 底部单选弹层里的一个选项；[swatch] 非空时用色块和浅色外圈表示选择状态。 */
data class ChoiceOption<T>(val value: T, val label: String, val swatch: Color? = null)

/**
 * 底部单选弹层：拖动条、居中标题，下面一张白色卡片，每行一个选项，最右是单选点或色块。
 * 只在需要展示时才组合它。选中后先把弹层收起的动画播完，再把结果交给 [onSelect]，
 * 否则页面会直接闪没；点遮罩、下滑、按返回都走 [onDismiss]。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun <T> ChoiceSheet(
    title: String,
    options: List<ChoiceOption<T>>,
    selected: T?,
    onSelect: (T) -> Unit,
    onDismiss: () -> Unit,
) {
    val sheetState = rememberModalBottomSheetState()
    val scope = rememberCoroutineScope()
    val indicatorColor = MaterialTheme.colorScheme.onSurface.copy(alpha = 0.1f)

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        sheetState = sheetState,
        containerColor = MaterialTheme.colorScheme.background,
        shape = RoundedCornerShape(topStart = 16.dp, topEnd = 16.dp),
        dragHandle = {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(vertical = 16.dp),
                contentAlignment = Alignment.Center,
            ) {
                Box(
                    modifier = Modifier
                        .size(width = 40.dp, height = 4.dp)
                        .clip(RoundedCornerShape(2.dp))
                        .background(indicatorColor),
                )
            }
        },
    ) {
        Column(modifier = Modifier.padding(horizontal = 16.dp)) {
            Text(
                text = title,
                modifier = Modifier.fillMaxWidth(),
                style = MaterialTheme.typography.titleMedium,
                color = MaterialTheme.colorScheme.onBackground,
                textAlign = TextAlign.Center,
            )
            Spacer(modifier = Modifier.height(16.dp))

            CraneCard(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                contentPadding = PaddingValues(0.dp),
            ) {
                options.forEachIndexed { index, option ->
                    OptionRow(
                        option = option,
                        selected = option.value == selected,
                        onClick = {
                            scope.launch { sheetState.hide() }.invokeOnCompletion { onSelect(option.value) }
                        },
                    )
                    if (index < options.lastIndex) {
                        ListRowDivider()
                    }
                }
            }
            Spacer(modifier = Modifier.height(16.dp))
        }
    }
}

@Composable
private fun <T> OptionRow(option: ChoiceOption<T>, selected: Boolean, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .then(
                if (option.swatch == null) Modifier.clickable(onClick = onClick)
                else Modifier.selectable(selected = selected, role = Role.RadioButton, onClick = onClick),
            )
            .padding(horizontal = CraneSpacing.card, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            text = option.label,
            modifier = Modifier.weight(1f),
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurface,
        )
        val color = option.swatch
        if (color == null) {
            RadioButton(selected = selected, onClick = null)
        } else {
            Box(
                modifier = Modifier
                    .size(36.dp)
                    .clip(CircleShape)
                    .background(if (selected) color.copy(alpha = 0.18f) else Color.Transparent)
                    .padding(8.dp)
                    .clip(CircleShape)
                    .background(color),
            )
        }
    }
}
