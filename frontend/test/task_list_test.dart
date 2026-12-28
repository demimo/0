import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:frontend/task_list.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

void main() {
  test(
    'Страницы задач загружаются один раз и не смешиваются между списками',
    () async {
      final first = Completer<http.Response>();
      final requests = <String>[];
      final api = Api(
        MockClient((request) async {
          requests.add(request.url.toString());
          if (request.url.path == '/me/tasks') return first.future;
          return http.Response(
            request.url.queryParameters['before_id'] == '0'
                ? '[{"id":7}]'
                : '[]',
            200,
          );
        }),
        'https://example.test',
      );
      final personal = TaskList();
      final company = TaskList(11);
      final pending = personal.loadMore(api);
      expect(await personal.loadMore(api), isFalse);
      expect(await company.loadMore(api), isTrue);
      first.complete(http.Response('[{"id":8}]', 200));
      expect(await pending, isTrue);
      expect(personal.items.single['id'], 8);
      expect(company.items.single['id'], 7);
      expect(await company.loadMore(api), isFalse);
      expect(await company.loadMore(api), isFalse);
      expect(requests, [
        'https://example.test/me/tasks?before_id=0',
        'https://example.test/companies/11/tasks?before_id=0',
        'https://example.test/companies/11/tasks?before_id=7',
      ]);
    },
  );

  test('Роли участников и отсутствующие профили', () async {
    final api = Api(
      MockClient((request) async {
        final records = request.url.path == '/companies/11/members'
            ? [
                {'profile_id': 2, 'role': 'owner'},
                {'profile_id': 3, 'role': 'member'},
              ]
            : [
                {'id': 2, 'display_name': 'Анна'},
              ];
        return http.Response.bytes(utf8.encode(jsonEncode(records)), 200);
      }),
      'https://example.test',
    );
    final members = await api.members(11);
    expect(members.names, {2: 'Анна', 3: '—'});
    expect(members.role(2), 'owner');
    expect(members.role(99), 'member');
  });
}
