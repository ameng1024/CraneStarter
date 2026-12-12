package com.aurvis.crane.core.design

import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color

/**
 * Material 的角色里没有 success / warning，取 Ant Design 的功能色 colorSuccess / colorWarning。
 * 浅色、深色各一份，由 [CraneTheme] 随明暗切换。
 */
data class StatusColors(
    val success: Color,
    val warning: Color,
)

val LightStatusColors = StatusColors(
    success = Color(0xFF52C41A), // colorSuccess
    warning = Color(0xFFFAAD14), // colorWarning
)

val DarkStatusColors = StatusColors(
    success = Color(0xFF49AA19), // colorSuccess
    warning = Color(0xFFD89614), // colorWarning
)

val LocalStatusColors = staticCompositionLocalOf { LightStatusColors }

val Success: Color
    @Composable
    @ReadOnlyComposable
    get() = LocalStatusColors.current.success

val Warning: Color
    @Composable
    @ReadOnlyComposable
    get() = LocalStatusColors.current.warning
