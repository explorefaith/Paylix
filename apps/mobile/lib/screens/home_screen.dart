import 'package:flutter/material.dart';

import '../services/device_state.dart';
import '../theme.dart';
import '../widgets/ui.dart';
import 'message_detail_screen.dart';

class HomeScreen extends StatelessWidget {
  const HomeScreen({
    super.key,
    required this.state,
    required this.onOpenMessages,
    required this.onOpenService,
  });

  final DeviceState state;
  final VoidCallback onOpenMessages;
  final VoidCallback onOpenService;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final running = state.running;
    final permissionsReady = state.permissionsReady;
    final subtitle = !permissionsReady
        ? 'Android is blocking SMS or notifications. Forwarding cannot run.'
        : running
            ? 'Watching for payment SMS from ${state.config.senderIds.length} allowed sender${state.config.senderIds.length == 1 ? '' : 's'}.'
            : 'Messages wait on this phone until you resume forwarding.';

    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: RefreshIndicator(
          color: palette.bronze,
          onRefresh: state.refresh,
          child: ListView(
            padding: const EdgeInsets.fromLTRB(20, 12, 20, 32),
            children: [
              FadeSlideIn(
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.center,
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(greeting(), style: Theme.of(context).textTheme.bodySmall),
                          const SizedBox(height: 2),
                          Text(
                            state.config.deviceName,
                            style: Theme.of(context).textTheme.headlineSmall,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                        ],
                      ),
                    ),
                    Semantics(
                      button: true,
                      label: 'Forwarding settings',
                      child: InkWell(
                        onTap: onOpenService,
                        borderRadius: BorderRadius.circular(14),
                        child: Container(
                          width: 44,
                          height: 44,
                          decoration: BoxDecoration(
                            color: palette.surface,
                            border: Border.all(color: palette.line),
                            borderRadius: BorderRadius.circular(14),
                          ),
                          child: Icon(Icons.notifications_none_rounded, color: palette.ink, size: 22),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 22),
              FadeSlideIn(
                delay: 60,
                child: PaylixCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          StatusDot(color: permissionsReady ? (running ? palette.pine : palette.bronze) : palette.clay),
                          const SizedBox(width: 9),
                          Expanded(
                            child: Text(
                              !permissionsReady
                                  ? 'Permission needed'
                                  : running
                                      ? 'Forwarding on'
                                      : 'Forwarding paused',
                              style: Theme.of(context).textTheme.titleLarge,
                            ),
                          ),
                          Switch(
                            value: running,
                            onChanged: permissionsReady && !state.busy ? (_) => state.toggleForwarding() : null,
                          ),
                        ],
                      ),
                      const SizedBox(height: 4),
                      Text(
                        subtitle,
                        style: Theme.of(context).textTheme.bodySmall?.copyWith(height: 1.5),
                      ),
                      if (!permissionsReady) ...[
                        const SizedBox(height: 12),
                        OutlinedButton(
                          onPressed: onOpenService,
                          style: OutlinedButton.styleFrom(minimumSize: const Size.fromHeight(46)),
                          child: const Text('Review permissions'),
                        ),
                      ],
                      const SizedBox(height: 12),
                      Divider(color: palette.line),
                      Row(
                        children: [
                          Expanded(
                            child: Text(
                              state.queued == 0
                                  ? 'Queue is clear'
                                  : '${state.queued} message${state.queued == 1 ? '' : 's'} waiting to send',
                              style: Theme.of(context).textTheme.bodySmall,
                            ),
                          ),
                          TextButton(onPressed: onOpenService, child: const Text('Manage')),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(height: 12),
              FadeSlideIn(
                delay: 120,
                child: Row(
                  children: [
                    Expanded(
                      child: StatBlock(
                        label: 'Today',
                        value: state.today.length.toString(),
                      ),
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: StatBlock(
                        label: 'Forwarded',
                        value: state.forwardedCount.toString(),
                        tone: 'success',
                      ),
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: StatBlock(
                        label: 'Waiting',
                        value: state.queued.toString(),
                        tone: 'warn',
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 24),
              FadeSlideIn(
                delay: 180,
                child: SectionHeading(
                  title: 'Recent activity',
                  action: state.messages.isEmpty ? null : 'See all',
                  onAction: onOpenMessages,
                ),
              ),
              const SizedBox(height: 8),
              if (state.loading && state.messages.isEmpty)
                const Padding(
                  padding: EdgeInsets.symmetric(vertical: 48),
                  child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
                )
              else if (state.messages.isEmpty)
                const EmptyState(
                  icon: Icons.inbox_outlined,
                  title: 'No payments yet',
                  body: 'A payment SMS from an allowed bKash or Nagad sender will appear here after it arrives.',
                )
              else
                PaylixCard(
                  padding: EdgeInsets.zero,
                  child: Column(
                    children: [
                      for (var index = 0; index < state.recent.length; index++) ...[
                        if (index > 0) Divider(height: 1, color: palette.line, indent: 68),
                        MessageTile(
                          message: state.recent[index],
                          onTap: () => Navigator.of(context).push(
                            MaterialPageRoute(builder: (_) => MessageDetailScreen(message: state.recent[index], state: state)),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              const SizedBox(height: 20),
              PaylixCard(
                color: palette.tint,
                padding: const EdgeInsets.all(16),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(Icons.lock_outline_rounded, size: 18, color: palette.inkSoft),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Text(
                        'Only payment SMS from senders you allow are read. OTP and PIN messages are dropped on this phone.',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                    ),
                  ],
                ),
              ),
              if (state.error != null)
                Padding(
                  padding: const EdgeInsets.only(top: 12),
                  child: Text(state.error!, style: TextStyle(color: palette.clay, fontSize: 14)),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
