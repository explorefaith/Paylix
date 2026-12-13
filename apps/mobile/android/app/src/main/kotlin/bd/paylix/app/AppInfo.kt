package bd.paylix.app

/**
 * Identity of this build. The version is reported to the server so the dashboard
 * can show which build a phone is running.
 */
object AppInfo {
    const val VERSION = "0.3.0"

    /** The version line shown on the About and More screens. */
    const val VERSION_LABEL = "Version $VERSION · Early development"

    /** The oldest configuration version this build understands. */
    const val CONFIG_VERSION_MIN = 1
}
