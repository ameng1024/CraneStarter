package com.novlearn.crane.core.design

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import com.novlearn.crane.core.settings.AppAppearance

private val LightColors = lightColorScheme(
    primary = Cinnabar,
    onPrimary = SurfaceLight,
    primaryContainer = CinnabarSoft,
    onPrimaryContainer = CinnabarDeep,
    secondary = Pine,
    onSecondary = Color.White,
    secondaryContainer = PineSoft,
    onSecondaryContainer = PineDeep,
    background = Paper,
    onBackground = Ink,
    surface = SurfaceLight,
    onSurface = Ink,
    surfaceVariant = PaperDeep,
    onSurfaceVariant = InkMuted,
    outline = Line,
    error = Danger,
)

private val DarkColors = darkColorScheme(
    primary = CinnabarLight,
    onPrimary = Color(0xFF1A1210),
    primaryContainer = Color(0xFF4A2420),
    onPrimaryContainer = Color(0xFFF6C9BF),
    secondary = PineLight,
    onSecondary = Color(0xFF10201F),
    secondaryContainer = Color(0xFF243433),
    onSecondaryContainer = Color(0xFFC3E3DF),
    background = Color(0xFF131416),
    onBackground = DarkText,
    surface = DarkSurface,
    onSurface = DarkText,
    surfaceVariant = DarkSurfaceMuted,
    onSurfaceVariant = DarkTextMuted,
    outline = DarkLine,
    error = Color(0xFFEE8B8B),
)

@Composable
fun CraneTheme(
    appearance: AppAppearance = AppAppearance.System,
    content: @Composable () -> Unit,
) {
    val darkTheme = when (appearance) {
        AppAppearance.System -> isSystemInDarkTheme()
        AppAppearance.Light -> false
        AppAppearance.Dark -> true
    }

    MaterialTheme(
        colorScheme = if (darkTheme) DarkColors else LightColors,
        typography = CraneTypography,
        content = content,
    )
}
