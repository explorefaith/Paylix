import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../models/payment_message.dart';
import '../services/device_state.dart';
import '../theme.dart';
import '../widgets/ui.dart';

class MessageDetailScreen extends StatelessWidget {
  const MessageDetailScreen({super.key, required this.message, required this.state});

  final PaymentMessage message;
  final DeviceState state;

  String get _received {
    final at = message.receivedAt;
    if (at == null) return 'Unknown';
    final hh = at.hour % 12 == 0 ? 12 : at.hour % 12;
    final mm = at.minute.toString().padLeft(2, '0');
    return '${at.day}/${at.month}/${at.year}, $hh:$mm ${at.hour < 12 ? 'AM' : 'PM'}';
  }

  Future<void> _copy(BuildContext context, String label, String value) async {
    await Clipboard.setData(ClipboardData(text: value));
    if (!context.mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('$label copied')));
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return AnimatedBuilder(
      animation: state,
      builder: (context, _) {
        return Scaffold(
          appBar: AppBar(title: Text('${message.providerName} message')),
          body: SafeArea(
            child: ListView(
              padding: const EdgeInsets.fromLTRB(20, 4, 20, 32),
              children: [
                FadeSlideIn(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          ProviderBadge(provider: message.provider, size: 40),
                          const SizedBox(width: 10),
                          Expanded(
                            child: Text(
                              '${message.providerName} payment',
                              style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft),
                            ),
                          ),
                          const SizedBox(width: 8),
                          StatusPill(
                            label: message.stateLabel,
                            tone: switch (message.state) {
                              PaymentState.forwarded => 'success',
                              PaymentState.rejected => 'error',
                              PaymentState.waiting => 'warn',
                            },
                          ),
                        ],
                      ),
                      const SizedBox(height: 20),
                      Text(
                        message.amount != null ? message.amountLabel : 'Amount not read',
                        style: Theme.of(context).textTheme.displayMedium,
                      ),
                      const SizedBox(height: 6),
                      Text(
                        'From ${message.senderId.isEmpty ? 'unknown sender' : message.senderId}',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 24),
                PaylixCard(
                  padding: EdgeInsets.zero,
                  child: Column(
                    children: [
                      _Row(
                        label: 'Transaction ID',
                        value: message.trxId ?? 'Not found',
                        trailing: message.trxId == null
                            ? null
                            : IconButton(
                                tooltip: 'Copy transaction ID',
                                onPressed: () => _copy(context, 'Transaction ID', message.trxId!),
                                icon: Icon(Icons.copy_rounded, size: 18, color: palette.inkMute),
                              ),
                      ),
                      Divider(height: 1, color: palette.line),
                      _Row(label: 'Sender', value: message.senderId.isEmpty ? 'Unknown' : message.senderId),
                      Divider(height: 1, color: palette.line),
                      _Row(label: 'Reference', value: message.reference ?? 'Not found'),
                      Divider(height: 1, color: palette.line),
                      _Row(label: 'Received', value: _received),
                    ],
                  ),
                ),
                const SizedBox(height: 16),
                PaylixCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Forwarding', style: Theme.of(context).textTheme.titleMedium),
                      const SizedBox(height: 10),
                      Row(
                        children: [
                          StatusDot(color: switch (message.state) {
                            PaymentState.forwarded => palette.pine,
                            PaymentState.rejected => palette.clay,
                            PaymentState.waiting => palette.bronze,
                          }),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              switch (message.state) {
                                PaymentState.forwarded => 'Delivered to your Paylix server.',
                                PaymentState.rejected => 'The server rejected this message.',
                                PaymentState.waiting =>
                                  message.attempts == 0 ? 'Waiting in the local queue.' : 'Retried ${message.attempts} time${message.attempts == 1 ? '' : 's'}.',
                              },
                              style: Theme.of(context).textTheme.bodyMedium,
                            ),
                          ),
                        ],
                      ),
                      if (message.state == PaymentState.waiting) ...[
                        const SizedBox(height: 14),
                        OutlinedButton(
                          onPressed: state.busy ? null : () async {
                            final started = await state.retryNow();
                            if (!context.mounted) return;
                            ScaffoldMessenger.of(context).showSnackBar(
                              SnackBar(content: Text(started ? 'Retry started' : 'Could not start a retry')),
                            );
                          },
                          style: OutlinedButton.styleFrom(minimumSize: const Size.fromHeight(46)),
                          child: const Text('Retry now'),
                        ),
                      ],
                      if (message.state == PaymentState.rejected)
                        Padding(
                          padding: const EdgeInsets.only(top: 10),
                          child: Text(
                            'The server can reject a message when its sender is no longer allowed, or when your account is not active. Check the allowed senders on your dashboard.',
                            style: Theme.of(context).textTheme.bodySmall,
                          ),
                        ),
                    ],
                  ),
                ),
                const SizedBox(height: 16),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(Icons.lock_outline_rounded, size: 16, color: palette.inkMute),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Text(
                        'Paylix keeps only the amount, TrxID, reference and sender on this phone. The original SMS text is not stored in this history.',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _Row extends StatelessWidget {
  const _Row({required this.label, required this.value, this.trailing});

  final String label;
  final String value;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 14, 10, 14),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 118,
            child: Text(label, style: Theme.of(context).textTheme.bodySmall),
          ),
          Expanded(
            child: Text(
              value,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(fontWeight: FontWeight.w500),
            ),
          ),
          if (trailing != null) trailing!,
        ],
      ),
    );
  }
}
