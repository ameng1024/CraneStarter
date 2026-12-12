package com.aurvis.crane.feature.business

import com.aurvis.crane.core.network.ApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

class SiteBannerRepository(private val api: ApiClient, baseUrl: String) {
    private val origin = baseUrl.toHttpUrl()

    internal suspend fun home(): HomeBanners {
        val placement = api.get("/api/v1/site/placements/home", SitePlacement.serializer())
        return HomeBanners(
            banner = placement.banner.flatMap(::slides),
            strip = placement.ug.flatMap(::slides),
        )
    }

    private fun slides(asset: SiteAsset): List<BannerSlide> {
        val images = asset.images.ifEmpty { listOf(asset.image) }
        val link = when (asset.linkType) {
            "url" -> asset.link.toHttpUrlOrNull()?.let { BannerLink.Web(it.toString()) }
            "app" -> asset.link.trim().takeIf(String::isNotEmpty)?.let(BannerLink::App)
            else -> null
        }
        return images.mapNotNull { image ->
            val path = image.trim()
            val url = path.toHttpUrlOrNull() ?: path.takeIf { it.startsWith("/") }?.let(origin::resolve)
            url?.let { BannerSlide(title = asset.title, imageUrl = it.toString(), link = link) }
        }
    }
}

internal data class HomeBanners(val banner: List<BannerSlide>, val strip: List<BannerSlide>)

internal data class BannerSlide(val title: String, val imageUrl: String, val link: BannerLink?)

internal sealed interface BannerLink {
    data class Web(val url: String) : BannerLink
    data class App(val path: String) : BannerLink
}

@Serializable
private data class SitePlacement(
    val banner: List<SiteAsset> = emptyList(),
    val ug: List<SiteAsset> = emptyList(),
)

@Serializable
private data class SiteAsset(
    val title: String = "",
    val image: String = "",
    val images: List<String> = emptyList(),
    @SerialName("link_type") val linkType: String = "none",
    val link: String = "",
)
