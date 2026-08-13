import 'package:flutter/material.dart';

import '../../../design_system/colors/app_colors.dart';
import '../../../design_system/spacing/app_spacing.dart';

class ChatsScreen extends StatelessWidget {
  const ChatsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    const chats = _sampleChats;

    return Scaffold(
      appBar: AppBar(
        title: const Text('Chats'),
        actions: [
          IconButton(onPressed: () {}, icon: const Icon(Icons.search)),
          IconButton(
              onPressed: () {}, icon: const Icon(Icons.add_circle_outline)),
        ],
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: () {},
        child: const Icon(Icons.edit_outlined),
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.all(AppSpacing.lg),
            child: TextField(
              decoration: InputDecoration(
                prefixIcon: const Icon(Icons.search),
                hintText: 'Search messages or users',
                hintStyle: theme.textTheme.bodyMedium
                    ?.copyWith(color: AppColors.textMutedLight),
              ),
            ),
          ),
          SizedBox(
            height: 84,
            child: ListView.separated(
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
              scrollDirection: Axis.horizontal,
              itemBuilder: (context, index) {
                final user = chats[index];
                return Column(
                  children: [
                    CircleAvatar(
                      radius: 24,
                      backgroundColor: AppColors.mint100,
                      child: Text(
                        user.name.substring(0, 1),
                        style: theme.textTheme.titleMedium
                            ?.copyWith(color: AppColors.mint900),
                      ),
                    ),
                    const SizedBox(height: AppSpacing.xs),
                    Text(user.name, style: theme.textTheme.labelSmall),
                  ],
                );
              },
              separatorBuilder: (_, __) => const SizedBox(width: AppSpacing.md),
              itemCount: chats.length,
            ),
          ),
          const SizedBox(height: AppSpacing.sm),
          Expanded(
            child: ListView.separated(
              itemBuilder: (context, index) {
                final chat = chats[index];
                return ListTile(
                  contentPadding: const EdgeInsets.symmetric(
                    horizontal: AppSpacing.lg,
                    vertical: AppSpacing.xs,
                  ),
                  leading: CircleAvatar(
                    radius: 24,
                    backgroundColor: AppColors.neutral100,
                    child: Text(chat.name.substring(0, 1)),
                  ),
                  title: Text(chat.name, style: theme.textTheme.titleMedium),
                  subtitle: Text(
                    chat.preview,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.bodyMedium
                        ?.copyWith(color: AppColors.textMutedLight),
                  ),
                  trailing: Column(
                    mainAxisAlignment: MainAxisAlignment.center,
                    crossAxisAlignment: CrossAxisAlignment.end,
                    children: [
                      Text(chat.time,
                          style: theme.textTheme.labelSmall
                              ?.copyWith(color: AppColors.textMutedLight)),
                      const SizedBox(height: AppSpacing.xs),
                      if (chat.unread > 0)
                        Container(
                          padding: const EdgeInsets.symmetric(
                              horizontal: 8, vertical: 2),
                          decoration: BoxDecoration(
                            color: AppColors.mint700,
                            borderRadius: BorderRadius.circular(999),
                          ),
                          child: Text(
                            '${chat.unread}',
                            style: theme.textTheme.labelSmall
                                ?.copyWith(color: Colors.white),
                          ),
                        ),
                    ],
                  ),
                );
              },
              separatorBuilder: (_, __) =>
                  Divider(height: 1, color: Theme.of(context).dividerColor),
              itemCount: chats.length,
            ),
          ),
        ],
      ),
      bottomNavigationBar: NavigationBar(
        destinations: const [
          NavigationDestination(
              icon: Icon(Icons.chat_bubble_outline), label: 'Chats'),
          NavigationDestination(
              icon: Icon(Icons.settings_outlined), label: 'Settings'),
        ],
        selectedIndex: 0,
      ),
    );
  }
}

class _ChatRow {
  const _ChatRow(
      {required this.name,
      required this.preview,
      required this.time,
      required this.unread});

  final String name;
  final String preview;
  final String time;
  final int unread;
}

const _sampleChats = <_ChatRow>[
  _ChatRow(
      name: 'Emma Watson',
      preview: 'Hey! How are you?',
      time: '10:30 AM',
      unread: 2),
  _ChatRow(
      name: 'Liam Smith',
      preview: 'Let us catch up later.',
      time: '09:15 AM',
      unread: 1),
  _ChatRow(
      name: 'Olivia Brown', preview: 'Thanks!', time: 'Yesterday', unread: 0),
  _ChatRow(
      name: 'Noah Johnson',
      preview: 'See you soon!',
      time: 'Yesterday',
      unread: 0),
  _ChatRow(name: 'Sophia Davis', preview: 'Typing...', time: 'Now', unread: 0),
];
