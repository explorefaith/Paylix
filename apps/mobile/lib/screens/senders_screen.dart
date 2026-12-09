import 'package:flutter/material.dart';

import '../models/allowed_sender.dart';
import '../models/device_config.dart';
import '../services/api_client.dart';
import '../services/device_channel.dart';
import '../services/secure_config.dart';
import '../theme.dart';

class SendersScreen extends StatefulWidget {
  const SendersScreen({super.key, required this.config});

  final DeviceConfig config;

  @override
  State<SendersScreen> createState() => _SendersScreenState();
}

class _SendersScreenState extends State<SendersScreen> {
  List<AllowedSender> _senders = const [];
  late Set<String> _selected;
  bool _loading = true;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _selected = widget.config.senderIds.toSet();
    _load();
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
    return Scaffold(
      appBar: AppBar(
        title: const Text('Allowed senders', maxLines: 1, overflow: TextOverflow.ellipsis),
      ),
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(24, 8, 24, 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text('Choose which senders this phone may forward. Paylix still checks the same list on the server.'),
              const SizedBox(height: 8),
              Text('Add or remove senders in the Paylix dashboard, then refresh here.', style: Theme.of(context).textTheme.bodySmall),
              const SizedBox(height: 24),
              if (_loading) const Center(child: CircularProgressIndicator()),
              if (_error != null) ...[
                Text(_error!, style: const TextStyle(color: margin)),
                const SizedBox(height: 12),
              ],
              Expanded(
                child: ListView.separated(
                  itemCount: _senders.length,
                  separatorBuilder: (_, __) => const Divider(),
                  itemBuilder: (context, index) {
                    final sender = _senders[index];
                    return CheckboxListTile(
                      contentPadding: EdgeInsets.zero,
                      value: _selected.contains(sender.key),
                      title: Text(sender.senderId, style: Theme.of(context).textTheme.titleMedium),
                      subtitle: Text(sender.providerName),
                      controlAffinity: ListTileControlAffinity.leading,
                      onChanged: (value) {
                        setState(() {
                          if (value == true) {
                            _selected.add(sender.key);
                          } else {
                            _selected.remove(sender.key);
                          }
                        });
                      },
                    );
                  },
                ),
              ),
              if (!_loading && _senders.isEmpty)
                const Padding(
                  padding: EdgeInsets.only(bottom: 16),
                  child: Text('No sender is allowed in your Paylix account yet. Add one on the dashboard, then refresh.'),
                ),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(child: OutlinedButton(onPressed: _loading ? null : _load, child: const Text('Refresh'))),
                  const SizedBox(width: 12),
                  Expanded(
                    child: FilledButton(
                      onPressed: _busy || _loading ? null : _save,
                      child: Text(_busy ? 'Saving...' : 'Save on phone'),
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
