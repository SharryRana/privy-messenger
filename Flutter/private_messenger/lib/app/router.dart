import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../features/auth/presentation/login_screen.dart';
import '../features/conversations/presentation/chats_screen.dart';

final isSignedInProvider = StateProvider<bool>((ref) => false);

final appRouterProvider = Provider<GoRouter>((ref) {
  final signedIn = ref.watch(isSignedInProvider);
  final router = GoRouter(
    initialLocation: '/login',
    redirect: (context, state) {
      final onAuth = state.matchedLocation == '/login';

      if (!signedIn && !onAuth) {
        return '/login';
      }
      if (signedIn && onAuth) {
        return '/chats';
      }
      return null;
    },
    routes: [
      GoRoute(
        path: '/login',
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: '/chats',
        builder: (context, state) => const ChatsScreen(),
      ),
    ],
  );
  ref.onDispose(router.dispose);
  return router;
});
