package com.novlearn.crane.core.network

import kotlinx.serialization.Serializable

/** 与 services/gin-template 对齐的统一响应结构。 */
@Serializable
data class ApiEnvelope<T>(
    val code: Int = 0,
    val message: String = "",
    val data: T? = null,
)
