package com.aurvis.crane.feature.guide

import androidx.activity.compose.BackHandler
import androidx.annotation.StringRes
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.slideInVertically
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Button
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.aurvis.crane.R
import kotlinx.coroutines.launch

/**
 * 首次启动的引导页：左右翻四页，右上角随时可以跳过，翻到最后一页按钮变成「开始使用」。
 * 看完或跳过都算完成，由调用方记下来。
 */
@Composable
fun GuideScreen(onFinished: () -> Unit, modifier: Modifier = Modifier) {
    val pagerState = rememberPagerState { GuideStep.entries.size }
    val currentPage = pagerState.currentPage
    val isLastPage = currentPage == GuideStep.entries.lastIndex
    val scope = rememberCoroutineScope()

    // 盖在主界面上时返回键等于跳过，不能漏到下层去
    BackHandler { onFinished() }

    val buttonWidth by animateDpAsState(
        targetValue = if (isLastPage) 184.dp else 136.dp,
        animationSpec = tween(durationMillis = 300),
        label = "guide_button_width",
    )

    Box(
        modifier = modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.surface),
    ) {
        TextButton(
            onClick = onFinished,
            modifier = Modifier
                .align(Alignment.TopEnd)
                .statusBarsPadding()
                .padding(horizontal = 20.dp, vertical = 12.dp),
        ) {
            Text(
                text = stringResource(R.string.guide_skip),
                style = MaterialTheme.typography.labelLarge,
            )
        }

        Column(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .navigationBarsPadding()
                .padding(top = 56.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            HorizontalPager(
                state = pagerState,
                modifier = Modifier
                    .fillMaxWidth()
                    .weight(1f),
                contentPadding = PaddingValues(horizontal = 40.dp),
                pageSpacing = 40.dp,
            ) { page ->
                GuidePageContent(step = GuideStep.entries[page], current = page == currentPage)
            }

            PageIndicator(
                pageCount = GuideStep.entries.size,
                currentPage = currentPage,
                modifier = Modifier.padding(vertical = 24.dp),
            )

            Button(
                onClick = {
                    if (isLastPage) {
                        onFinished()
                    } else {
                        scope.launch { pagerState.animateScrollToPage(currentPage + 1) }
                    }
                },
                modifier = Modifier
                    .padding(bottom = 48.dp)
                    .width(buttonWidth),
            ) {
                Text(
                    text = stringResource(if (isLastPage) R.string.guide_start else R.string.guide_continue),
                    maxLines = 1,
                )
            }
        }
    }
}

/** 一页的内容。翻到这一页时才入场：相邻页在变成当前页之前是空白的，不会在滑动时突然出现。 */
@Composable
private fun GuidePageContent(step: GuideStep, current: Boolean) {
    AnimatedVisibility(
        visible = current,
        modifier = Modifier.fillMaxSize(),
        enter = fadeIn(tween(durationMillis = 350)) +
            slideInVertically(tween(durationMillis = 350)) { it / 12 },
    ) {
        Column(
            modifier = Modifier.fillMaxSize(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center,
        ) {
            GuideIllustration(step)
            Spacer(modifier = Modifier.height(48.dp))
            Text(
                text = stringResource(step.titleRes),
                style = MaterialTheme.typography.headlineMedium,
                color = MaterialTheme.colorScheme.onSurface,
                textAlign = TextAlign.Center,
            )
            Spacer(modifier = Modifier.height(16.dp))
            Text(
                text = stringResource(step.descriptionRes),
                style = MaterialTheme.typography.bodyLarge,
                lineHeight = 26.sp,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                textAlign = TextAlign.Center,
                modifier = Modifier.fillMaxWidth(),
            )
        }
    }
}

/** 页码指示条：当前页拉长。 */
@Composable
private fun PageIndicator(pageCount: Int, currentPage: Int, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        repeat(pageCount) { index ->
            val selected = index == currentPage
            val width by animateDpAsState(
                targetValue = if (selected) 24.dp else 8.dp,
                animationSpec = tween(durationMillis = 300),
                label = "guide_indicator_width",
            )
            Box(
                modifier = Modifier
                    .width(width)
                    .height(8.dp)
                    .background(
                        color = MaterialTheme.colorScheme.primary.copy(alpha = if (selected) 1f else 0.3f),
                        shape = CircleShape,
                    ),
            )
        }
    }
}

/** 插图：四页共用一层淡色圆底，图形跟着主题色走。 */
@Composable
private fun GuideIllustration(step: GuideStep, modifier: Modifier = Modifier) {
    val colors = MaterialTheme.colorScheme
    Canvas(
        modifier = modifier
            .size(220.dp)
            .background(colors.primaryContainer.copy(alpha = 0.6f), CircleShape),
    ) {
        when (step) {
            GuideStep.Platforms -> drawPlatforms(colors)
            GuideStep.Screens -> drawScreens(colors)
            GuideStep.RealApis -> drawRealApis(colors)
            GuideStep.Appearance -> drawAppearance(colors)
        }
    }
}

/** 三台设备并排，中间那台填了主题色：Android、iOS、鸿蒙用的是同一套设计。 */
private fun DrawScope.drawPlatforms(colors: ColorScheme) {
    val unit = size.minDimension
    val stroke = unit * 0.03f
    val deviceWidth = unit * 0.2f
    val corner = CornerRadius(deviceWidth * 0.32f)
    val sideHeight = unit * 0.44f
    val midHeight = unit * 0.6f
    val gap = unit * 0.1f
    val left = (size.width - (deviceWidth * 3 + gap * 2)) / 2
    val centerY = size.height / 2
    val outline = colors.onPrimaryContainer.copy(alpha = 0.4f)

    drawRoundRect(
        color = outline,
        topLeft = Offset(left, centerY - sideHeight / 2),
        size = Size(deviceWidth, sideHeight),
        cornerRadius = corner,
        style = Stroke(stroke),
    )
    val middleLeft = left + deviceWidth + gap
    drawRoundRect(
        color = colors.primary,
        topLeft = Offset(middleLeft, centerY - midHeight / 2),
        size = Size(deviceWidth, midHeight),
        cornerRadius = corner,
    )
    // 中间那台屏幕上的两行内容
    val lineStart = middleLeft + deviceWidth * 0.25f
    val lineEnd = middleLeft + deviceWidth * 0.75f
    drawLine(
        colors.onPrimary,
        Offset(lineStart, centerY - midHeight * 0.16f),
        Offset(lineEnd, centerY - midHeight * 0.16f),
        stroke,
        StrokeCap.Round,
    )
    drawLine(
        colors.onPrimary,
        Offset(lineStart, centerY + midHeight * 0.06f),
        Offset(lineStart + (lineEnd - lineStart) * 0.6f, centerY + midHeight * 0.06f),
        stroke,
        StrokeCap.Round,
    )
    drawRoundRect(
        color = outline,
        topLeft = Offset(middleLeft + deviceWidth + gap, centerY - sideHeight / 2),
        size = Size(deviceWidth, sideHeight),
        cornerRadius = corner,
        style = Stroke(stroke),
    )
}

/** 四块卡片：第一块填色打勾，其余三块是线框。登录、账号、设置这些现成的页面拿来就能用。 */
private fun DrawScope.drawScreens(colors: ColorScheme) {
    val unit = size.minDimension
    val stroke = unit * 0.03f
    val tile = unit * 0.3f
    val gap = unit * 0.08f
    val left = (size.width - (tile * 2 + gap)) / 2
    val top = (size.height - (tile * 2 + gap)) / 2
    val corner = CornerRadius(tile * 0.28f)
    val soft = colors.onPrimaryContainer.copy(alpha = 0.35f)
    val origins = listOf(
        Offset(left, top),
        Offset(left + tile + gap, top),
        Offset(left, top + tile + gap),
        Offset(left + tile + gap, top + tile + gap),
    )

    drawRoundRect(colors.primary, origins[0], Size(tile, tile), corner)
    // 对勾
    val checkStroke = stroke * 0.9f
    drawLine(
        colors.onPrimary,
        Offset(left + tile * 0.28f, top + tile * 0.52f),
        Offset(left + tile * 0.44f, top + tile * 0.68f),
        checkStroke,
        StrokeCap.Round,
    )
    drawLine(
        colors.onPrimary,
        Offset(left + tile * 0.44f, top + tile * 0.68f),
        Offset(left + tile * 0.74f, top + tile * 0.32f),
        checkStroke,
        StrokeCap.Round,
    )

    origins.drop(1).forEach { origin ->
        drawRoundRect(soft, origin, Size(tile, tile), corner, style = Stroke(stroke))
    }
    // 第二块是列表，第三块是头像加一行，第四块是开关
    val lineStroke = stroke * 0.8f
    repeat(3) { index ->
        val y = origins[1].y + tile * (0.3f + index * 0.2f)
        drawLine(
            soft,
            Offset(origins[1].x + tile * 0.25f, y),
            Offset(origins[1].x + tile * 0.75f, y),
            lineStroke,
            StrokeCap.Round,
        )
    }
    drawCircle(soft, radius = tile * 0.12f, center = Offset(origins[2].x + tile * 0.32f, origins[2].y + tile * 0.5f))
    drawLine(
        soft,
        Offset(origins[2].x + tile * 0.5f, origins[2].y + tile * 0.5f),
        Offset(origins[2].x + tile * 0.78f, origins[2].y + tile * 0.5f),
        lineStroke,
        StrokeCap.Round,
    )
    drawRoundRect(
        soft,
        Offset(origins[3].x + tile * 0.22f, origins[3].y + tile * 0.4f),
        Size(tile * 0.56f, tile * 0.2f),
        CornerRadius(tile * 0.1f),
        style = Stroke(lineStroke),
    )
    drawCircle(soft, radius = tile * 0.07f, center = Offset(origins[3].x + tile * 0.67f, origins[3].y + tile * 0.5f))
}

/** 左边是服务端，右边是手机，中间连着线：示例页面调的都是后端真实接口。 */
private fun DrawScope.drawRealApis(colors: ColorScheme) {
    val unit = size.minDimension
    val stroke = unit * 0.03f
    val centerY = size.height / 2
    val serverWidth = unit * 0.34f
    val serverHeight = unit * 0.4f
    val serverLeft = unit * 0.12f
    val phoneWidth = unit * 0.2f
    val phoneHeight = unit * 0.52f
    val phoneLeft = unit * 0.68f

    drawLine(
        colors.onPrimaryContainer.copy(alpha = 0.35f),
        Offset(serverLeft + serverWidth, centerY),
        Offset(phoneLeft, centerY),
        stroke,
        StrokeCap.Round,
    )
    // 服务端是一块机柜，左边三个指示灯
    drawRoundRect(
        colors.primary,
        Offset(serverLeft, centerY - serverHeight / 2),
        Size(serverWidth, serverHeight),
        CornerRadius(unit * 0.06f),
    )
    repeat(3) { index ->
        drawCircle(
            colors.onPrimary,
            radius = unit * 0.025f,
            center = Offset(serverLeft + serverWidth * 0.2f, centerY + (index - 1) * serverHeight * 0.25f),
        )
    }
    drawRoundRect(
        colors.onPrimaryContainer.copy(alpha = 0.45f),
        Offset(phoneLeft, centerY - phoneHeight / 2),
        Size(phoneWidth, phoneHeight),
        CornerRadius(phoneWidth * 0.3f),
        style = Stroke(stroke),
    )
}

/** 四个半透明的色块叠在一起：明暗外观和主题色都能换。 */
private fun DrawScope.drawAppearance(colors: ColorScheme) {
    val unit = size.minDimension
    val radius = unit * 0.19f
    val shift = radius * 0.78f
    val center = Offset(size.width / 2, size.height / 2)
    val swatches = listOf(
        colors.primary to Offset(-shift, -shift),
        colors.secondary to Offset(shift, -shift),
        colors.tertiary to Offset(-shift, shift),
        colors.onPrimaryContainer to Offset(shift, shift),
    )
    swatches.forEach { (color, direction) ->
        drawCircle(color.copy(alpha = 0.5f), radius, center + direction)
    }
}

/** 引导页的四步；文案走资源，插图用代码画，不依赖位图。 */
private enum class GuideStep(@StringRes val titleRes: Int, @StringRes val descriptionRes: Int) {
    Platforms(R.string.guide_page_1_title, R.string.guide_page_1_desc),
    Screens(R.string.guide_page_2_title, R.string.guide_page_2_desc),
    RealApis(R.string.guide_page_3_title, R.string.guide_page_3_desc),
    Appearance(R.string.guide_page_4_title, R.string.guide_page_4_desc),
}
