package com.aurvis.crane.core.adaptive

import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.platform.LocalConfiguration

/**
 * 窗口宽度断点：XS / SM / MD / LG 四档。
 * 判断依据是应用当前窗口宽度（dp），不是设备型号；分屏、横屏、折叠屏都会在运行期间切换断点。
 */
enum class WindowBreakpoint { XS, SM, MD, LG }

object Breakpoints {
    /** 极窄窗口：小型浮动窗口、极窄分屏。 */
    const val XS_UPPER_BOUND = 320

    /** Material 3 的 Medium 下限。 */
    const val SM_UPPER_BOUND = 600

    /** Material 3 的 Expanded 下限。 */
    const val MD_UPPER_BOUND = 840

    fun ofWidthDp(widthDp: Int): WindowBreakpoint = when {
        widthDp < XS_UPPER_BOUND -> WindowBreakpoint.XS
        widthDp < SM_UPPER_BOUND -> WindowBreakpoint.SM
        widthDp < MD_UPPER_BOUND -> WindowBreakpoint.MD
        else -> WindowBreakpoint.LG
    }
}

/** 当前窗口宽度（dp）。窗口尺寸变化时 Compose 会重新读取。 */
@Composable
@ReadOnlyComposable
fun windowWidthDp(): Int = LocalConfiguration.current.screenWidthDp

@Composable
@ReadOnlyComposable
fun windowBreakpoint(): WindowBreakpoint = Breakpoints.ofWidthDp(windowWidthDp())

@Composable
@ReadOnlyComposable
fun isXS(): Boolean = windowBreakpoint() == WindowBreakpoint.XS

@Composable
@ReadOnlyComposable
fun isSM(): Boolean = windowBreakpoint() == WindowBreakpoint.SM

@Composable
@ReadOnlyComposable
fun isMD(): Boolean = windowBreakpoint() == WindowBreakpoint.MD

@Composable
@ReadOnlyComposable
fun isLG(): Boolean = windowBreakpoint() == WindowBreakpoint.LG

/**
 * 断点取值：当前档有值就用当前档；没有就向更小档找，再向更大档找；最后用 [defaultValue]。
 * 全部为空直接抛错，避免页面静默拿到空值。
 */
fun <T> resolveBreakpointValue(
    breakpoint: WindowBreakpoint,
    xs: T? = null,
    sm: T? = null,
    md: T? = null,
    lg: T? = null,
    defaultValue: T? = null,
): T {
    val ordered = listOf(xs, sm, md, lg)
    ordered[breakpoint.ordinal]?.let { return it }

    for (index in breakpoint.ordinal - 1 downTo 0) {
        ordered[index]?.let { return it }
    }
    for (index in breakpoint.ordinal + 1..ordered.lastIndex) {
        ordered[index]?.let { return it }
    }
    defaultValue?.let { return it }
    ordered.firstOrNull { it != null }?.let { return it }

    throw IllegalArgumentException("断点取值不能全为空，请至少提供一个档位的值")
}

/** 按当前窗口断点取值，用法：`bp(xs = 1, sm = 2, md = 3, lg = 4)`。 */
@Composable
@ReadOnlyComposable
fun <T> bp(
    xs: T? = null,
    sm: T? = null,
    md: T? = null,
    lg: T? = null,
    defaultValue: T? = null,
): T = resolveBreakpointValue(windowBreakpoint(), xs, sm, md, lg, defaultValue)
