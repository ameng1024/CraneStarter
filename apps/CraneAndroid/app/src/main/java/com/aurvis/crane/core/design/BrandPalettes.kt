package com.aurvis.crane.core.design

import androidx.compose.ui.graphics.Color
import com.aurvis.crane.core.settings.AppThemeColor

/** 一个主题色在一种明暗模式下要用的几个色阶。 */
internal data class BrandPalette(
    val primary: Color,
    val onPrimary: Color,
    val container: Color,
    val onContainer: Color,
    val text: Color,
)

/** 同一个主题色的浅色、深色两套。 */
internal data class ThemeBrand(val light: BrandPalette, val dark: BrandPalette)

/**
 * 主题色的取值。色板和页面底色一样认 Ant Design：每个主色跑一遍
 * antd 6 `theme.getDesignToken({ token: { colorPrimary } })`（深色带 `darkAlgorithm`）。
 * - primary 是 colorPrimary，container 是 colorPrimaryBg；
 * - onContainer 从色板第 7 阶（深色第 5 阶）起，取第一个压在 container 上对比度到 4.5 的；
 * - 主色压白字对比度不到 3 的（青、绿、金、橙）把 onPrimary 换成深色；
 * - text 是当正文色用的品牌色，主色在页面上看不清时退到更清楚的一阶。
 *
 * 默认蓝的取值与 Theme.kt 里 LightColors / DarkColors 的品牌角色一致，改动时两处一起对。
 */
internal val BrandPalettes: Map<AppThemeColor, ThemeBrand> = mapOf(
    // blue #1677ff
    AppThemeColor.Blue to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFF1677FF),
            onPrimary = Color.White,
            container = Color(0xFFE6F4FF),
            onContainer = Color(0xFF0958D9),
            text = Color(0xFF1677FF),
        ),
        dark = BrandPalette(
            primary = Color(0xFF1668DC),
            onPrimary = Color.White,
            container = Color(0xFF15325B),
            onContainer = Color(0xFF65A9F3),
            text = Color(0xFF1668DC),
        ),
    ),
    // geekblue #2f54eb
    AppThemeColor.GeekBlue to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFF2F54EB),
            onPrimary = Color.White,
            container = Color(0xFFF0F5FF),
            onContainer = Color(0xFF1D39C4),
            text = Color(0xFF2F54EB),
        ),
        dark = BrandPalette(
            primary = Color(0xFF2B4ACB),
            onPrimary = Color.White,
            container = Color(0xFF1C2755),
            onContainer = Color(0xFF7F9EF3),
            text = Color(0xFF7F9EF3),
        ),
    ),
    // purple #722ed1
    AppThemeColor.Purple to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFF722ED1),
            onPrimary = Color.White,
            container = Color(0xFFF9F0FF),
            onContainer = Color(0xFF531DAB),
            text = Color(0xFF722ED1),
        ),
        dark = BrandPalette(
            primary = Color(0xFF642AB5),
            onPrimary = Color.White,
            container = Color(0xFF301C4D),
            onContainer = Color(0xFFAB7AE0),
            text = Color(0xFFAB7AE0),
        ),
    ),
    // magenta #eb2f96
    AppThemeColor.Magenta to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFFEB2F96),
            onPrimary = Color.White,
            container = Color(0xFFFFF0F6),
            onContainer = Color(0xFFC41D7F),
            text = Color(0xFFEB2F96),
        ),
        dark = BrandPalette(
            primary = Color(0xFFCB2B83),
            onPrimary = Color.White,
            container = Color(0xFF551C3B),
            onContainer = Color(0xFFF37FB7),
            text = Color(0xFFCB2B83),
        ),
    ),
    // cyan #13c2c2
    AppThemeColor.Cyan to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFF13C2C2),
            onPrimary = Color(0xFF141414),
            container = Color(0xFFE6FFFB),
            onContainer = Color(0xFF006D75),
            text = Color(0xFF006D75),
        ),
        dark = BrandPalette(
            primary = Color(0xFF13A8A8),
            onPrimary = Color(0xFF141414),
            container = Color(0xFF144848),
            onContainer = Color(0xFF58D1C9),
            text = Color(0xFF13A8A8),
        ),
    ),
    // green #52c41a
    AppThemeColor.Green to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFF52C41A),
            onPrimary = Color(0xFF141414),
            container = Color(0xFFF6FFED),
            onContainer = Color(0xFF237804),
            text = Color(0xFF237804),
        ),
        dark = BrandPalette(
            primary = Color(0xFF49AA19),
            onPrimary = Color(0xFF141414),
            container = Color(0xFF274916),
            onContainer = Color(0xFF8FD460),
            text = Color(0xFF49AA19),
        ),
    ),
    // gold #faad14
    AppThemeColor.Gold to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFFFAAD14),
            onPrimary = Color(0xFF141414),
            container = Color(0xFFFFFBE6),
            onContainer = Color(0xFF874D00),
            text = Color(0xFF874D00),
        ),
        dark = BrandPalette(
            primary = Color(0xFFD89614),
            onPrimary = Color(0xFF141414),
            container = Color(0xFF594214),
            onContainer = Color(0xFFF3CC62),
            text = Color(0xFFD89614),
        ),
    ),
    // orange #fa8c16
    AppThemeColor.Orange to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFFFA8C16),
            onPrimary = Color(0xFF141414),
            container = Color(0xFFFFF7E6),
            onContainer = Color(0xFFAD4E00),
            text = Color(0xFFAD4E00),
        ),
        dark = BrandPalette(
            primary = Color(0xFFD87A16),
            onPrimary = Color.White,
            container = Color(0xFF593815),
            onContainer = Color(0xFFF3B765),
            text = Color(0xFFD87A16),
        ),
    ),
    // red #f5222d
    AppThemeColor.Red to ThemeBrand(
        light = BrandPalette(
            primary = Color(0xFFF5222D),
            onPrimary = Color.White,
            container = Color(0xFFFFF1F0),
            onContainer = Color(0xFFCF1322),
            text = Color(0xFFF5222D),
        ),
        dark = BrandPalette(
            primary = Color(0xFFD32029),
            onPrimary = Color.White,
            container = Color(0xFF58181C),
            onContainer = Color(0xFFF37370),
            text = Color(0xFFD32029),
        ),
    ),
)

/** 主题色选择器里的小圆点，用浅色主色。 */
internal fun AppThemeColor.swatch(): Color = BrandPalettes.getValue(this).light.primary
