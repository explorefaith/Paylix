package bd.paylix.app

/**
 * Where a phone sends its requests before it is paired.
 *
 * The production server is the site's own proxy: https://verify-paylix.vercel.app/backend
 * forwards to the Go API. A release build must never ship an emulator address,
 * because 10.0.2.2 only means "the developer's machine" inside an emulator — a
 * real phone can never reach it, and pairing has no other way in.
 */
object ApiConfig {
    /** The production server. Release builds use this. */
    const val DEFAULT_URL = "https://verify-paylix.vercel.app/backend"

    /** How an emulator reaches a server running on the developer's machine. */
    const val EMULATOR_URL = "http://10.0.2.2:8080"

    /** Trims surrounding space and a trailing slash, so paths never double up. */
    fun normalize(value: String): String = value.trim().trimEnd('/')

    /** A server address has to be an absolute http(s) URL. */
    fun looksUsable(value: String): Boolean {
        val trimmed = normalize(value)
        if (trimmed.length !in 12..200) return false
        return trimmed.startsWith("https://") || trimmed.startsWith("http://")
    }
}
