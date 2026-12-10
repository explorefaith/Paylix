import 'package:flutter/material.dart';

import '../services/device_channel.dart';
import '../services/device_state.dart';
import '../theme.dart';
import '../widgets/ui.dart';

class ServiceScreen extends StatelessWidget {
  const ServiceScreen({super.key, required this.state});

  final DeviceState state;

  Future<void> _requestPermissions(BuildContext context) async {
    await DeviceChannel.requestPermissions();
    await state.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return AnimatedBuilder(
      animation: state,
      builder: (context, _) {
        final ready = state.permissionsReady;
        return Scaffold(
          appBar: AppBar(title: const Text('Notifications & service')),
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
                          StatusDot(color: ready ? (state.running ? palette.pine : palette.bronze) : palette.clay),
                          const SizedBox(width: 9),
                          Expanded(
                            child: Text(
                              !ready
                                  ? 'Permission needed'
                                  : state.running
                                      ? 'Forwarding on'
                                      : 'Forwarding paused',
                              style: Theme.of(context).textTheme.titleLarge,
                            ),
                          ),
                          Switch(
                            value: state.running,
                            onChanged: ready && !state.busy ? (_) => state.toggleForwarding() : null,
                          ),
                        ],
                      ),
                      const SizedBox(height: 6),
                      Text(
                        '${state.queued} message${state.queued == 1 ? '' : 's'} waiting in the encrypted queue.',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                      const SizedBox(height: 14),
                      OutlinedButton(
                        onPressed: state.busy
                            ? null
                            : () async {
                                final started = await state.retryNow();
                                if (!context.mounted) return;
                                ScaffoldMessenger.of(context).showSnackBar(
                                  SnackBar(content: Text(started ? 'Retry started' : 'Could not start a retry')),
                                );
                              },
                        style: OutlinedButton.styleFrom(minimumSize: const Size.fromHeight(46)),
                        child: const Text('Retry waiting messages'),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 24),
                SettingGroup(
                  title: 'Android permissions',
                  children: [
                    _PermissionTile(
                      icon: Icons.sms_outlined,
                      title: 'Receive SMS',
                      body: 'Reads messages from allowed senders only.',
                      granted: state.permissions?.sms,
                    ),
                    _PermissionTile(
                      icon: Icons.notifications_none_rounded,
                      title: 'Notifications',
                      body: 'Android needs this to show the ongoing service.',
                      granted: state.permissions?.notifications,
                    ),
                  ],
                ),
                const SizedBox(height: 14),
                Row(
                  children: [
                    Expanded(
                      child: FilledButton(
                        onPressed: ready ? null : () => _requestPermissions(context),
                        child: Text(ready ? 'Permissions granted' : 'Allow permissions'),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 10),
                OutlinedButton(
                  onPressed: () => DeviceChannel.openSettings(),
                  child: const Text('Open Android app settings'),
                ),
                const SizedBox(height: 28),
                Text('How an upload works', style: Theme.of(context).textTheme.titleLarge),
                const SizedBox(height: 12),
                const _Step(number: '1', text: 'An SMS arrives from a sender you allowed.'),
                const _Step(number: '2', text: 'An OTP or PIN match is dropped on this phone.'),
                const _Step(number: '3', text: 'The message waits in an encrypted local queue.'),
                const _Step(number: '4', text: 'Paylix signs the upload and retries while offline.'),
                const SizedBox(height: 18),
                PaylixCard(
                  color: palette.tint,
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Icon(Icons.visibility_outlined, size: 18, color: palette.inkSoft),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          'The foreground service is always visible in the notification shade. Paylix has no hidden mode. Pausing stops forwarding but keeps the phone paired.',
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _PermissionTile extends StatelessWidget {
  const _PermissionTile({required this.icon, required this.title, required this.body, required this.granted});

  final IconData icon;
  final String title;
  final String body;
  final bool? granted;

  @override
  Widget build(BuildContext context) {
    return SettingTile(
      icon: icon,
      title: title,
      subtitle: body,
      trailing: StatusPill(
        label: granted == null ? 'Checking' : granted! ? 'Allowed' : 'Off',
        tone: granted == null ? 'neutral' : granted! ? 'success' : 'error',
        compact: true,
      ),
    );
  }
}

class _Step extends StatelessWidget {
  const _Step({required this.number, required this.text});

  final String number;
  final String text;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 24,
            height: 24,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: palette.tint,
              borderRadius: BorderRadius.circular(8),
            ),
            child: Text(number, style: Theme.of(context).textTheme.labelSmall),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Padding(
              padding: const EdgeInsets.only(top: 1),
              child: Text(text, style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft)),
            ),
          ),
        ],
      ),
    );
  }
}
