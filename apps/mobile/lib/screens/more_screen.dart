import 'package:flutter/material.dart';

import '../services/device_state.dart';
import '../theme.dart';
import '../widgets/ui.dart';
import 'about_screen.dart';
import 'account_screen.dart';
import 'security_screen.dart';
import 'sms_config_screen.dart';

class MoreScreen extends StatelessWidget {
  const MoreScreen({super.key, required this.state, required this.onDisconnected});

  final DeviceState state;
  final VoidCallback onDisconnected;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final host = Uri.tryParse(state.config.serverUrl)?.host ?? state.config.serverUrl;
    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(20, 12, 20, 32),
          children: [
            Text('More', style: Theme.of(context).textTheme.headlineMedium),
            const SizedBox(height: 4),
            Text('Your phone, your data, your account.', style: Theme.of(context).textTheme.bodySmall),
            const SizedBox(height: 20),
            PaylixCard(
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => AccountScreen(state: state, onDisconnected: onDisconnected)),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      const ProviderBadge(provider: 'bkash', size: 38),
                      const SizedBox(width: 10),
                      const ProviderBadge(provider: 'nagad', size: 38),
                      const Spacer(),
                      StatusPill(
                        label: state.permissionsReady ? (state.running ? 'Active' : 'Paused') : 'Attention',
                        tone: state.permissionsReady ? (state.running ? 'success' : 'warn') : 'error',
                        compact: true,
                      ),
                    ],
                  ),
                  const SizedBox(height: 16),
                  Text(state.config.deviceName, style: Theme.of(context).textTheme.titleLarge),
                  const SizedBox(height: 3),
                  Text(
                    'Paired to $host',
                    style: Theme.of(context).textTheme.bodySmall,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  const SizedBox(height: 14),
                  Row(
                    children: [
                      Text('View device details', style: Theme.of(context).textTheme.labelLarge?.copyWith(color: palette.bronze)),
                      Icon(Icons.arrow_forward_rounded, size: 16, color: palette.bronze),
                    ],
                  ),
                ],
              ),
            ),
            const SizedBox(height: 26),
            Text('Sending', style: Theme.of(context).textTheme.labelMedium),
            const SizedBox(height: 8),
            SettingGroup(
              children: [
                SettingTile(
                  icon: Icons.sms_outlined,
                  title: 'SMS configuration',
                  subtitle: 'Choose the senders this phone may read',
                  onTap: () async {
                    final updated = await Navigator.of(context).push<dynamic>(
                      MaterialPageRoute(builder: (_) => SmsConfigScreen(config: state.config)),
                    );
                    if (updated != null) {
                      state.config = updated;
                      state.refresh();
                    }
                  },
                ),
                SettingTile(
                  icon: Icons.filter_alt_outlined,
                  title: 'What Paylix filters out',
                  subtitle: 'OTP, PIN and unknown senders',
                  onTap: () => showModalBottomSheet<void>(
                    context: context,
                    showDragHandle: true,
                    backgroundColor: palette.surface,
                    builder: (context) => const _FilterSheet(),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 24),
            Text('App', style: Theme.of(context).textTheme.labelMedium),
            const SizedBox(height: 8),
            SettingGroup(
              children: [
                SettingTile(
                  icon: Icons.shield_outlined,
                  title: 'Security & privacy',
                  subtitle: 'Stored data and local history',
                  onTap: () => Navigator.of(context).push(MaterialPageRoute(builder: (_) => SecurityScreen(state: state))),
                ),
                SettingTile(
                  icon: Icons.info_outline_rounded,
                  title: 'About Paylix',
                  subtitle: 'Version 0.1.0 · Early development',
                  onTap: () => Navigator.of(context).push(MaterialPageRoute(builder: (_) => const AboutScreen())),
                ),
              ],
            ),
            const SizedBox(height: 26),
            TextButton.icon(
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => AccountScreen(state: state, onDisconnected: onDisconnected)),
              ),
              icon: Icon(Icons.link_off_rounded, size: 18, color: palette.clay),
              label: Text('Disconnect this phone', style: TextStyle(color: palette.clay)),
            ),
            const SizedBox(height: 10),
            Text(
              'Paylix is independent and not affiliated with bKash or Nagad. It never holds or moves money.',
              style: Theme.of(context).textTheme.bodySmall,
              textAlign: TextAlign.center,
            ),
          ],
        ),
      ),
    );
  }
}

class _FilterSheet extends StatelessWidget {
  const _FilterSheet();

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Padding(
      padding: const EdgeInsets.fromLTRB(22, 0, 22, 28),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('What stays on the phone', style: Theme.of(context).textTheme.headlineSmall),
          const SizedBox(height: 14),
          const _FilterLine(icon: Icons.block_rounded, title: 'OTP and PIN messages', body: 'Dropped before upload. They are never sent.'),
          const _FilterLine(icon: Icons.person_off_outlined, title: 'Unknown senders', body: 'Any sender not on your allowlist is ignored.'),
          const _FilterLine(icon: Icons.article_outlined, title: 'Message text', body: 'Only amount, TrxID, reference and sender are kept in local history.'),
          const SizedBox(height: 8),
          Text(
            'The sender list is checked on this phone and again on the Paylix server.',
            style: Theme.of(context).textTheme.bodySmall?.copyWith(color: palette.inkSoft),
          ),
        ],
      ),
    );
  }
}

class _FilterLine extends StatelessWidget {
  const _FilterLine({required this.icon, required this.title, required this.body});

  final IconData icon;
  final String title;
  final String body;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: 19, color: palette.bronze),
          const SizedBox(width: 10),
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
