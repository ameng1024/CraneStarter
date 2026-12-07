package com.novlearn.crane.core.settings

import android.content.Context
import androidx.datastore.preferences.preferencesDataStore

/** 全应用共用一个 Preferences DataStore，避免多个实例争抢同一文件。 */
internal val Context.dataStore by preferencesDataStore(name = "crane.preferences")
