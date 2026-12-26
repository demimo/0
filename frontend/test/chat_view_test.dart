import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:frontend/widgets/chat_view.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  testWidgets('Чаты задачи и компании с одним ID не делят историю и черновик', (
    tester,
  ) async {
    const task = '/company-tasks/1/messages';
    const company = '/companies/1/messages';
    final history = {
      task: <String>[],
      company: ['Общее объявление'],
    };
    final api = Api(
      MockClient((request) async {
        final messages = history[request.url.path]!;
        if (request.method == 'POST') {
          messages.add(jsonDecode(request.body)['text']);
          return http.Response('{}', 201);
        }
        final after = int.parse(request.url.queryParameters['after_id'] ?? '0');
        final result = [
          for (var i = after; i < messages.length; i++)
            {'id': i + 1, 'author_id': 1, 'text': messages[i]},
        ];
        return http.Response.bytes(utf8.encode(jsonEncode(result)), 200);
      }),
      'http://localhost',
    );

    Future<void> open(String kind) async {
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: ChatView(
              path: api.chatPath({'kind': kind, 'id': 1}),
              api: api,
              profiles: const {
                1: {'display_name': 'Анна'},
              },
              myProfileId: 1,
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
    }

    await open('company_task');
    final input = find.byType(TextField);
    await tester.enterText(input, 'Проверить отчёт');
    await tester.tap(find.byTooltip('Отправить'));
    await tester.pumpAndSettle();
    expect(history[task], ['Проверить отчёт']);
    expect(find.text('Проверить отчёт'), findsOneWidget);
    await tester.enterText(input, 'Черновик задачи');

    await open('company');
    expect(find.text('Проверить отчёт'), findsNothing);
    expect(find.text('Черновик задачи'), findsNothing);
    expect(find.text('Общее объявление'), findsOneWidget);

    await open('company_task');
    expect(find.text('Общее объявление'), findsNothing);
    expect(find.text('Проверить отчёт'), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
  });
}
