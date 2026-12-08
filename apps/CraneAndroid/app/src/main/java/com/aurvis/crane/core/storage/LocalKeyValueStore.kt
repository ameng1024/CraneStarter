package com.aurvis.crane.core.storage

import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.intPreferencesKey
import com.aurvis.crane.core.settings.dataStore
import java.io.IOException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.map

/**
 * 轻量键值存储，基于同一个 Preferences DataStore。
 * 适合主题、语言之外的小状态（计数、上次选择），结构化数据进 Room，文件走 [FileCache]。
 */
class LocalKeyValueStore(private val context: Context) {
    val counter: Flow<Int> = context.dataStore.data
        .catch { error ->
            if (error is IOException) emit(emptyPreferences()) else throw error
        }
        .map { it[KEY_COUNTER] ?: 0 }

    suspend fun incrementCounter() {
        context.dataStore.edit { preferences ->
            preferences[KEY_COUNTER] = (preferences[KEY_COUNTER] ?: 0) + 1
        }
    }

    suspend fun resetCounter() {
        context.dataStore.edit { it.remove(KEY_COUNTER) }
    }

    private companion object {
        val KEY_COUNTER = intPreferencesKey("demo_counter")
    }
}
