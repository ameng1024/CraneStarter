package com.aurvis.crane.core.storage

import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.stringPreferencesKey
import com.aurvis.crane.core.settings.dataStore
import java.io.IOException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map

/** 本机缓存的账号信息，只用于展示；真实资料以 `/account/profile` 为准。 */
data class AuthProfile(
    val username: String,
    val email: String,
    val role: String,
) {
    val isAdmin: Boolean get() = role.equals("admin", ignoreCase = true)
}

/**
 * 登录态：Token 与账号摘要在 DataStore 里各存一份。
 * 摘要只放展示需要的字段（用户名、邮箱、角色），退出登录一并清掉。
 * 正式产品建议把 Token 换成 Android Keystore 加密后再写入。
 */
class SessionStore(private val context: Context) {
    val token: Flow<String?> = preferences().map { it[KEY_TOKEN] }

    val profile: Flow<AuthProfile?> = preferences().map { preferences ->
        val username = preferences[KEY_USERNAME].orEmpty()
        if (username.isBlank()) {
            null
        } else {
            AuthProfile(
                username = username,
                email = preferences[KEY_EMAIL].orEmpty(),
                role = preferences[KEY_ROLE].orEmpty(),
            )
        }
    }

    suspend fun currentToken(): String? = token.first()

    /** 登录/注册成功后写入 Token 与账号摘要；`token` 传空即清空登录态。 */
    suspend fun save(
        token: String?,
        username: String? = null,
        email: String? = null,
        role: String? = null,
    ) {
        context.dataStore.edit { preferences ->
            if (token.isNullOrBlank()) {
                preferences.remove(KEY_TOKEN)
                preferences.remove(KEY_USERNAME)
                preferences.remove(KEY_EMAIL)
                preferences.remove(KEY_ROLE)
            } else {
                preferences[KEY_TOKEN] = token
                preferences[KEY_USERNAME] = username.orEmpty()
                preferences[KEY_EMAIL] = email.orEmpty()
                preferences[KEY_ROLE] = role.orEmpty()
            }
        }
    }

    suspend fun clear() = save(null)

    private fun preferences(): Flow<androidx.datastore.preferences.core.Preferences> =
        context.dataStore.data.catch { error ->
            if (error is IOException) emit(emptyPreferences()) else throw error
        }

    private companion object {
        val KEY_TOKEN = stringPreferencesKey("access_token")
        val KEY_USERNAME = stringPreferencesKey("account_username")
        val KEY_EMAIL = stringPreferencesKey("account_email")
        val KEY_ROLE = stringPreferencesKey("account_role")
    }
}
