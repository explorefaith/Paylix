import 'package:flutter/material.dart';

import '../models/device_config.dart';
import '../services/device_channel.dart';
import '../theme.dart';
import '../widgets/ui.dart';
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
    final palette = context.palette;
    final permissions = _permissions;
    return Scaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(22, 16, 22, 32),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              FadeSlideIn(
                child: Row(
                  children: [
                    PaylixMark(size: 26, color: palette.ink),
                    const SizedBox(width: 10),
                    Text('Paylix', style: Theme.of(context).textTheme.titleLarge),
                  ],
                ),
              ),
              const SizedBox(height: 36),
              FadeSlideIn(
                delay: 60,
                child: Text(
                  'Payments,\nverified at\nthe source.',
                  style: MediaQuery.sizeOf(context).width < 360
                      ? Theme.of(context).textTheme.headlineMedium
                      : Theme.of(context).textTheme.displayMedium,
                ),
              ),
              const SizedBox(height: 18),
              FadeSlideIn(
                delay: 120,
                child: Text(
                  'Paylix reads payment SMS from senders you choose, so your store can confirm an order without you checking your phone.',
                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft),
                ),
              ),
              const SizedBox(height: 28),
              const FadeSlideIn(
                delay: 180,
                child: PaylixCard(
                  padding: EdgeInsets.all(8),
                  child: Column(
                    children: [
                      _Fact(
                        icon: Icons.sms_outlined,
                        title: 'Only allowed senders',
                        body: 'Messages from every other sender stay on the phone.',
                      ),
                      _Fact(
                        icon: Icons.lock_outline_rounded,
                        title: 'OTPs never leave',
                        body: 'PIN and one-time codes are dropped before any upload.',
                      ),
                      _Fact(
                        icon: Icons.autorenew_rounded,
                        title: 'Retries on its own',
                        body: 'A weak connection does not lose a payment message.',
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(height: 28),
              FadeSlideIn(
                delay: 240,
                child: Row(
                  children: [
                    Expanded(child: Text('Phone access', style: Theme.of(context).textTheme.titleMedium)),
                    const SizedBox(width: 8),
                    StatusPill(
                      label: _ready ? 'Ready' : 'Needed',
                      tone: _ready ? 'success' : 'warn',
                      compact: true,
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 10),
              _PermissionRow(label: 'Receive SMS', granted: permissions?.sms),
              _PermissionRow(label: 'Show notifications', granted: permissions?.notifications),
              const SizedBox(height: 18),
              if (!_ready) ...[
                FilledButton(
                  onPressed: _busy ? null : _request,
                  child: Text(_busy ? 'Asking Android…' : 'Allow SMS and notifications'),
                ),
                const SizedBox(height: 10),
                OutlinedButton(
                  onPressed: () => DeviceChannel.openSettings(),
                  child: const Text('Open app settings'),
                ),
              ] else
                FilledButton(
                  onPressed: _opening ? null : _openPairing,
                  child: Text(_opening ? 'Opening…' : 'Pair this phone'),
                ),
              if (!_ready && permissions != null)
                Padding(
                  padding: const EdgeInsets.only(top: 10),
                  child: Text(
                    'Both permissions are required before a phone can forward payment messages.',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ),
              if (_error != null)
                Padding(
                  padding: const EdgeInsets.only(top: 12),
                  child: Text(_error!, style: TextStyle(color: palette.clay)),
                ),
              const SizedBox(height: 26),
              Divider(color: palette.line),
              const SizedBox(height: 14),
              Text(
                'Paylix is independent and not affiliated with bKash or Nagad. It never holds or moves money.',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
        ),
      ),
    );
  }

}

class _Fact extends StatelessWidget {
  const _Fact({required this.icon, required this.title, required this.body});

  final IconData icon;
  final String title;
  final String body;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: 20, color: palette.bronze),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: Theme.of(context).textTheme.titleSmall),
                const SizedBox(height: 2),
                Text(body, style: Theme.of(context).textTheme.bodySmall),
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
  final bool? granted;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final value = granted;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: 2),
            child: Icon(
              value == null
                  ? Icons.circle_outlined
                  : value
                      ? Icons.check_circle_rounded
                      : Icons.error_outline_rounded,
              size: 18,
              color: value == true ? palette.pine : value == false ? palette.clay : palette.field,
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(label, style: Theme.of(context).textTheme.bodyMedium),
                Text(
                  value == null ? 'Checking' : value ? 'Allowed' : 'Not allowed',
                  style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: value == false ? palette.clay : palette.inkSoft,
                      ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
