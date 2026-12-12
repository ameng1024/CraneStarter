package com.aurvis.crane.core.design

import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Shapes
import androidx.compose.ui.unit.dp

/**
 * Material 3 的形状阶梯：卡片和填充式输入区 medium，胶囊标签和图标底 small，菜单 extraSmall，对话框 extraLarge。
 * 按钮、胶囊这类全圆角直接用 `CircleShape`。自定义组件取这里的档位，不写死圆角数值。
 */
val CraneShapes = Shapes(
    extraSmall = RoundedCornerShape(4.dp),
    small = RoundedCornerShape(8.dp),
    medium = RoundedCornerShape(12.dp),
    large = RoundedCornerShape(16.dp),
    extraLarge = RoundedCornerShape(28.dp),
)
