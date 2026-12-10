import 'package:flutter/material.dart';

import '../models/allowed_sender.dart';
import '../models/device_config.dart';
import '../services/api_client.dart';
import '../services/device_channel.dart';
import '../services/secure_config.dart';
import '../theme.dart';
import '../widgets/ui.dart';

class SmsConfigScreen extends StatefulWidget {
  const SmsConfigScreen({super.key, required this.config});

  final DeviceConfig config;

  @override
  State<SmsConfigScreen> createState() => _SmsConfigScreenState();
}

class _SmsConfigScreenState extends State<SmsConfigScreen> {
  List<AllowedSender> _senders = const [];
  late Set<String> _selected;
  PermissionState? _permissions;
  bool _loading = true;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _selected = widget.config.senderIds.toSet();
    _load();
    _loadPermissions();
  }

  Future<void> _loadPermissions() async {
    try {
      final value = await DeviceChannel.permissions();
      if (mounted) setState(() => _permissions = value);
    } catch (_) {}
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final senders = await ApiClient(baseUrl: widget.config.serverUrl).senders(widget.config);
      if (!mounted) return;
      setState(() {
        _senders = senders;
        _selected = _selected.intersection(senders.map((sender) => sender.key).toSet());
        _loading = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = error is ApiException ? error.message : 'Could not load the sender list.';
      });
    }
  }

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final senderIds = _selected.toList(growable: false);
      await DeviceChannel.setSenders(senderIds);
      final updated = widget.config.copyWith(senderIds: senderIds);
      await SecureConfig.save(updated);
      if (!mounted) return;
      Navigator.of(context).pop(updated);
    } catch (_) {
      if (!mounted) return;
      setState(() => _error = 'Could not save the phone allowlist.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final smsReady = _permissions?.sms == true;
    return Scaffold(
      appBar: AppBar(title: const Text('SMS configuration')),
      body: SafeArea(
        child: Column(
          children: [
            Expanded(
              child: ListView(
                padding: const EdgeInsets.fromLTRB(20, 4, 20, 24),
                children: [
                  PaylixCard(
                    padding: const EdgeInsets.all(16),
                    child: Row(
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text('SMS access', style: Theme.of(context).textTheme.titleMedium),
                              const SizedBox(height: 2),
                              Text(
                                'Needed to receive payment messages.',
                                style: Theme.of(context).textTheme.bodySmall,
                              ),
                            ],
                          ),
                        ),
                        StatusPill(
                          label: smsReady ? 'Allowed' : 'Not allowed',
                          tone: smsReady ? 'success' : 'error',
                          compact: true,
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 14),
                  PaylixCard(
                    color: palette.tint,
                    padding: const EdgeInsets.all(16),
                    child: Text(
                      'Paylix reads only SMS from the senders below. Messages that look like an OTP or PIN are dropped before upload, and the original text is never stored in your history.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ),
                  const SizedBox(height: 24),
                  Row(
                    children: [
                      Expanded(child: Text('Allowed senders', style: Theme.of(context).textTheme.titleMedium)),
                      IconButton(
                        onPressed: _loading ? null : _load,
                        tooltip: 'Refresh sender list',
                        icon: Icon(Icons.refresh_rounded, size: 20, color: palette.inkSoft),
                      ),
                    ],
                  ),
                  const SizedBox(height: 4),
                  Text(
                    'Add or remove senders in your Paylix dashboard, then refresh here.',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                  const SizedBox(height: 14),
                  if (_loading)
                    const Padding(
                      padding: EdgeInsets.symmetric(vertical: 32),
                      child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
                    )
                  else if (_senders.isEmpty)
                    PaylixCard(
                      child: Text(
                        'No sender is allowed in your Paylix account yet. Add one on the dashboard, then refresh.',
                        style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft),
                      ),
                    )
                  else
                    PaylixCard(
                      padding: EdgeInsets.zero,
                      child: Column(
                        children: [
                          for (var index = 0; index < _senders.length; index++) ...[
                            if (index > 0) Divider(height: 1, color: palette.line, indent: 62),
                            CheckboxListTile(
                              contentPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 2),
                              value: _selected.contains(_senders[index].key),
                              title: Text(_senders[index].senderId, style: Theme.of(context).textTheme.titleMedium),
                              subtitle: Text(_senders[index].providerName, style: Theme.of(context).textTheme.bodySmall),
                              controlAffinity: ListTileControlAffinity.leading,
                              onChanged: (value) {
                                setState(() {
                                  if (value == true) {
                                    _selected.add(_senders[index].key);
                                  } else {
                                    _selected.remove(_senders[index].key);
                                  }
                                });
                              },
                            ),
                          ],
                        ],
                      ),
                    ),
                  if (_error != null)
                    Padding(
                      padding: const EdgeInsets.only(top: 12),
                      child: Text(_error!, style: TextStyle(color: palette.clay)),
                    ),
                ],
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
              child: FilledButton(
                onPressed: _busy || _loading ? null : _save,
                child: Text(_busy ? 'Saving…' : 'Save on this phone'),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
