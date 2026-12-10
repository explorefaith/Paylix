import 'package:flutter/material.dart';

import '../services/device_channel.dart';
import '../services/device_state.dart';
import '../services/secure_config.dart';
import '../theme.dart';
import '../widgets/ui.dart';

class AccountScreen extends StatelessWidget {
  const AccountScreen({super.key, required this.state, required this.onDisconnected});

  final DeviceState state;
  final VoidCallback onDisconnected;

  Future<void> _disconnect(BuildContext context) async {
    final palette = context.palette;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Disconnect this phone?'),
        content: const Text(
          'Forwarding stops and the queued messages are deleted. You will need a new pairing code to connect again.',
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Keep paired')),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: Text('Disconnect', style: TextStyle(color: palette.clay)),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await DeviceChannel.disconnect();
      await SecureConfig.clear();
      if (!context.mounted) return;
      Navigator.of(context).popUntil((route) => route.isFirst);
      onDisconnected();
    } catch (_) {
      if (!context.mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Could not disconnect this phone')));
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final host = Uri.tryParse(state.config.serverUrl)?.host ?? state.config.serverUrl;
    final shortId = state.config.deviceId.length > 12
        ? '${state.config.deviceId.substring(0, 8)}…${state.config.deviceId.substring(state.config.deviceId.length - 4)}'
        : state.config.deviceId;
    return AnimatedBuilder(
      animation: state,
      builder: (context, _) {
        return Scaffold(
          appBar: AppBar(title: const Text('This phone')),
          body: SafeArea(
            child: ListView(
              padding: const EdgeInsets.fromLTRB(20, 4, 20, 32),
              children: [
                PaylixCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Container(
                            width: 52,
                            height: 52,
                            decoration: BoxDecoration(color: palette.bronzeSoft, borderRadius: BorderRadius.circular(16)),
                            child: Icon(Icons.phone_android_rounded, color: palette.bronze, size: 26),
                          ),
                          const SizedBox(width: 14),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(state.config.deviceName, style: Theme.of(context).textTheme.titleLarge),
                                const SizedBox(height: 2),
                                Text('Paired device', style: Theme.of(context).textTheme.bodySmall),
                              ],
                            ),
                          ),
                          StatusPill(
                            label: state.permissionsReady ? (state.running ? 'Active' : 'Paused') : 'Attention',
                            tone: state.permissionsReady ? (state.running ? 'success' : 'warn') : 'error',
                            compact: true,
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 20),
                Text('Connection', style: Theme.of(context).textTheme.labelMedium),
                const SizedBox(height: 8),
                PaylixCard(
                  padding: EdgeInsets.zero,
                  child: Column(
                    children: [
                      _InfoRow(label: 'Server', value: host),
                      Divider(height: 1, color: palette.line),
                      _InfoRow(label: 'Device ID', value: shortId),
                      Divider(height: 1, color: palette.line),
                      _InfoRow(label: 'Allowed senders', value: state.config.senderIds.length.toString()),
                      Divider(height: 1, color: palette.line),
                      _InfoRow(label: 'Queue', value: '${state.queued} waiting'),
                      Divider(height: 1, color: palette.line),
                      _InfoRow(label: 'Payment history', value: '${state.messages.length} on this phone'),
                    ],
                  ),
                ),
                const SizedBox(height: 16),
                Text(
                  'The device secret is stored in the Android Keystore and signs each upload. It is never shown here. Revoke this phone from your Paylix dashboard to stop its requests immediately.',
                  style: Theme.of(context).textTheme.bodySmall,
                  textAlign: TextAlign.start,
                ),
                const SizedBox(height: 28),
                OutlinedButton.icon(
                  onPressed: () => _disconnect(context),
                  icon: Icon(Icons.link_off_rounded, size: 18, color: palette.clay),
                  label: Text('Disconnect this phone', style: TextStyle(color: palette.clay)),
                  style: OutlinedButton.styleFrom(side: BorderSide(color: palette.line)),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 15),
      child: Row(
        children: [
          Expanded(child: Text(label, style: Theme.of(context).textTheme.bodySmall)),
          Text(value, style: Theme.of(context).textTheme.bodyMedium?.copyWith(fontWeight: FontWeight.w500)),
        ],
      ),
    );
  }
}
