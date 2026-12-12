package com.aurvis.crane.feature.business

import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.collectIsDraggedAsState
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.repeatOnLifecycle
import coil.compose.AsyncImage
import kotlinx.coroutines.delay

// 从轻商城首页的 WeSwiper 迁移横向滑动、自动轮播和进度指示器。
@Composable
internal fun SiteBannerCarousel(
    slides: List<BannerSlide>,
    aspectRatio: Float,
    onOpen: (BannerLink) -> Unit,
) {
    if (slides.isEmpty()) return

    val pager = rememberPagerState { slides.size }
    val isDragged by pager.interactionSource.collectIsDraggedAsState()
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    if (slides.size > 1) {
        LaunchedEffect(lifecycle, pager.settledPage, isDragged, slides.size) {
            if (!isDragged) {
                lifecycle.repeatOnLifecycle(Lifecycle.State.RESUMED) {
                    delay(3_000)
                    pager.animateScrollToPage((pager.settledPage + 1) % slides.size)
                }
            }
        }
    }

    Box(
        Modifier
            .fillMaxWidth()
            .aspectRatio(aspectRatio)
            .clip(MaterialTheme.shapes.medium),
    ) {
        HorizontalPager(state = pager, modifier = Modifier.fillMaxSize()) { index ->
            val slide = slides[index]
            var failed by remember(slide.imageUrl) { mutableStateOf(false) }
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .background(MaterialTheme.colorScheme.surfaceContainerHighest)
                    .then(if (slide.link != null) Modifier.clickable { onOpen(slide.link) } else Modifier),
                contentAlignment = Alignment.Center,
            ) {
                AsyncImage(
                    model = slide.imageUrl,
                    contentDescription = slide.title.takeUnless { failed || it.isBlank() },
                    contentScale = ContentScale.Crop,
                    modifier = Modifier.fillMaxSize(),
                    onError = { failed = true },
                    onSuccess = { failed = false },
                )
                if (failed && slide.title.isNotBlank()) {
                    Text(slide.title, modifier = Modifier.padding(12.dp), maxLines = 2)
                }
            }
        }

        if (slides.size > 1) {
            val segment = (120f / slides.size).coerceAtMost(16f).dp
            val offset by animateDpAsState(segment * pager.currentPage, label = "bannerIndicator")
            Box(
                Modifier
                    .align(Alignment.BottomCenter)
                    .padding(bottom = 9.dp)
                    .size(width = segment * slides.size, height = 3.dp)
                    .clip(CircleShape)
                    .background(Color.Black.copy(alpha = 0.35f)),
            ) {
                Box(
                    Modifier
                        .offset(x = offset)
                        .size(width = segment, height = 3.dp)
                        .clip(CircleShape)
                        .background(Color.White),
                )
            }
        }
    }
}
