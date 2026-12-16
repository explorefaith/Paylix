package bd.swippay.app


object ApiConfig {
    
    const val DEFAULT_URL = "https://swippay.vercel.app/backend"

    
    const val EMULATOR_URL = "http://10.0.2.2:8080"

    
    fun normalize(value: String): String = value.trim().trimEnd('/')

    
    fun looksUsable(value: String): Boolean {
        val trimmed = normalize(value)
        if (trimmed.length !in 12..200) return false
        return trimmed.startsWith("https://") || trimmed.startsWith("http://")
    }
}
