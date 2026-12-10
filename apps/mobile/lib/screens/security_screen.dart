import 'package:flutter/material.dart';

import '../services/device_state.dart';
import '../theme.dart';
import '../widgets/ui.dart';

class SecurityScreen extends StatefulWidget {
  const SecurityScreen({super.key, required this.state});

  final DeviceState state;

  @override
  State<SecurityScreen> createState() => _SecurityScreenState();
}

class _SecurityScreenState extends State<SecurityScreen> {
  bool _clearing = false;

  Future<void> _clear() async {
    final palette = context.palette;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Clear payment history?'),
        content: const Text(
          'The amount, TrxID and reference of every message on this phone are deleted. Messages still waiting to send are not affected.',
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Keep history')),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: Text('Clear', style: TextStyle(color: palette.clay)),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    setState(() => _clearing = true);
    try {
      await widget.state.clearHistory();
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Payment history cleared')));
    } catch (_) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Could not clear the history')));
    } finally {
      if (mounted) setState(() => _clearing = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Scaffold(
      appBar: AppBar(title: const Text('Security & privacy')),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(20, 4, 20, 32),
          children: [
            Text(
              'Small surface,\nby design.',
              style: MediaQuery.sizeOf(context).width < 360
                  ? Theme.of(context).textTheme.headlineMedium
                  : Theme.of(context).textTheme.displayMedium,
            ),
            const SizedBox(height: 10),
            Text(
              'Paylix keeps the least data it can and keeps it on this phone.',
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft),
            ),
            const SizedBox(height: 24),
            Text('On this phone', style: Theme.of(context).textTheme.labelMedium),
            const SizedBox(height: 8),
            const SettingGroup(
              children: [
                SettingTile(
                  icon: Icons.key_rounded,
                  title: 'Device secret',
                  subtitle: 'Encrypted with the Android Keystore. Never shown in the app.',
                ),
                SettingTile(
                  icon: Icons.history_rounded,
                  title: 'Payment history',
                  subtitle: 'Amount, TrxID, reference and sender. Up to 500 messages.',
                ),
                SettingTile(
                  icon: Icons.schedule_rounded,
                  title: 'Upload queue',
                  subtitle: 'Encrypted, and cleared as soon as the server accepts a message.',
                ),
              ],
            ),
            const SizedBox(height: 24),
            Text('What leaves the phone', style: Theme.of(context).textTheme.labelMedium),
            const SizedBox(height: 8),
            PaylixCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Only a payment message from an allowed sender is signed and sent, with the device ID. Paylix does not send your contacts, location, other SMS or app usage.',
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft),
                  ),
                  const SizedBox(height: 14),
                  Divider(color: palette.line),
                  const SizedBox(height: 14),
                  Text(
                    'Messages that look like an OTP or PIN are dropped on this phone. The original SMS text is not kept in your payment history.',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ],
              ),
            ),
            const SizedBox(height: 24),
            Text('Local history', style: Theme.of(context).textTheme.labelMedium),
            const SizedBox(height: 8),
            PaylixCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    '${widget.state.messages.length} payment message${widget.state.messages.length == 1 ? '' : 's'} stored on this phone.',
                    style: Theme.of(context).textTheme.bodyMedium,
                  ),
                  const SizedBox(height: 14),
                  OutlinedButton(
                    onPressed: _clearing || widget.state.messages.isEmpty ? null : _clear,
                    style: OutlinedButton.styleFrom(minimumSize: const Size.fromHeight(46)),
                    child: Text(_clearing ? 'Clearing…' : 'Clear payment history'),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 20),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(Icons.info_outline_rounded, size: 16, color: palette.inkMute),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    'Unpairing this phone deletes the secret and the queue. Your Paylix account history stays on the server.',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
