import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:private_messenger/app/app.dart';
import 'package:private_messenger/app/router.dart';
import 'package:private_messenger/features/conversations/presentation/chats_screen.dart';

void main() {
  testWidgets('navigation guard follows authentication state changes',
      (tester) async {
    final container = ProviderContainer();
    addTearDown(container.dispose);

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const PrivateMessengerApp(),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Welcome back'), findsOneWidget);

    container.read(isSignedInProvider.notifier).state = true;
    await tester.pumpAndSettle();
    expect(find.byType(ChatsScreen), findsOneWidget);

    container.read(isSignedInProvider.notifier).state = false;
    await tester.pumpAndSettle();
    expect(find.text('Welcome back'), findsOneWidget);
  });
}
