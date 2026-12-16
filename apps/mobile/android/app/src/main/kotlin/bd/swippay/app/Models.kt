package bd.swippay.app

enum class PaymentState { WAITING, FORWARDED, REJECTED }

data class DeviceConfig(
    val serverUrl: String,
    val deviceId: String,
    val secret: String,
    val deviceName: String,
    val senderIds: List<String>,
    
    val configVersion: Int = 1,
) {
    fun copyWith(
        senderIds: List<String>? = null,
        configVersion: Int? = null,
    ): DeviceConfig = copy(
        senderIds = senderIds ?: this.senderIds,
        configVersion = configVersion ?: this.configVersion,
    )
}


data class AllowedSender(
    val id: String,
    val provider: String,
    val senderId: String,
    val status: String = "active",
    val source: String = "app_manual",
    val providerConfidence: String = "unconfirmed",
    val messageCount: Int = 0,
    val lastSeenAt: String? = null,
    val createdAt: String? = null,
) {
    val key: String get() = "$provider:$senderId"
    val providerName: String get() = providerLabel(provider)
    val active: Boolean get() = status == "active"
}


data class SenderCandidate(
    val address: String,
    val lastReceivedAt: Long,
    val messageCount: Int,
    val providerHint: String?,
)


data class InboxMessage(
    val provider: String,
    val address: String,
    val body: String,
    val receivedAt: String,
)


data class InboxImport(
    val messages: List<InboxMessage>,
    val matched: Int,
)


data class ImportState(
    val running: Boolean = false,
    val summary: ImportSummary? = null,
    val error: String? = null,
)


data class ImportSummary(
    val queued: Int,
    val skipped: Int,
    val senders: Int,
)

data class ProviderInfo(
    val provider: String,
    val displayName: String,
    val enabled: Boolean,
    val senderAddresses: List<String>,
    val confirmed: Boolean,
)


data class ConfigChange(
    val id: String,
    val action: String,
    val senderId: String,
    val provider: String,
    val actorType: String,
    val createdAt: String,
)


data class DeviceSummary(
    val deviceName: String,
    val merchantEmail: String,
    val monitoringState: String,
    val trustedSenders: Int,
    val activeSenders: Int,
    val configVersion: Int,
    val smsTotal: Int,
    val smsParsed: Int,
    val smsUnparsed: Int,
    val senderRejected: Int,
    val verifiedPayments: Int,
    val verifiedAmountPaisa: Long,
    val pendingPayments: Int,
    val rejectedPayments: Int,
    val underReview: Int,
    val fraudSuspected: Int,
    val openFraudEvents: Int,
    val lastSyncAt: String?,
)

data class PermissionState(
    val sms: Boolean,
    val notifications: Boolean,
    val inbox: Boolean = false,
)


fun providerLabel(provider: String): String = when (provider.lowercase()) {
    "bkash" -> "bKash"
    "nagad" -> "Nagad"
    "rocket" -> "Rocket"
    else -> provider
}
