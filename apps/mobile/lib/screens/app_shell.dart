import 'package:flutter/material.dart';

import '../models/device_config.dart';
import '../services/device_state.dart';
import '../theme.dart';
import 'home_screen.dart';
import 'messages_screen.dart';
import 'more_screen.dart';
import 'service_screen.dart';
import 'settings_screen.dart';

class AppShell extends StatefulWidget {
  const AppShell({super.key, required this.config, required this.onDisconnected});

  final DeviceConfig config;
  final VoidCallback onDisconnected;

  @override
  State<AppShell> createState() => _AppShellState();
}

class _AppShellState extends State<AppShell> {
  late final DeviceState _state;
  int _index = 0;

  @override
  void initState() {
    super.initState();
    _state = DeviceState(widget.config)..start();
  }

  @override
  void dispose() {
    _state.dispose();
    super.dispose();
  }

  void _select(int index) {
    if (_index == index) return;
    setState(() => _index = index);
    _state.refresh(silent: true);
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: _state,
      builder: (context, _) {
        return Scaffold(
          body: IndexedStack(
            index: _index,
            children: [
              HomeScreen(
                state: _state,
                onOpenMessages: () => _select(1),
                onOpenService: () => Navigator.of(context).push(
                  MaterialPageRoute(builder: (_) => ServiceScreen(state: _state)),
                ),
              ),
              MessagesScreen(state: _state),
              SettingsScreen(state: _state, onDisconnected: widget.onDisconnected),
              MoreScreen(state: _state, onDisconnected: widget.onDisconnected),
            ],
          ),
          bottomNavigationBar: _NavBar(index: _index, onSelect: _select),
        );
      },
    );
  }
}

class _NavBar extends StatelessWidget {
  const _NavBar({required this.index, required this.onSelect});

  final int index;
  final ValueChanged<int> onSelect;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    const items = [
      (Icons.home_outlined, Icons.home_rounded, 'Home'),
      (Icons.chat_bubble_outline_rounded, Icons.chat_bubble_rounded, 'Messages'),
      (Icons.tune_rounded, Icons.tune_rounded, 'Settings'),
      (Icons.grid_view_outlined, Icons.grid_view_rounded, 'More'),
    ];
    return Container(
      decoration: BoxDecoration(
        color: palette.surface,
        border: Border(top: BorderSide(color: palette.line)),
      ),
      child: SafeArea(
        top: false,
        child: SizedBox(
          height: 66,
          child: MediaQuery.withClampedTextScaling(
            maxScaleFactor: 1.4,
            child: Row(
              children: [
                for (var i = 0; i < items.length; i++)
                  Expanded(
                    child: _NavItem(
                      label: items[i].$3,
                      icon: index == i ? items[i].$2 : items[i].$1,
                      active: index == i,
                      onTap: () => onSelect(i),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _NavItem extends StatelessWidget {
  const _NavItem({required this.label, required this.icon, required this.active, required this.onTap});

  final String label;
  final IconData icon;
  final bool active;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Semantics(
      selected: active,
      button: true,
      label: label,
      child: InkWell(
        onTap: onTap,
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            AnimatedScale(
              scale: active ? 1.06 : 1,
              duration: const Duration(milliseconds: 180),
              curve: Curves.easeOutCubic,
              child: Icon(icon, size: 23, color: active ? palette.ink : palette.inkMute),
            ),
            const SizedBox(height: 3),
            AnimatedDefaultTextStyle(
              duration: const Duration(milliseconds: 180),
              style: Theme.of(context).textTheme.labelSmall!.copyWith(
                    color: active ? palette.ink : palette.inkMute,
                    fontWeight: active ? FontWeight.w600 : FontWeight.w500,
                  ),
              child: Text(label),
            ),
            const SizedBox(height: 3),
            AnimatedContainer(
              duration: const Duration(milliseconds: 200),
              width: active ? 5 : 0,
              height: 5,
              decoration: BoxDecoration(color: palette.bronze, shape: BoxShape.circle),
            ),
          ],
        ),
      ),
    );
  }
}
