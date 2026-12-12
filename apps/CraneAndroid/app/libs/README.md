# QQ 互联 SDK

QQ 互联的 Android SDK 不在 Maven 仓库里，需要手动放进来：

1. 登录 QQ 互联（<https://q.qq.com>），在「应用管理」里创建移动应用，进入 Android 平台配置。
2. 下载 SDK，把压缩包里的 `open_sdk_lite.jar` 放到本目录。
3. 重新构建。`app/build.gradle.kts` 发现这个文件后，会把它打进安装包，并启用 `app/src/qq` 下的 QQ 登录代码。

没有这个文件时工程照样能构建：`app/src/noqq` 提供空实现，登录页上的 QQ 入口点了会提示「暂未开放」。

只放官网下载的 jar，不要用来源不明的拷贝（包括其它开源项目里带的那份）：它经手登录凭据。
