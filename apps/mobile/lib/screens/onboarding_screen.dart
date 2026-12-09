import 'package:flutter/material.dart';

import '../models/device_config.dart';
import '../services/device_channel.dart';
import '../theme.dart';
import 'pairing_screen.dart';

class OnboardingScreen extends StatefulWidget {
  const OnboardingScreen({super.key, required this.onPaired});

  final ValueChanged<DeviceConfig> onPaired;

  @override
  State<OnboardingScreen> createState() => _OnboardingScreenState();
}

class _OnboardingScreenState extends State<OnboardingScreen> {
  PermissionState? _permissions;
  bool _busy = false;
  bool _opening = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _refreshPermissions();
  }

  Future<void> _refreshPermissions() async {
    try {
      final value = await DeviceChannel.permissions();
      if (!mounted) return;
      setState(() {
        _permissions = value;
        _error = null;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() => _error = 'Could not read the Android permission state.');
    }
  }

  Future<void> _request() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await DeviceChannel.requestPermissions();
      await _refreshPermissions();
    } catch (_) {
      if (mounted) setState(() => _error = 'The permission request did not complete.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _openPairing() async {
    if (_opening) return;
    setState(() => _opening = true);
    try {
      final result = await Navigator.of(context).push<DeviceConfig>(
        MaterialPageRoute(builder: (_) => const PairingScreen()),
      );
      if (!mounted) return;
      if (result != null) {
        widget.onPaired(result);
      }
    } finally {
      if (mounted) setState(() => _opening = false);
    }
  }

  bool get _ready => _permissions?.sms == true && _permissions?.notifications == true;

  @override
  Widget build(BuildContext context) {
    final permissions = _permissions;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Paylix', maxLines: 1, overflow: TextOverflow.ellipsis),
      ),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(24, 16, 24, 40),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Container(width: 48, height: 2, color: margin),
              const SizedBox(height: 24),
              Text('Read payments,\nnot people.', style: Theme.of(context).textTheme.displaySmall),
              const SizedBox(height: 24),
              const Text(
                'Paylix reads payment SMS from senders you allow and sends them to your Paylix account. Your store asks Paylix before it fulfils an order.',
              ),
              const SizedBox(height: 32),
              const _Explainer(icon: Icons.sms_outlined, title: 'Only allowed senders', body: 'The phone checks the sender first. Messages from every other sender stay on the phone.'),
              const _Explainer(icon: Icons.lock_outline, title: 'OTPs and PINs stay away', body: 'Messages that look like an OTP or PIN are dropped on this phone and never uploaded.'),
              const _Explainer(icon: Icons.visibility_outlined, title: 'A visible foreground service', body: 'Android shows a persistent notification while forwarding is on. Paylix has no hidden or stealth mode.'),
              const SizedBox(height: 32),
              Text('Permissions', style: Theme.of(context).textTheme.titleLarge),
              const SizedBox(height: 8),
              const Text('Paylix needs SMS access to receive payment messages, and notification access so Android can show the ongoing service.'),
              const SizedBox(height: 16),
              _PermissionRow(label: 'Receive SMS', granted: permissions?.sms == true),
              _PermissionRow(label: 'Show notifications', granted: permissions?.notifications == true),
              const SizedBox(height: 24),
              if (permissions?.sms != true || permissions?.notifications != true) ...[
                FilledButton(
                  onPressed: _busy ? null : _request,
                  child: Text(_busy ? 'Asking Android...' : 'Allow SMS and notifications'),
                ),
                const SizedBox(height: 12),
                OutlinedButton(
                  onPressed: () => DeviceChannel.openSettings(),
                  child: const Text('Open app settings'),
                ),
              ] else
                FilledButton(
                  onPressed: _opening ? null : _openPairing,
                  child: const Text('Pair this phone'),
                ),
              if (!_ready && permissions != null) ...[
                const SizedBox(height: 12),
                Text('Both permissions are required for a paired phone that can forward payment messages.', style: Theme.of(context).textTheme.bodySmall),
              ],
              if (_error != null) ...[
                const SizedBox(height: 16),
                Text(_error!, style: const TextStyle(color: margin)),
              ],
              const SizedBox(height: 32),
              const Divider(),
              const SizedBox(height: 16),
              Text(
                'Paylix is independent and not affiliated with bKash or Nagad. It never holds or moves money. It is in early development.',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _Explainer extends StatelessWidget {
  const _Explainer({required this.icon, required this.title, required this.body});

  final IconData icon;
  final String title;
  final String body;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 20),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: 2),
            child: Icon(icon, size: 22, color: pen),
          ),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: Theme.of(context).textTheme.titleMedium),
                const SizedBox(height: 2),
                Text(body, style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: muted)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _PermissionRow extends StatelessWidget {
  const _PermissionRow({required this.label, required this.granted});

  final String label;
  final bool granted;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        children: [
          Icon(granted ? Icons.check_circle_outline : Icons.circle_outlined, color: granted ? verified : muted, size: 20),
          const SizedBox(width: 12),
          Expanded(child: Text(label)),
          Flexible(
            child: Text(
              granted ? 'Allowed' : 'Not allowed',
              textAlign: TextAlign.end,
              style: Theme.of(context).textTheme.bodySmall?.copyWith(color: granted ? verified : muted),
            ),
          ),
        ],
      ),
    );
  }
}
