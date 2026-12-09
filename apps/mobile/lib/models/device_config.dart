class DeviceConfig {
  const DeviceConfig({
    required this.serverUrl,
    required this.deviceId,
    required this.secret,
    required this.deviceName,
    required this.senderIds,
  });

  final String serverUrl;
  final String deviceId;
  final String secret;
  final String deviceName;
  final List<String> senderIds;

  DeviceConfig copyWith({List<String>? senderIds}) {
    return DeviceConfig(
      serverUrl: serverUrl,
      deviceId: deviceId,
      secret: secret,
      deviceName: deviceName,
      senderIds: senderIds ?? this.senderIds,
    );
  }

  factory DeviceConfig.fromJson(Map<String, dynamic> json) {
    return DeviceConfig(
      serverUrl: json['server_url'] as String,
      deviceId: json['device_id'] as String,
      secret: json['secret'] as String,
      deviceName: json['device_name'] as String,
      senderIds: (json['sender_ids'] as List<dynamic>? ?? <dynamic>[]).cast<String>(),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'server_url': serverUrl,
      'device_id': deviceId,
      'secret': secret,
      'device_name': deviceName,
      'sender_ids': senderIds,
    };
  }
}
