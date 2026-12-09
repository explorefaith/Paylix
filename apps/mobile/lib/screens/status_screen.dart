import 'dart:async';

import 'package:flutter/material.dart';

import '../models/device_config.dart';
import '../services/device_channel.dart';
import '../services/secure_config.dart';
import '../theme.dart';
import 'senders_screen.dart';

class StatusScreen extends StatefulWidget {
  const StatusScreen({super.key, required this.config, required this.onDisconnected});

  final DeviceConfig config;
  final VoidCallback onDisconnected;

  @override
  State<StatusScreen> createState() => _StatusScreenState();
}

class _StatusScreenState extends State<StatusScreen> {
  late DeviceConfig _config;
  DeviceStatus? _status;
  PermissionState? _permissions;
  Timer? _timer;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _config = widget.config;
    _refresh();
    _timer = Timer.periodic(const Duration(seconds: 5), (_) => _refresh());
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _refresh() async {
    try {
      final status = await DeviceChannel.status();
      final permissions = await DeviceChannel.permissions();
      if (!mounted) return;
      setState(() {
        _status = status;
        _permissions = permissions;
        _error = null;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() => _error = 'Could not read the phone service state.');
    }
  }

  Future<void> _toggle() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      if (_status?.running == true) {
        await DeviceChannel.pause();
      } else {
        await DeviceChannel.resume();
      }
      await _refresh();
    } catch (_) {
      if (mounted) setState(() => _error = 'Could not change forwarding.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _manageSenders() async {
    final updated = await Navigator.of(context).push<DeviceConfig>(
      MaterialPageRoute(builder: (_) => SendersScreen(config: _config)),
    );
    if (!mounted) return;
    if (updated != null) {
      setState(() => _config = updated);
    }
  }

  Future<void> _disconnect() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Disconnect this phone?'),
        content: const Text('Forwarding stops and the queued messages are deleted. You will need a new pairing code to connect again.'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Keep paired')),
          TextButton(onPressed: () => Navigator.pop(context, true), child: const Text('Disconnect', style: TextStyle(color: margin))),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await DeviceChannel.disconnect();
      await SecureConfig.clear();
      if (mounted) widget.onDisconnected();
    } catch (_) {
      if (mounted) setState(() => _error = 'Could not disconnect the device.');
    }
  }

  @override
  Widget build(BuildContext context) {
    final running = _status?.running == true;
    final permissionsReady = _permissions?.sms == true && _permissions?.notifications == true;
    final queued = _status?.queued ?? 0;
    final senderCount = _config.senderIds.length;
    final statusText = !permissionsReady
        ? 'A required Android permission is off.'
        : running
            ? 'Forwarding is on.'
            : 'Forwarding is paused.';
    return Scaffold(
      appBar: AppBar(
        title: const Text('Paylix', maxLines: 1, overflow: TextOverflow.ellipsis),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 24),
            child: Center(
              child: Text(
                running ? 'On' : 'Off',
                style: Theme.of(context).textTheme.bodySmall?.copyWith(color: running ? verified : muted),
              ),
            ),
          ),
        ],
      ),
      body: SafeArea(
        child: RefreshIndicator(
          onRefresh: _refresh,
          child: ListView(
            padding: const EdgeInsets.fromLTRB(24, 16, 24, 40),
            children: [
              Container(width: 48, height: 2, color: running ? verified : margin),
              const SizedBox(height: 24),
              Text(statusText, style: Theme.of(context).textTheme.headlineMedium),
              const SizedBox(height: 8),
              Text(_config.deviceName, style: Theme.of(context).textTheme.bodySmall),
              if (!permissionsReady) ...[
                const SizedBox(height: 16),
                OutlinedButton(onPressed: () => DeviceChannel.openSettings(), child: const Text('Open Android settings')),
              ],
              if (_error != null) ...[
                const SizedBox(height: 16),
                Text(_error!, style: const TextStyle(color: margin)),
              ],
              const SizedBox(height: 32),
              Row(
                children: [
                  Expanded(child: _Count(label: 'Queued messages', value: queued.toString())),
                  const SizedBox(width: 16),
                  Expanded(child: _Count(label: 'Allowed senders', value: senderCount.toString())),
                ],
              ),
              const SizedBox(height: 32),
              FilledButton(
                onPressed: _busy ? null : _toggle,
                child: Text(running ? 'Pause forwarding' : 'Resume forwarding'),
              ),
              const SizedBox(height: 12),
              OutlinedButton(onPressed: _manageSenders, child: const Text('Manage allowed senders')),
              const SizedBox(height: 32),
              Text('How a message travels', style: Theme.of(context).textTheme.titleLarge),
              const SizedBox(height: 12),
              const _Step(number: '1', text: 'An SMS arrives from a sender you allowed.'),
              const _Step(number: '2', text: 'An OTP or PIN match is dropped on this phone.'),
              const _Step(number: '3', text: 'The message waits in an encrypted local queue.'),
              const _Step(number: '4', text: 'Paylix signs the upload and keeps retrying while offline.'),
              const SizedBox(height: 24),
              Text(
                'The foreground service is visible in the notification shade. Paylix does not hide the app, its icon, or its notification. Pausing stops forwarding without unpairing.',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const SizedBox(height: 32),
              const Divider(),
              const SizedBox(height: 16),
              TextButton(
                onPressed: _disconnect,
                child: const Text('Disconnect this phone', style: TextStyle(color: margin)),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _Count extends StatelessWidget {
  const _Count({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(value, style: Theme.of(context).textTheme.headlineMedium),
        Text(label, style: Theme.of(context).textTheme.bodySmall),
      ],
    );
  }
}

class _Step extends StatelessWidget {
  const _Step({required this.number, required this.text});

  final String number;
  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            constraints: const BoxConstraints(minWidth: 24, minHeight: 24),
            padding: const EdgeInsets.all(4),
            alignment: Alignment.center,
            decoration: BoxDecoration(border: Border.all(color: ruled), shape: BoxShape.circle),
            child: Text(number, style: Theme.of(context).textTheme.bodySmall),
          ),
          const SizedBox(width: 12),
          Expanded(child: Text(text, style: const TextStyle(height: 1.45))),
        ],
      ),
    );
  }
}
