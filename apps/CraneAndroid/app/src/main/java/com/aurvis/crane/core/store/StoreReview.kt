package com.aurvis.crane.core.store

import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import com.aurvis.crane.core.AppLog

/**
 * 「好评支持」：尽量把用户送到本应用在国产应用商店里的详情/评论页。
 *
 * 策略是能跳就跳、跳不了就静默放弃：
 * 1. 先看是哪个商店装的（[android.content.pm.PackageManager.getInstallSourceInfo]），优先用它；
 * 2. 再看手机品牌自带的商店（小米 / 华为 / 荣耀 / OPPO 系 / vivo 系），优先用各家能直达评论页的 scheme；
 * 3. 最后按小米 → 华为 → 荣耀 → OPPO → vivo 的顺序试其余已安装的商店；
 * 4. 都失败退回系统默认的 `market://`，再不行返回 false 由调用方提示。
 *
 * 注意：应用未上架某家商店时，商店会自己提示“未找到应用”，客户端无法感知。
 */
object StoreReview {

    private class Market(
        val packageNames: List<String>,
        val reviewUri: (String) -> String,
    )

    /** 各家商店能直达评论页的入口；拿不到就退回通用详情页。 */
    private val markets = listOf(
        Market(listOf("com.xiaomi.market")) { pkg -> "mimarket://details?id=$pkg" },
        Market(listOf("com.huawei.appmarket")) { pkg -> "appmarket://details?id=$pkg" },
        Market(listOf("com.hihonor.appmarket")) { pkg -> "honormarket://details?id=$pkg" },
        Market(listOf("com.heytap.market", "com.oppo.market")) { pkg ->
            "oaps://mk/developer/comment?pkg=$pkg"
        },
        Market(listOf("com.bbk.appstore")) { pkg -> "market://details?id=$pkg&th_name=need_comment" },
    )

    /** OPPO 评论入口起不来时用的详情页（包名参数与其它商店不同）。 */
    private val oppoDetailUri: (String) -> String = { pkg -> "oppomarket://details?packagename=$pkg" }

    fun open(context: Context): Boolean {
        val target = context.packageName
        val installer = installerOf(context, target)
        val brandStores = brandStores()

        val ranked = markets
            .map { market ->
                val score = when {
                    installer != null && installer in market.packageNames -> 2
                    market.packageNames.any { it in brandStores } -> 1
                    else -> 0
                }
                market to score
            }
            .sortedByDescending { it.second }
            .map { it.first }

        ranked.forEach { market ->
            market.packageNames
                .filter { isInstalled(context, it) }
                .forEach { storePackage ->
                    if (start(context, market.reviewUri(target), storePackage)) return true
                    if (storePackage in listOf("com.heytap.market", "com.oppo.market")) {
                        if (start(context, oppoDetailUri(target), storePackage)) return true
                    }
                }
        }

        // 兜底：系统默认商店（不指定包名）
        if (start(context, "market://details?id=$target", null)) return true

        AppLog.w("no market app can open detail page for $target (installer=$installer)", tag = TAG)
        return false
    }

    /** 当前手机品牌自带的应用商店包名，用于在安装来源未知时优先匹配。 */
    private fun brandStores(): List<String> =
        when (Build.MANUFACTURER.lowercase()) {
            "xiaomi", "redmi", "poco" -> listOf("com.xiaomi.market")
            "huawei" -> listOf("com.huawei.appmarket")
            "honor" -> listOf("com.hihonor.appmarket")
            "oppo", "realme", "oneplus" -> listOf("com.heytap.market", "com.oppo.market")
            "vivo", "iqoo" -> listOf("com.bbk.appstore")
            else -> emptyList()
        }

    private fun installerOf(context: Context, target: String): String? = runCatching {
        context.packageManager.getInstallSourceInfo(target).installingPackageName
    }.getOrNull()

    private fun isInstalled(context: Context, storePackage: String): Boolean =
        runCatching { context.packageManager.getPackageInfo(storePackage, 0) }.isSuccess

    private fun start(context: Context, uri: String, storePackage: String?): Boolean {
        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(uri)).apply {
            storePackage?.let(::setPackage)
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        }
        return runCatching { context.startActivity(intent) }
            .onFailure { AppLog.w("open $uri failed: ${it.javaClass.simpleName}", tag = TAG) }
            .isSuccess
    }

    private const val TAG = "StoreReview"
}
