import 'package:flutter/material.dart';

import '../services/device_state.dart';
import '../theme.dart';
import '../widgets/ui.dart';
import 'about_screen.dart';
import 'account_screen.dart';
import 'security_screen.dart';
import 'service_screen.dart';
import 'sms_config_screen.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key, required this.state, this.onDisconnected});

  final DeviceState state;
  final VoidCallback? onDisconnected;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  final _search = TextEditingController();

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  List<_Entry> _entries(BuildContext context) {
    final state = widget.state;
    return [
      _Entry(
        icon: Icons.notifications_none_rounded,
        title: 'Notifications & service',
        subtitle: state.running ? 'Forwarding on · ${state.queued} waiting' : 'Forwarding paused',
        open: () => Navigator.of(context).push(MaterialPageRoute(builder: (_) => ServiceScreen(state: state))),
      ),
      _Entry(
        icon: Icons.sms_outlined,
        title: 'SMS configuration',
        subtitle: '${state.config.senderIds.length} allowed sender${state.config.senderIds.length == 1 ? '' : 's'}',
        open: () async {
          final updated = await Navigator.of(context).push<dynamic>(
            MaterialPageRoute(builder: (_) => SmsConfigScreen(config: state.config)),
          );
          if (updated != null) {
            state.config = updated;
            state.refresh();
          }
        },
      ),
      _Entry(
        icon: Icons.shield_outlined,
        title: 'Security & privacy',
        subtitle: 'What this phone stores and sends',
        open: () => Navigator.of(context).push(MaterialPageRoute(builder: (_) => SecurityScreen(state: state))),
      ),
      _Entry(
        icon: Icons.info_outline_rounded,
        title: 'About Paylix',
        subtitle: 'Version, independence and support',
        open: () => Navigator.of(context).push(MaterialPageRoute(builder: (_) => const AboutScreen())),
      ),
      _Entry(
        icon: Icons.phone_android_rounded,
        title: 'This phone',
        subtitle: state.config.deviceName,
        open: () => Navigator.of(context).push(
          MaterialPageRoute(
            builder: (_) => AccountScreen(state: state, onDisconnected: widget.onDisconnected ?? () {}),
          ),
        ),
      ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final query = _search.text.trim().toLowerCase();
    final entries = _entries(context);
    final visible = query.isEmpty
        ? entries
        : entries.where((entry) => '${entry.title} ${entry.subtitle}'.toLowerCase().contains(query)).toList(growable: false);
    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(20, 12, 20, 32),
          children: [
            Text('Settings', style: Theme.of(context).textTheme.headlineMedium),
            const SizedBox(height: 14),
            TextField(
              controller: _search,
              onChanged: (_) => setState(() {}),
              decoration: InputDecoration(
                hintText: 'Find a setting',
                prefixIcon: Icon(Icons.search_rounded, size: 20, color: palette.inkMute),
                isDense: true,
                contentPadding: const EdgeInsets.symmetric(vertical: 14),
              ),
            ),
            const SizedBox(height: 20),
            if (query.isEmpty) ...[
              PaylixCard(
                padding: EdgeInsets.zero,
                onTap: () => Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (_) => AccountScreen(state: widget.state, onDisconnected: widget.onDisconnected ?? () {}),
                  ),
                ),
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Row(
                    children: [
                      Container(
                        width: 46,
                        height: 46,
                        decoration: BoxDecoration(color: palette.bronzeSoft, borderRadius: BorderRadius.circular(14)),
                        child: Icon(Icons.storefront_rounded, color: palette.bronze, size: 23),
                      ),
                      const SizedBox(width: 14),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(widget.state.config.deviceName, style: Theme.of(context).textTheme.titleMedium),
                            const SizedBox(height: 2),
                            Text(
                              Uri.tryParse(widget.state.config.serverUrl)?.host ?? widget.state.config.serverUrl,
                              style: Theme.of(context).textTheme.bodySmall,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                            ),
                          ],
                        ),
                      ),
                      StatusPill(
                        label: widget.state.permissionsReady ? (widget.state.running ? 'On' : 'Paused') : 'Off',
                        tone: widget.state.permissionsReady ? (widget.state.running ? 'success' : 'warn') : 'error',
                        compact: true,
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(height: 24),
              Text('Preferences', style: Theme.of(context).textTheme.labelMedium),
              const SizedBox(height: 8),
            ],
            if (visible.isEmpty)
              const EmptyState(
                icon: Icons.search_off_rounded,
                title: 'No setting found',
                body: 'Try a different word, such as SMS, security or phone.',
              )
            else
              SettingGroup(
                children: [
                  for (final entry in visible)
                    SettingTile(icon: entry.icon, title: entry.title, subtitle: entry.subtitle, onTap: entry.open),
                ],
              ),
            if (query.isEmpty) ...[
              const SizedBox(height: 24),
              Text(
                'Paylix version 0.1.0 · Early development',
                style: Theme.of(context).textTheme.bodySmall,
                textAlign: TextAlign.center,
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _Entry {
  _Entry({required this.icon, required this.title, required this.subtitle, required this.open});

  final IconData icon;
  final String title;
  final String subtitle;
  final VoidCallback open;
}
