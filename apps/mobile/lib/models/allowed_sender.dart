class AllowedSender {
  const AllowedSender({required this.id, required this.provider, required this.senderId});

  final String id;
  final String provider;
  final String senderId;

  String get key => '$provider:$senderId';

  factory AllowedSender.fromJson(Map<String, dynamic> json) {
    return AllowedSender(
      id: json['id'] as String,
      provider: json['provider'] as String,
      senderId: json['sender_id'] as String,
    );
  }

  String get providerName => provider == 'bkash' ? 'bKash' : 'Nagad';
}
