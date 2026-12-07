package com.novlearn.crane.core.network

/** 网络层对业务暴露的错误类型。UI 按类型决定提示文案和是否展示重试。 */
sealed class ApiError(message: String, val retryable: Boolean) : Exception(message) {
    class Transport(message: String) : ApiError(message, retryable = true)

    class Http(val status: Int, message: String) : ApiError(message, retryable = status >= 500)

    class Business(val code: Int, message: String) : ApiError(message, retryable = false)

    class Decoding(message: String) : ApiError(message, retryable = false)

    data object Unauthorized : ApiError("unauthorized", retryable = false)

    data object Cancelled : ApiError("cancelled", retryable = false)
}
