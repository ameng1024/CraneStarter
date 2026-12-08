package com.aurvis.crane.core.adaptive

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** 断点换算与取值回退规则。 */
class BreakpointsTest {
    @Test
    fun mapsWidthToBreakpoint() {
        assertEquals(WindowBreakpoint.XS, Breakpoints.ofWidthDp(319))
        assertEquals(WindowBreakpoint.SM, Breakpoints.ofWidthDp(320))
        assertEquals(WindowBreakpoint.SM, Breakpoints.ofWidthDp(599))
        assertEquals(WindowBreakpoint.MD, Breakpoints.ofWidthDp(600))
        assertEquals(WindowBreakpoint.MD, Breakpoints.ofWidthDp(839))
        assertEquals(WindowBreakpoint.LG, Breakpoints.ofWidthDp(840))
    }

    @Test
    fun usesExactMatchFirst() {
        assertEquals(3, resolveBreakpointValue(WindowBreakpoint.MD, xs = 1, sm = 2, md = 3, lg = 4))
    }

    @Test
    fun fallsBackToSmallerBreakpoint() {
        assertEquals(2, resolveBreakpointValue(WindowBreakpoint.MD, xs = 1, sm = 2, lg = 4))
    }

    @Test
    fun fallsBackToLargerBreakpointWhenNoSmallerValue() {
        assertEquals(2, resolveBreakpointValue(WindowBreakpoint.XS, sm = 2, lg = 4))
    }

    @Test
    fun largerBreakpointBeatsDefaultValue() {
        // 顺序是「当前档 → 更小档 → 更大档 → 默认值」，所以 XS 会先拿到 LG 的值。
        assertEquals(4, resolveBreakpointValue(WindowBreakpoint.XS, lg = 4, defaultValue = 9))
    }

    @Test
    fun defaultValueIsUsedWhenNoBreakpointIsGiven() {
        assertEquals(9, resolveBreakpointValue(WindowBreakpoint.MD, defaultValue = 9))
    }

    @Test(expected = IllegalArgumentException::class)
    fun throwsWhenEverythingIsEmpty() {
        resolveBreakpointValue<Int>(WindowBreakpoint.SM)
    }

    @Test
    fun deepLinkFreeBreakpointSizes() {
        assertTrue(Breakpoints.XS_UPPER_BOUND < Breakpoints.SM_UPPER_BOUND)
        assertTrue(Breakpoints.SM_UPPER_BOUND < Breakpoints.MD_UPPER_BOUND)
        assertFalse(Breakpoints.ofWidthDp(0) == WindowBreakpoint.LG)
    }
}
