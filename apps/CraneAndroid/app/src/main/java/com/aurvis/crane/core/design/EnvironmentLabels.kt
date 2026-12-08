package com.aurvis.crane.core.design

import androidx.annotation.StringRes
import com.aurvis.crane.R
import com.aurvis.crane.core.AppConfig

/** 运行环境的中文/英文标签，多个页面共用一份映射。 */
@StringRes
fun AppConfig.Environment.titleRes(): Int = when (this) {
    AppConfig.Environment.Debug -> R.string.env_debug
    AppConfig.Environment.Staging -> R.string.env_staging
    AppConfig.Environment.Release -> R.string.env_release
}
