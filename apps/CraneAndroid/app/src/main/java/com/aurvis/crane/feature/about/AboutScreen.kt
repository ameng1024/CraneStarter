package com.aurvis.crane.feature.about

import android.widget.Toast
import androidx.compose.animation.core.EaseOutCubic
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.ScrollState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import com.aurvis.crane.core.web.LegalReader
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.blur
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.AppConfig
import com.aurvis.crane.core.design.CraneCard
import com.aurvis.crane.core.design.ListRow
import com.aurvis.crane.core.design.ListRowDivider
import com.aurvis.crane.core.design.PageTopBar
import com.aurvis.crane.core.design.SectionTitle
import com.aurvis.crane.core.store.StoreReview
import com.aurvis.crane.core.web.WebLinks
import com.aurvis.crane.core.web.openMail
import com.aurvis.crane.core.web.openWebPage
import kotlinx.coroutines.delay
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin

/** 顶部内容滚过这段距离后完全淡出。 */
private val TopFadeDistance = 220.dp

/** 顶部内容区的高度，下面的卡片从这里开始。 */
private val TopSectionHeight = 360.dp

/**
 * 关于我们：顶部是一片缓慢流动的极光，Logo、应用名和版本浮在上面。
 * 往上滚时顶部淡出、缩小，顶栏的标题和底色跟着浮现；下面是支持入口和全部协议文件。
 * 协议正文只维护在官网，App 里点开会用浏览器打开对应页面。
 *
 * 极光不在这里画：导航容器给每个页面让出了状态栏，画在页面里铺不到状态栏底下。
 * 它由主界面（`CraneApp`）画在最底层，这里通过 [onAuroraAlpha] 把它该有的透明度报上去。
 */
@Composable
fun AboutScreen(
    config: AppConfig,
    onAuroraAlpha: (Float) -> Unit,
    onOpenFeedback: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val scrollState = rememberScrollState()
    val fadeDistance = with(LocalDensity.current) { TopFadeDistance.toPx() }
    val scrollFraction = (scrollState.value / fadeDistance).coerceIn(0f, 1f)

    // 进页面停一小拍再起步，入场动画衔接得更顺
    var animationReady by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) {
        delay(100)
        animationReady = true
    }
    val entranceTranslationY by animateDpAsState(
        targetValue = if (animationReady) 0.dp else 30.dp,
        animationSpec = tween(durationMillis = 1000, easing = EaseOutCubic),
        label = "about_entrance_translation",
    )
    val entranceAlpha by animateFloatAsState(
        targetValue = if (animationReady) 1f else 0f,
        animationSpec = tween(durationMillis = 800),
        label = "about_entrance_alpha",
    )
    val contentAlpha by animateFloatAsState(
        targetValue = 1f - scrollFraction,
        label = "about_content_alpha",
    )
    // 淡出的同时缩小一成，像往后退了一步
    val contentScale by animateFloatAsState(
        targetValue = 1f - scrollFraction * 0.1f,
        label = "about_content_scale",
    )
    val toolbarAlpha by animateFloatAsState(
        targetValue = scrollFraction,
        label = "about_toolbar_alpha",
    )

    // 极光画在主界面最底层：随滚动淡出、参与入场。
    // 透明度要在组合里先读出来再报上去：这两个值平时只在绘制阶段被读，动画走动时不会触发重组，
    // 直接在 SideEffect 里读的话报上去的永远是第一帧的 0
    val auroraAlpha = contentAlpha * entranceAlpha
    SideEffect { onAuroraAlpha(auroraAlpha) }

    // 根布局不铺底色，底下那层极光要透上来
    Box(modifier = modifier.fillMaxSize()) {
        Box(
            modifier = Modifier.graphicsLayer {
                this.alpha = contentAlpha * entranceAlpha
                scaleX = contentScale
                scaleY = contentScale
                translationY = entranceTranslationY.toPx()
            },
        ) {
            AboutTopSection(config)
        }

        AboutScrollContent(
            scrollState = scrollState,
            config = config,
            onOpenFeedback = onOpenFeedback,
        )

        PageTopBar(
            title = stringResource(R.string.about_title),
            onBack = onBack,
            titleAlpha = toolbarAlpha,
            containerColor = MaterialTheme.colorScheme.background.copy(alpha = toolbarAlpha),
        )
    }
}

/**
 * 极光背景：五个彩色光斑缓慢游走，整体加一层模糊，再从上往下渐隐到页面底色。
 * 15 秒转一圈，循环播放；第五个光斑用主题色，换主题颜色时它跟着变。
 * 深色模式下画在黑底上，颜色更饱和。
 *
 * 由主界面画在最底层，不画在「关于我们」页面里：导航容器给每个页面让出了状态栏，
 * 画在页面里极光只能从状态栏下沿开始，顶上会留一条背景色的白边。
 */
@Composable
internal fun AuroraBackground() {
    val transition = rememberInfiniteTransition(label = "aurora")
    val time by transition.animateFloat(
        initialValue = 0f,
        targetValue = 2f * PI.toFloat(),
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 15_000, easing = LinearEasing),
            repeatMode = RepeatMode.Restart,
        ),
        label = "aurora_time",
    )
    val dark = MaterialTheme.colorScheme.surface.luminance() < 0.5f
    val background = MaterialTheme.colorScheme.background
    val brand = MaterialTheme.colorScheme.primary
    val colors = if (dark) {
        listOf(
            Color(0.0f, 0.31f, 0.58f), // 暗蓝
            Color(0.53f, 0.29f, 0.15f), // 暗橙
            Color(0.46f, 0.06f, 0.27f), // 洋红
            Color(0.16f, 0.12f, 0.45f), // 靛蓝
        )
    } else {
        listOf(
            Color(0.57f, 0.76f, 0.98f), // 亮蓝
            Color(0.98f, 0.85f, 0.68f), // 亮橙
            Color(0.98f, 0.75f, 0.93f), // 亮粉
            Color(0.73f, 0.7f, 0.98f), // 亮紫
        )
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(if (dark) Color.Black else background),
    ) {
        Box(
            modifier = Modifier
                .fillMaxSize()
                .blur(150.dp)
                .drawBehind {
                    val width = size.width
                    val height = size.height

                    fun light(color: Color, radius: Float, x: Float, y: Float, alpha: Float) {
                        val center = Offset(width * x, height * y)
                        drawCircle(
                            brush = Brush.radialGradient(
                                colors = listOf(color.copy(alpha = alpha), Color.Transparent),
                                center = center,
                                radius = radius,
                            ),
                            radius = radius,
                            center = center,
                        )
                    }

                    light(
                        colors[0], width * 0.7f,
                        0.3f + 0.2f * cos(time), 0.4f + 0.2f * sin(time), 0.9f,
                    )
                    light(
                        colors[1], width * 0.6f,
                        0.7f + 0.2f * cos(time * 1.5f + PI.toFloat()), 0.6f + 0.15f * sin(time * 1.5f + PI.toFloat()), 0.9f,
                    )
                    light(
                        colors[2], width * 0.8f,
                        0.6f + 0.2f * cos(time * 0.8f + PI.toFloat() / 2),
                        0.3f + 0.2f * sin(time * 0.8f + PI.toFloat() / 2),
                        0.85f,
                    )
                    light(
                        colors[3], width * 0.5f,
                        0.2f + 0.1f * cos(time * 1.2f + PI.toFloat() / 4),
                        0.7f + 0.1f * sin(time * 1.2f + PI.toFloat() / 4),
                        0.9f,
                    )
                    light(
                        brand, width * 0.7f,
                        0.8f + 0.15f * cos(time * 0.9f + PI.toFloat() * 1.5f),
                        0.2f + 0.15f * sin(time * 0.9f + PI.toFloat() * 1.5f),
                        0.9f,
                    )
                },
        )

        // 渐变遮罩，让极光平滑过渡到页面底色
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(
                    Brush.verticalGradient(0.1f to Color.Transparent, 1.0f to background),
                ),
        )
    }
}

/** 顶部的 Logo、应用名和版本。 */
@Composable
private fun AboutTopSection(config: AppConfig) {
    Column(
        modifier = Modifier.fillMaxWidth(),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(modifier = Modifier.height(130.dp))
        Box(
            modifier = Modifier
                .size(120.dp)
                .clip(MaterialTheme.shapes.extraLarge)
                .background(MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.4f)),
            contentAlignment = Alignment.Center,
        ) {
            Image(
                painter = painterResource(R.drawable.brand_mark),
                contentDescription = null,
                modifier = Modifier
                    .size(100.dp)
                    .clip(RoundedCornerShape(24.dp)),
            )
        }
        Spacer(modifier = Modifier.height(32.dp))
        Text(
            text = stringResource(R.string.app_name),
            style = MaterialTheme.typography.headlineMedium,
            color = MaterialTheme.colorScheme.onSurface,
        )
        Spacer(modifier = Modifier.height(8.dp))
        Text(
            text = stringResource(R.string.about_version_value, config.versionName),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

/** 可滚动的正文：支持入口、协议文件、备案信息。 */
@Composable
private fun AboutScrollContent(
    scrollState: ScrollState,
    config: AppConfig,
    onOpenFeedback: () -> Unit,
) {
    val context = LocalContext.current
    var reading by rememberSaveable { mutableStateOf<String?>(null) }
    reading?.let { LegalReader(it) { reading = null } }
    val websiteUrl = WebLinks.website.removeSuffix("/")
    val mailSubject = stringResource(R.string.help_mail_subject)
    val mailBody = stringResource(
        R.string.feedback_mail_template,
        config.versionDescription,
        "Android",
    )

    fun noBrowserHint() {
        Toast.makeText(context, R.string.error_no_browser, Toast.LENGTH_SHORT).show()
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(scrollState)
            .padding(horizontal = 16.dp),
    ) {
        // 顶部占位，让第一组内容从极光和 Logo 下面开始
        Spacer(modifier = Modifier.height(TopSectionHeight))

        AboutSection(stringResource(R.string.about_section_support))
        CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
            ListRow(
                title = stringResource(R.string.about_rate_us),
                description = stringResource(R.string.about_rate_hint),
                onClick = {
                    if (!StoreReview.open(context)) {
                        Toast.makeText(context, R.string.error_no_app_store, Toast.LENGTH_SHORT).show()
                    }
                },
            )
            ListRowDivider()
            ListRow(
                title = stringResource(R.string.about_website),
                description = websiteUrl,
                onClick = { if (!context.openWebPage(WebLinks.website)) noBrowserHint() },
            )
            ListRowDivider()
            ListRow(
                title = stringResource(R.string.about_email),
                description = config.supportEmail,
                onClick = {
                    if (!context.openMail(config.supportEmail, mailSubject, mailBody)) {
                        Toast.makeText(context, R.string.error_no_mail_app, Toast.LENGTH_SHORT).show()
                    }
                },
            )
            ListRowDivider()
            ListRow(
                title = stringResource(R.string.profile_service_feedback),
                description = stringResource(R.string.about_feedback_hint),
                onClick = onOpenFeedback,
            )
        }

        AboutSection(stringResource(R.string.about_section_privacy))
        CraneCard(contentPadding = PaddingValues(vertical = 4.dp)) {
            val documents = WebLinks.legalDocuments
            documents.forEachIndexed { index, document ->
                ListRow(
                    title = stringResource(document.titleRes),
                    onClick = { reading = document.slug },
                )
                if (index < documents.lastIndex) {
                    ListRowDivider()
                }
            }
        }

        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(top = 24.dp, bottom = 32.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(2.dp),
        ) {
            if (AppConfig.icpCode.matches(Regex("[0-9]+"))) {
                FilingLine(
                    text = AppConfig.icpLicense,
                    onClick = { if (!context.openWebPage(WebLinks.icpQuery)) noBrowserHint() },
                )
            }
            if (AppConfig.policeCode.matches(Regex("[0-9]+"))) {
                FilingLine(
                    text = AppConfig.policeRecord,
                    onClick = { if (!context.openWebPage(WebLinks.policeQuery)) noBrowserHint() },
                )
            }
            Text(
                text = stringResource(R.string.about_copyright, AppConfig.copyright),
                modifier = Modifier.padding(top = 6.dp),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f),
                textAlign = TextAlign.Center,
            )
        }
    }
}

/** 分组标题：上一组卡片下面留 32dp，标题和本组卡片之间留 12dp。 */
@Composable
private fun AboutSection(title: String) {
    SectionTitle(
        text = title,
        modifier = Modifier.padding(top = 32.dp, bottom = 12.dp),
    )
}

/** 备案号一行，点击去官方查询页。 */
@Composable
private fun FilingLine(text: String, onClick: () -> Unit) {
    Text(
        text = text,
        style = MaterialTheme.typography.labelSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f),
        textAlign = TextAlign.Center,
        modifier = Modifier
            .clip(CircleShape)
            .clickable(onClick = onClick)
            .padding(horizontal = 8.dp, vertical = 3.dp),
    )
}
