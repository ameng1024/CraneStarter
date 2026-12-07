package com.novlearn.crane.core.storage

import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.stringPreferencesKey
import com.novlearn.crane.core.settings.dataStore
import java.io.IOException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map

/**
 * 登录态。当前用 DataStore 保存 Token，足够本地开发；
 * 正式产品建议换成 Android Keystore 加密后再写入。
 */
class SessionStore(private val context: Context) {
    val token: Flow<String?> = context.dataStore.data
        .catch { error ->
            if (error is IOException) emit(emptyPreferences()) else throw error
        }
        .map { it[KEY_TOKEN] }

    suspend fun currentToken(): String? = token.first()

    suspend fun save(token: String?) {
        context.dataStore.edit { preferences ->
            if (token.isNullOrBlank()) {
                preferences.remove(KEY_TOKEN)
            } else {
                preferences[KEY_TOKEN] = token
            }
        }
    }

    private companion object {
        val KEY_TOKEN = stringPreferencesKey("access_token")
    }
}
