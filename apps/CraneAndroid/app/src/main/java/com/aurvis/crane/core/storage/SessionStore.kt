package com.aurvis.crane.core.storage

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import androidx.datastore.core.DataMigration
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.preferencesOf
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import com.aurvis.crane.core.settings.dataStore
import java.io.IOException
import java.security.GeneralSecurityException
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

@Serializable
data class AuthProfile(val username: String, val email: String, val role: String) {
    val isAdmin: Boolean get() = role.equals("admin", ignoreCase = true)
}

@Serializable
private data class Credentials(val token: String, val profile: AuthProfile)

private val encrypted = stringPreferencesKey("encrypted_session")
private const val ALIAS = "crane.session.v1"
private const val PROVIDER = "AndroidKeyStore"

private fun sessionKey(): SecretKey {
    val store = KeyStore.getInstance(PROVIDER).apply { load(null) }
    return store.getKey(ALIAS, null) as? SecretKey ?: KeyGenerator.getInstance("AES", PROVIDER).run {
        init(
            KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .build(),
        )
        generateKey()
    }
}

private fun Credentials.seal(): String {
    val cipher = Cipher.getInstance("AES/GCM/NoPadding")
    cipher.init(Cipher.ENCRYPT_MODE, sessionKey())
    val ciphertext = cipher.doFinal(Json.encodeToString(this).encodeToByteArray())
    return Base64.encodeToString(cipher.iv + ciphertext, Base64.NO_WRAP)
}

private fun Preferences.openSession(): Credentials? {
    val value = this[encrypted] ?: return null
    return try {
        val bytes = Base64.decode(value, Base64.NO_WRAP)
        if (bytes.size < 28) return null
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE, sessionKey(), GCMParameterSpec(128, bytes, 0, 12))
        Json.decodeFromString<Credentials>(cipher.doFinal(bytes, 12, bytes.size - 12).decodeToString())
    } catch (_: GeneralSecurityException) {
        null
    } catch (_: IllegalArgumentException) {
        null
    }
}

// DataStore commits the encrypted file before running cleanUp. Preserve all unrelated settings.
private class LegacySession(private val context: Context) : DataMigration<Preferences> {
    private val keys = listOf("access_token", "account_username", "account_email", "account_role")
        .map { stringPreferencesKey(it) }

    override suspend fun shouldMigrate(currentData: Preferences) =
        context.dataStore.data.first().let { old -> keys.any { it in old } }

    override suspend fun migrate(currentData: Preferences): Preferences {
        if (encrypted in currentData) return currentData
        val old = context.dataStore.data.first()
        val token = old[keys[0]]?.takeIf { it.isNotBlank() } ?: return currentData
        val profile = AuthProfile(old[keys[1]].orEmpty(), old[keys[2]].orEmpty(), old[keys[3]].orEmpty())
        return preferencesOf(encrypted to Credentials(token, profile).seal())
    }

    override suspend fun cleanUp() {
        context.dataStore.edit { old -> keys.forEach { old.remove(it) } }
    }
}

private val Context.sessions by preferencesDataStore(
    name = "crane_session",
    produceMigrations = { listOf(LegacySession(it)) },
)

internal class SessionSnapshot(val token: String?, val profile: AuthProfile?)

class SessionStore(private val context: Context) {
    private val credentials = context.sessions.data
        .map { it.openSession() }
        .catch { if (it is IOException) emit(null) else throw it }
        .flowOn(Dispatchers.IO)
    val token = credentials.map { it?.token }.distinctUntilChanged()
    internal val snapshot = credentials.map {
        SessionSnapshot(it?.token, it?.profile?.takeIf { profile -> profile.username.isNotBlank() })
    }

    suspend fun currentToken(): String? = token.first()

    suspend fun save(token: String?, username: String? = null, email: String? = null, role: String? = null) {
        withContext(Dispatchers.IO) {
            context.sessions.edit {
                if (token.isNullOrBlank()) it.clear()
                else it[encrypted] = Credentials(token, AuthProfile(username.orEmpty(), email.orEmpty(), role.orEmpty())).seal()
            }
        }
    }

    // Compare and remove inside the same DataStore transaction, even for concurrent 401 responses.
    suspend fun clearIfCurrent(expected: String): Boolean = withContext(Dispatchers.IO) {
        var removed = false
        context.sessions.edit {
            if (it.openSession()?.token == expected) {
                it.clear()
                removed = true
            }
        }
        removed
    }

    suspend fun clear() = save(null)
}
