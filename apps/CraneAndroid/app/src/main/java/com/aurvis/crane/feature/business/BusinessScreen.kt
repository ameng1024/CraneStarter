package com.aurvis.crane.feature.business

import android.widget.Toast
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Home
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.aurvis.crane.R
import com.aurvis.crane.core.design.CraneSpacing
import com.aurvis.crane.core.design.EmptyState
import com.aurvis.crane.core.design.StateContainer
import com.aurvis.crane.core.state.UiState
import com.aurvis.crane.core.web.openWebPage
import kotlinx.coroutines.CancellationException

@Composable
fun BusinessScreen(
    repository: SiteBannerRepository,
    onOpenAppPage: (String) -> Boolean,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    val errorMessage = stringResource(R.string.business_banner_load_error)
    var attempt by remember { mutableIntStateOf(0) }
    var state by remember { mutableStateOf<UiState<HomeBanners>>(UiState.Loading) }
    LaunchedEffect(repository, attempt) {
        state = UiState.Loading
        state = try {
            UiState.Success(repository.home())
        } catch (error: CancellationException) {
            throw error
        } catch (_: Exception) {
            UiState.Error(errorMessage)
        }
    }

    fun open(link: BannerLink) {
        val error = when (link) {
            is BannerLink.Web -> if (context.openWebPage(link.url)) null else R.string.error_no_browser
            is BannerLink.App -> if (onOpenAppPage(link.path)) null else R.string.business_banner_link_unavailable
        }
        if (error != null) Toast.makeText(context, error, Toast.LENGTH_SHORT).show()
    }

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = CraneSpacing.screen)
            .padding(top = 16.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Text(
            text = stringResource(R.string.business_title),
            style = MaterialTheme.typography.displaySmall,
            color = MaterialTheme.colorScheme.onBackground,
        )
        StateContainer(state = state, onRetry = { attempt++ }) { banners ->
            if (banners.banner.isEmpty() && banners.strip.isEmpty()) {
                EmptyState(
                    icon = Icons.Filled.Home,
                    title = stringResource(R.string.business_empty_title),
                )
            }
            SiteBannerCarousel(slides = banners.banner, aspectRatio = 16f / 9f, onOpen = ::open)
            SiteBannerCarousel(slides = banners.strip, aspectRatio = 4f, onOpen = ::open)
        }
    }
}
