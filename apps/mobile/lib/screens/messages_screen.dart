import 'package:flutter/material.dart';

import '../models/payment_message.dart';
import '../services/device_state.dart';
import '../theme.dart';
import '../widgets/ui.dart';
import 'message_detail_screen.dart';

enum _Filter { all, bkash, nagad }

class MessagesScreen extends StatefulWidget {
  const MessagesScreen({super.key, required this.state});

  final DeviceState state;

  @override
  State<MessagesScreen> createState() => _MessagesScreenState();
}

class _MessagesScreenState extends State<MessagesScreen> {
  final _search = TextEditingController();
  _Filter _filter = _Filter.all;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  List<PaymentMessage> get _visible {
    final query = _search.text.trim().toLowerCase();
    return widget.state.messages.where((message) {
      if (_filter == _Filter.bkash && message.provider != 'bkash') return false;
      if (_filter == _Filter.nagad && message.provider != 'nagad') return false;
      if (query.isEmpty) return true;
      return [
        message.amountLabel,
        message.amount ?? '',
        message.trxId ?? '',
        message.senderId,
        message.reference ?? '',
        message.providerName,
      ].any((value) => value.toLowerCase().contains(query));
    }).toList(growable: false);
  }

  int _count(_Filter filter) => switch (filter) {
        _Filter.all => widget.state.messages.length,
        _Filter.bkash => widget.state.messages.where((m) => m.provider == 'bkash').length,
        _Filter.nagad => widget.state.messages.where((m) => m.provider == 'nagad').length,
      };

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final visible = _visible;
    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: RefreshIndicator(
          color: palette.bronze,
          onRefresh: widget.state.refresh,
          child: ListView(
            padding: const EdgeInsets.fromLTRB(20, 12, 20, 32),
            children: [
              Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text('Messages', style: Theme.of(context).textTheme.headlineMedium),
                        const SizedBox(height: 4),
                        Text(
                          '${widget.state.messages.length} payment message${widget.state.messages.length == 1 ? '' : 's'} on this phone',
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                      ],
                    ),
                  ),
                  IconButton(
                    onPressed: widget.state.refresh,
                    tooltip: 'Refresh messages',
                    icon: Icon(Icons.refresh_rounded, color: palette.inkSoft),
                  ),
                ],
              ),
              const SizedBox(height: 14),
              TextField(
                controller: _search,
                onChanged: (_) => setState(() {}),
                textInputAction: TextInputAction.search,
                decoration: InputDecoration(
                  hintText: 'Search amount, TrxID or sender',
                  prefixIcon: Icon(Icons.search_rounded, size: 20, color: palette.inkMute),
                  suffixIcon: _search.text.isEmpty
                      ? null
                      : IconButton(
                          tooltip: 'Clear search',
                          onPressed: () {
                            _search.clear();
                            setState(() {});
                          },
                          icon: Icon(Icons.close_rounded, size: 18, color: palette.inkMute),
                        ),
                  isDense: true,
                  contentPadding: const EdgeInsets.symmetric(vertical: 14),
                ),
              ),
              const SizedBox(height: 14),
              SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                child: Row(
                  children: [
                    _FilterChip(
                      label: 'All',
                      count: _count(_Filter.all),
                      selected: _filter == _Filter.all,
                      onTap: () => setState(() => _filter = _Filter.all),
                    ),
                    const SizedBox(width: 8),
                    _FilterChip(
                      label: 'bKash',
                      count: _count(_Filter.bkash),
                      selected: _filter == _Filter.bkash,
                      onTap: () => setState(() => _filter = _Filter.bkash),
                    ),
                    const SizedBox(width: 8),
                    _FilterChip(
                      label: 'Nagad',
                      count: _count(_Filter.nagad),
                      selected: _filter == _Filter.nagad,
                      onTap: () => setState(() => _filter = _Filter.nagad),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 18),
              if (widget.state.loading && widget.state.messages.isEmpty)
                const Padding(
                  padding: EdgeInsets.symmetric(vertical: 48),
                  child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
                )
              else if (visible.isEmpty)
                EmptyState(
                  icon: Icons.search_off_rounded,
                  title: widget.state.messages.isEmpty ? 'No messages yet' : 'Nothing matches',
                  body: widget.state.messages.isEmpty
                      ? 'New payment SMS from allowed senders will show here.'
                      : 'Try another amount, TrxID or sender, or change the filter.',
                )
              else
                PaylixCard(
                  padding: EdgeInsets.zero,
                  child: Column(
                    children: [
                      for (var index = 0; index < visible.length; index++) ...[
                        if (index > 0) Divider(height: 1, color: palette.line, indent: 68),
                        MessageTile(
                          message: visible[index],
                          onTap: () => Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (_) => MessageDetailScreen(message: visible[index], state: widget.state),
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              if (widget.state.messages.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 14),
                  child: Text(
                    'Message text is not kept on this phone. Only the fields shown here are stored.',
                    style: Theme.of(context).textTheme.bodySmall,
                    textAlign: TextAlign.center,
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _FilterChip extends StatelessWidget {
  const _FilterChip({required this.label, required this.count, required this.selected, required this.onTap});

  final String label;
  final int count;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Semantics(
      selected: selected,
      button: true,
      child: GestureDetector(
        onTap: onTap,
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 180),
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 9),
          decoration: BoxDecoration(
            color: selected ? palette.ink : palette.surface,
            borderRadius: BorderRadius.circular(999),
            border: Border.all(color: selected ? palette.ink : palette.line),
          ),
          child: Row(
            children: [
              Text(
                label,
                style: Theme.of(context).textTheme.labelLarge?.copyWith(
                      fontSize: 14,
                      color: selected ? palette.canvas : palette.inkSoft,
                    ),
              ),
              const SizedBox(width: 6),
              Text(
                count.toString(),
                style: Theme.of(context).textTheme.labelSmall?.copyWith(
                      color: selected ? palette.canvas.withValues(alpha: 0.7) : palette.inkMute,
                    ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
