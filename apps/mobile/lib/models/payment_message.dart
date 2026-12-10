enum PaymentState { waiting, forwarded, rejected }

class PaymentMessage {
  const PaymentMessage({
    required this.id,
    required this.provider,
    required this.senderId,
    required this.amount,
    required this.trxId,
    required this.reference,
    required this.receivedAt,
    required this.state,
    required this.attempts,
  });

  final String id;
  final String provider;
  final String senderId;
  final String? amount;
  final String? trxId;
  final String? reference;
  final DateTime? receivedAt;
  final PaymentState state;
  final int attempts;

  String get providerName => provider == 'nagad' ? 'Nagad' : 'bKash';

  String get stateLabel => switch (state) {
        PaymentState.forwarded => 'Forwarded',
        PaymentState.rejected => 'Rejected',
        PaymentState.waiting => attempts > 0 ? 'Retrying' : 'Waiting',
      };

  String get amountLabel {
    final value = amount == null ? null : double.tryParse(amount!);
    if (value == null) return '—';
    final parts = value.toStringAsFixed(2).split('.');
    final digits = parts[0];
    final buffer = StringBuffer();
    for (var index = 0; index < digits.length; index++) {
      if (index > 0 && (digits.length - index) % 3 == 0) buffer.write(',');
      buffer.write(digits[index]);
    }
    return '৳$buffer.${parts[1]}';
  }

  bool get isParsed => amount != null && trxId != null;

  factory PaymentMessage.fromMap(Map<dynamic, dynamic> map) {
    final rawState = map['status'] as String? ?? 'waiting';
    return PaymentMessage(
      id: map['id'] as String? ?? '',
      provider: map['provider'] as String? ?? 'bkash',
      senderId: map['sender_id'] as String? ?? '',
      amount: map['amount'] as String?,
      trxId: map['trx_id'] as String?,
      reference: map['reference'] as String?,
      receivedAt: DateTime.tryParse(map['received_at'] as String? ?? '')?.toLocal(),
      state: switch (rawState) {
        'forwarded' => PaymentState.forwarded,
        'rejected' => PaymentState.rejected,
        _ => PaymentState.waiting,
      },
      attempts: map['attempts'] as int? ?? 0,
    );
  }
}
