package com.aurvis.crane.core.design

import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.CenterAlignedTopAppBar
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBarColors
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextOverflow
import com.aurvis.crane.R

/**
 * 二级页面的顶栏底色：和页面同色，不另起一层容器色。
 * 设置页、账号安全页这类页面用它，顶栏和内容看起来是一整张。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun pageTopBarColors(containerColor: Color): TopAppBarColors = TopAppBarDefaults.topAppBarColors(
    containerColor = containerColor,
    navigationIconContentColor = MaterialTheme.colorScheme.onBackground,
    titleContentColor = MaterialTheme.colorScheme.onBackground,
    actionIconContentColor = MaterialTheme.colorScheme.onBackground,
)

/** 顶栏上的返回箭头。 */
@Composable
private fun TopBarBackButton(onBack: () -> Unit) {
    IconButton(onClick = onBack) {
        Icon(
            imageVector = Icons.AutoMirrored.Filled.ArrowBack,
            contentDescription = stringResource(R.string.action_back),
        )
    }
}

/** 二级页顶栏。外层导航容器已为状态栏留出空间。 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PageTopBar(
    title: String?,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
    titleAlpha: Float = 1f,
    containerColor: Color = Color.Transparent,
) {
    CenterAlignedTopAppBar(
        title = {
            if (title != null) {
                Text(
                    text = title,
                    modifier = Modifier.alpha(titleAlpha),
                    style = MaterialTheme.typography.titleMedium,
                    fontFamily = FontFamily.Default,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        },
        navigationIcon = { TopBarBackButton(onBack) },
        windowInsets = WindowInsets(0, 0, 0, 0),
        colors = pageTopBarColors(containerColor),
        modifier = modifier,
    )
}
