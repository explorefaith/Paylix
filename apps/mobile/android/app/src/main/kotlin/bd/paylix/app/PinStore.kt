package bd.paylix.app

import android.content.Context
import android.util.Base64
import android.util.Log
import org.json.JSONObject
import java.security.SecureRandom
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.PBEKeySpec

/**
 * App-lock PIN storage.
 *
 * The PIN itself is never stored. We keep a PBKDF2-HmacSHA256 hash with a
 * random per-install salt, and the whole record (hash, failed-attempt
 * counter, lockout deadline, biometric preference) is encrypted with the
 * Android Keystore via [LocalCipher] before it touches SharedPreferences —
 * the same protection the device secret already gets.
 */
object PinStore {
    private const val file = "paylix_app_lock"
    private const val iterations = 120_000
    private const val keyBits = 256
    private const val saltBytes = 16

    private fun prefs(context: Context) = context.getSharedPreferences(file, Context.MODE_PRIVATE)

    private class Record(
        var hash: String,
        var attempts: Int,
        var lockUntil: Long,
        var biometricEnabled: Boolean,
    )

    private fun read(context: Context): Record? {
        val raw = prefs(context).getString("record", null) ?: return null
        return try {
            val json = JSONObject(LocalCipher.decrypt(raw))
            Record(
                hash = json.optString("hash"),
                attempts = json.optInt("attempts", 0),
                lockUntil = json.optLong("lock_until", 0),
                biometricEnabled = json.optBoolean("biometric", false),
            )
        } catch (exception: Exception) {
            Log.w("PinStore", "Could not read the app-lock record.", exception)
            null
        }
    }

    private fun write(context: Context, record: Record): Boolean {
        val json = JSONObject()
            .put("hash", record.hash)
            .put("attempts", record.attempts)
            .put("lock_until", record.lockUntil)
            .put("biometric", record.biometricEnabled)
        val encrypted = try {
            LocalCipher.encrypt(json.toString())
        } catch (exception: Exception) {
            Log.w("PinStore", "Could not encrypt the app-lock record.", exception)
            return false
        }
        return prefs(context).edit().putString("record", encrypted).commit()
    }

    private fun hashPin(pin: String, salt: ByteArray): ByteArray {
        val spec = PBEKeySpec(pin.toCharArray(), salt, iterations, keyBits)
        return SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).encoded
    }

    fun hasPin(context: Context): Boolean = !read(context)?.hash.isNullOrEmpty()

    fun setPin(context: Context, pin: String): Boolean {
        val salt = ByteArray(saltBytes).also { SecureRandom().nextBytes(it) }
        val encoded = Base64.encodeToString(salt, Base64.NO_WRAP) + ":" +
            Base64.encodeToString(hashPin(pin, salt), Base64.NO_WRAP)
        val previous = read(context)
        val saved = write(
            context,
            Record(encoded, attempts = 0, lockUntil = 0, biometricEnabled = previous?.biometricEnabled ?: false),
        )
        if (saved) markSetupAnswered(context)
        return saved
    }

    /** True only when the PIN matches and no lockout is currently active. */
    fun verify(context: Context, pin: String): Boolean {
        val record = read(context) ?: return false
        if (record.hash.isEmpty() || System.currentTimeMillis() < record.lockUntil) return false
        val parts = record.hash.split(":", limit = 2)
        if (parts.size != 2) return false
        val salt = try {
            Base64.decode(parts[0], Base64.NO_WRAP)
        } catch (_: Exception) {
            return false
        }
        val expected = parts[1]
        val actual = Base64.encodeToString(hashPin(pin, salt), Base64.NO_WRAP)
        val ok = constantTimeEquals(expected, actual)
        if (ok) {
            write(context, record.copyClearAttempts())
        }
        return ok
    }

    private fun Record.copyClearAttempts(): Record {
        attempts = 0
        lockUntil = 0
        return this
    }

    /**
     * Counts a failed attempt and applies an escalating lockout
     * (5th failure: 30s, then 60s / 120s / 300s). Returns the lock deadline.
     */
    fun recordFailedAttempt(context: Context): Long {
        val record = read(context) ?: return 0
        record.attempts += 1
        val lockSeconds = when {
            record.attempts >= 10 -> 300L
            record.attempts >= 8 -> 120L
            record.attempts >= 6 -> 60L
            record.attempts >= 5 -> 30L
            else -> 0L
        }
        if (lockSeconds > 0) {
            record.lockUntil = System.currentTimeMillis() + lockSeconds * 1000
        }
        write(context, record)
        return record.lockUntil
    }

    fun lockedUntil(context: Context): Long = read(context)?.lockUntil ?: 0

    fun biometricEnabled(context: Context): Boolean = read(context)?.biometricEnabled ?: false

    /**
     * Turns the app gate on or off for the phone's biometric. Any existing PIN
     * hash is kept; a record is created when the user picks biometrics without
     * ever setting a PIN.
     */
    fun setBiometricEnabled(context: Context, enabled: Boolean): Boolean {
        val record = read(context) ?: Record(
            hash = "",
            attempts = 0,
            lockUntil = 0,
            biometricEnabled = false,
        )
        record.biometricEnabled = enabled
        val saved = write(context, record)
        if (saved && enabled) markSetupAnswered(context)
        return saved
    }

    /** Removes the PIN but keeps the biometric setting and the setup answer. */
    fun clearPin(context: Context): Boolean {
        val record = read(context)
            ?: return prefs(context).edit().remove("record").commit()
        return write(
            context,
            Record(
                hash = "",
                attempts = 0,
                lockUntil = 0,
                biometricEnabled = record.biometricEnabled,
            ),
        )
    }

    /** True once the user has either set a PIN or explicitly skipped setup. */
    fun setupAnswered(context: Context): Boolean =
        hasPin(context) || prefs(context).getBoolean("setup_answered", false)

    fun markSetupAnswered(context: Context): Boolean =
        prefs(context).edit().putBoolean("setup_answered", true).commit()

    private fun constantTimeEquals(a: String, b: String): Boolean {
        if (a.length != b.length) return false
        var diff = 0
        for (i in a.indices) diff = diff or (a[i].code - b[i].code)
        return diff == 0
    }
}
