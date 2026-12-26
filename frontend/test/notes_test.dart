import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:frontend/notes.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

http.Response _note({String content = '', String title = 'Untitled-1'}) =>
    http.Response.bytes(
      utf8.encode(
        jsonEncode({
          'id': 1,
          'title': title,
          'content': content,
          'updated_at': '2026-01-01T12:00:00Z',
        }),
      ),
      200,
    );

void main() {
  test(
    'Ввод во время создания и переименование во время сохранения не теряются',
    () async {
      final create = Completer<http.Response>();
      final update = Completer<http.Response>();
      final writes = <Map<String, dynamic>>[];
      final api = Api(
        MockClient((request) async {
          if (request.method == 'POST') return create.future;
          expect(request.method, 'PUT');
          expect(request.url.path, '/me/notes/1');
          final body = jsonDecode(request.body) as Map<String, dynamic>;
          writes.add(body);
          if (writes.length == 1) return update.future;
          return _note(content: body['content'], title: body['title']);
        }),
        'http://localhost',
      );
      final notes = Notes(api);
      addTearDown(notes.dispose);
      await notes.open();
      notes.text.text = 'Первый ввод';
      notes.changed();
      create.complete(_note());
      await pumpEventQueue();
      expect(writes.single['content'], 'Первый ввод');
      notes.text.text = 'Второй ввод';
      notes.changed();
      notes.rename('План');
      expect(writes, hasLength(1));
      update.complete(_note(content: 'Первый ввод'));
      await notes.close();
      expect(writes.last, {'title': 'План', 'content': 'Второй ввод'});
      expect(notes.items.single['preview'], 'Второй ввод');
      expect(notes.pending, isFalse);
      expect(notes.isOpen, isFalse);
    },
  );

  test(
    'Ошибка записи не закрывает документ и допускает повторную попытку',
    () async {
      var fail = true;
      final api = Api(
        MockClient((request) async {
          if (request.method == 'POST') return _note();
          if (fail) return http.Response('{"error":"offline"}', 503);
          return _note(content: jsonDecode(request.body)['content']);
        }),
        'http://localhost',
      );
      final notes = Notes(api);
      addTearDown(notes.dispose);
      await notes.open();
      await notes.save();
      notes.text.text = '  текст\n';
      notes.changed();
      await notes.close();
      expect(notes.pending, isTrue);
      expect(notes.saveError, 'offline');
      expect(notes.isOpen, isTrue);
      expect(notes.text.text, '  текст\n');
      expect(await notes.open(), isFalse);
      fail = false;
      expect(await notes.save(), isTrue);
      expect(notes.saveError, isNull);
      expect(notes.items.single['preview'], '  текст\n');
    },
  );
}
