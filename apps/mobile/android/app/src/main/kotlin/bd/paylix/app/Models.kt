package bd.paylix.app

enum class PaymentState { WAITING, FORWARDED, REJECTED }

data class DeviceConfig(
    val serverUrl: String,
    val deviceId: String,
    val secret: String,
    val deviceName: String,
    val senderIds: List<String>,
) {
    fun copyWith(senderIds: List<String>? = null): DeviceConfig =
        copy(senderIds = senderIds ?: this.senderIds)
}

data class AllowedSender(
    val id: String,
    val provider: String,
    val senderId: String,
) {
    val key: String get() = "$provider:$senderId"
    val providerName: String get() = if (provider == "bkash") "bKash" else "Nagad"
}

data class PermissionState(
    val sms: Boolean,
    val notifications: Boolean,
)
