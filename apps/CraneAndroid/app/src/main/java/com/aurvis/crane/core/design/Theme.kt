package com.aurvis.crane.core.design

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.remember
import androidx.compose.ui.graphics.Color
import com.aurvis.crane.core.settings.AppAppearance
import com.aurvis.crane.core.settings.AppThemeColor

/**
 * 配色取 Ant Design 的默认色系（antd 6 `theme.getDesignToken()` 的取值），按 Material 角色落位，行尾注释是对应的 token。
 * 页面是 colorBgLayout，卡片和弹层是白色容器色；分割线取 outlineVariant，outline 是输入框、描边按钮那一档。
 * 这里写的是默认蓝，品牌角色会在 [CraneTheme] 里按当前主题色覆盖，见 [BrandPalettes]。
 */
private val LightColors = lightColorScheme(
    primary = Color(0xFF1677FF), // colorPrimary
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFFE6F4FF), // colorPrimaryBg
    onPrimaryContainer = Color(0xFF0958D9), // colorPrimaryActive
    inversePrimary = Color(0xFF1668DC),
    secondary = Color(0xFF1677FF), // Ant Design 的 info 与主色同色
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFFE6F4FF), // colorInfoBg
    onSecondaryContainer = Color(0xFF0958D9),
    tertiary = Color(0xFF722ED1), // Ant Design 没有第三个强调色，取预设色板的 purple-6
    onTertiary = Color(0xFFFFFFFF),
    tertiaryContainer = Color(0xFFF9F0FF), // purple-1
    onTertiaryContainer = Color(0xFF531DAB), // purple-7
    background = Color(0xFFF5F5F5), // colorBgLayout
    onBackground = Color(0xFF1F1F1F), // colorText rgba(0,0,0,0.88)
    surface = Color(0xFFFFFFFF), // colorBgContainer
    onSurface = Color(0xFF1F1F1F),
    surfaceVariant = Color(0xFFF0F0F0), // gray-4
    onSurfaceVariant = Color(0xFF595959), // colorTextSecondary rgba(0,0,0,0.65)
    outline = Color(0xFFD9D9D9), // colorBorder
    outlineVariant = Color(0xFFF0F0F0), // colorBorderSecondary
    error = Color(0xFFFF4D4F), // colorError
    onError = Color(0xFFFFFFFF),
    errorContainer = Color(0xFFFFF2F0), // colorErrorBg
    onErrorContainer = Color(0xFFCF1322), // red-7
    inverseSurface = Color(0xFF1F1F1F), // 深色主题的 colorBgElevated
    inverseOnSurface = Color(0xFFDBDBDB),
    surfaceBright = Color(0xFFFFFFFF),
    surfaceDim = Color(0xFFF5F5F5),
    surfaceContainerLowest = Color(0xFFFFFFFF),
    surfaceContainerLow = Color(0xFFFFFFFF),
    surfaceContainer = Color(0xFFFFFFFF),
    surfaceContainerHigh = Color(0xFFFFFFFF), // colorBgElevated，浮层靠投影分层
    surfaceContainerHighest = Color(0xFFF0F0F0), // gray-4
)

private val DarkColors = darkColorScheme(
    primary = Color(0xFF1668DC), // colorPrimary
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFF15325B), // colorPrimaryBg
    onPrimaryContainer = Color(0xFF65A9F3), // blue-8
    inversePrimary = Color(0xFF1677FF),
    secondary = Color(0xFF1668DC),
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFF111A2C), // colorInfoBg
    onSecondaryContainer = Color(0xFF65A9F3),
    tertiary = Color(0xFF854ECA), // purple-7
    onTertiary = Color(0xFFFFFFFF),
    tertiaryContainer = Color(0xFF1A1325), // purple-1
    onTertiaryContainer = Color(0xFFAB7AE0), // purple-8
    background = Color(0xFF000000), // colorBgLayout
    onBackground = Color(0xFFD9D9D9), // colorText rgba(255,255,255,0.85)
    surface = Color(0xFF141414), // colorBgContainer
    onSurface = Color(0xFFDBDBDB),
    surfaceVariant = Color(0xFF1F1F1F), // gray-10
    onSurfaceVariant = Color(0xFFADADAD), // colorTextSecondary rgba(255,255,255,0.65)
    outline = Color(0xFF424242), // colorBorder
    outlineVariant = Color(0xFF303030), // colorBorderSecondary
    error = Color(0xFFDC4446), // colorError
    onError = Color(0xFFFFFFFF),
    errorContainer = Color(0xFF2C1618), // colorErrorBg
    onErrorContainer = Color(0xFFFF7875), // colorErrorHover
    inverseSurface = Color(0xFFFFFFFF), // 浅色主题的 colorBgContainer
    inverseOnSurface = Color(0xFF1F1F1F),
    surfaceBright = Color(0xFF262626),
    surfaceDim = Color(0xFF000000),
    surfaceContainerLowest = Color(0xFF000000),
    surfaceContainerLow = Color(0xFF141414),
    surfaceContainer = Color(0xFF141414),
    surfaceContainerHigh = Color(0xFF1F1F1F), // colorBgElevated
    surfaceContainerHighest = Color(0xFF262626), // colorFillTertiary
)

@Composable
fun CraneTheme(
    appearance: AppAppearance = AppAppearance.System,
    themeColor: AppThemeColor = AppThemeColor.Blue,
    content: @Composable () -> Unit,
) {
    val darkTheme = when (appearance) {
        AppAppearance.System -> isSystemInDarkTheme()
        AppAppearance.Light -> false
        AppAppearance.Dark -> true
    }

    // 品牌角色跟着主题色走，中性色、功能色不随主题色变
    val brand = BrandPalettes.getValue(themeColor)
    val current = if (darkTheme) brand.dark else brand.light
    val inverse = if (darkTheme) brand.light else brand.dark
    val colorScheme = remember(darkTheme, current, inverse) {
        (if (darkTheme) DarkColors else LightColors).copy(
            primary = current.primary,
            onPrimary = current.onPrimary,
            primaryContainer = current.container,
            onPrimaryContainer = current.onContainer,
            inversePrimary = inverse.primary,
            // 链接、选中态这些拿品牌色当正文用的地方走 secondary，取看得清的那一阶
            secondary = current.text,
            onSecondary = if (current.text == current.primary) current.onPrimary else Color.White,
            secondaryContainer = current.container,
            onSecondaryContainer = current.onContainer,
        )
    }

    CompositionLocalProvider(
        LocalStatusColors provides if (darkTheme) DarkStatusColors else LightStatusColors,
    ) {
        MaterialTheme(
            colorScheme = colorScheme,
            typography = CraneTypography,
            shapes = CraneShapes,
            content = content,
        )
    }
}
