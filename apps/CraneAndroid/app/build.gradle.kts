plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.ksp)
}

// 第三方登录的 AppID。它不是密钥，会打进安装包，但每个人登记的不一样，所以不写死在工程里：
// 放在 ~/.gradle/gradle.properties 或命令行 -P，例如 craneWeChatAppId=wx123、craneQqAppId=101234567。
fun appIdProperty(name: String): String = (project.findProperty(name) as String?)?.trim().orEmpty()

// QQ 互联的 SDK 不在 Maven 仓库里，要从官网下载 open_sdk_lite.jar 放到 app/libs/（见 app/libs/README.md）。
// 放了就打进安装包并启用 src/qq 下的 QQ 登录代码；没放就编 src/noqq 的空实现，QQ 入口点了提示「暂未开放」。
// jar 放在别处时用 -PcraneQqSdkJar=/path/to/open_sdk_lite.jar 指过去。
val qqSdkJar = (project.findProperty("craneQqSdkJar") as String?)?.let { file(it) } ?: file("libs/open_sdk_lite.jar")
val hasQqSdk = qqSdkJar.isFile

android {
    namespace = "com.aurvis.crane"
    compileSdk {
        version = release(37)
    }

    defaultConfig {
        applicationId = "com.aurvis.crane"
        minSdk = 31
        targetSdk = 37
        versionCode = 1
        versionName = "1.0"

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        buildConfigField("String", "WECHAT_APP_ID", "\"${appIdProperty("craneWeChatAppId")}\"")
        buildConfigField("String", "QQ_APP_ID", "\"${appIdProperty("craneQqAppId")}\"")
        // QQ SDK 靠「tencent + AppID」这个 scheme 从 QQ 跳回应用；没配 AppID 时用一段不会撞车的占位
        manifestPlaceholders["qqScheme"] = "tencent" + appIdProperty("craneQqAppId").ifEmpty { "0-crane-unset" }
    }

    buildTypes {
        debug {
            // 线上接口经 /admin/api/ 反代到 Go 服务，客户端路径里保留 /api/v1 前缀。
            // 真机连本地后端时加参数覆盖：-PcraneApiBaseUrl=http://127.0.0.1:18080（配合 adb reverse）。
            val debugApiBase = (project.findProperty("craneApiBaseUrl") as String?)
                ?: "https://crane.aurvis.com.cn/admin"
            buildConfigField("String", "API_BASE_URL", "\"$debugApiBase\"")
            buildConfigField("String", "APP_ENVIRONMENT", "\"debug\"")
        }
        release {
            buildConfigField("String", "API_BASE_URL", "\"https://crane.aurvis.com.cn/admin\"")
            buildConfigField("String", "APP_ENVIRONMENT", "\"release\"")
            optimization {
                enable = true
                packageScope = setOf("androidx.**", "kotlin.**", "kotlinx.**")
            }
        }
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    sourceSets {
        getByName("main") {
            // QQ 登录代码有两份实现，按有没有官方 SDK 二选一编进来
            kotlin.srcDir(if (hasQqSdk) "src/qq/java" else "src/noqq/java")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }

    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
}

dependencies {
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.appcompat)
    implementation(libs.material)

    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.ui.graphics)
    implementation(libs.androidx.compose.ui.tooling.preview)
    implementation(libs.androidx.compose.material.icons.core)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.navigation.compose)

    implementation(libs.androidx.datastore.preferences)
    implementation(libs.androidx.room.runtime)
    implementation(libs.androidx.room.ktx)
    ksp(libs.androidx.room.compiler)
    implementation(libs.okhttp)
    implementation(libs.coil.compose)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.wechat.opensdk)
    if (hasQqSdk) implementation(files(qqSdkJar))

    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    androidTestImplementation(platform(libs.androidx.compose.bom))
    androidTestImplementation(libs.androidx.compose.ui.test.junit4)
    androidTestImplementation(libs.androidx.junit)
    androidTestImplementation(libs.androidx.espresso.core)
    debugImplementation(libs.androidx.compose.ui.tooling)
    debugImplementation(libs.androidx.compose.ui.test.manifest)
}
