import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

http.Response json(Object value) =>
    http.Response.bytes(utf8.encode(jsonEncode(value)), 200);

void main() {
  const ticket = {
    'url': 'https://storage.test/tmp?signature=123',
    'upload_id': 'a',
  };
  const download = 'https://storage.test/final?signature=456';
  test(
    'Текст заметки передаётся через S3, API получает превью и версию',
    () async {
      final content = '\ufeff${'📝' * 120}\r\n';
      final bytes = utf8.encode(content);
      var uploaded = false;
      final api = Api(
        MockClient((req) async {
          expect(req.url.host, 'app.test');
          if (req.url.path == '/me/uploads') {
            expect(jsonDecode(req.body), {
              'name': 'note.txt',
              'type': 'text/plain; charset=utf-8',
              'size': bytes.length,
            });
            return json(ticket);
          }
          expect(req.url.path, '/me/notes/5');
          if (req.method == 'PUT') {
            expect(uploaded, isTrue);
            expect(jsonDecode(req.body), {
              'upload_id': 'a',
              'preview': '\ufeff${'📝' * 99}',
              'if_updated_at': 'v1',
            });
            return json({'id': 5, 'updated_at': 'v2'});
          }
          return json({
            'id': 5,
            'editable': true,
            'download_url': download,
            'file_size': bytes.length,
          });
        }),
        'https://app.test',
        storage: MockClient((req) async {
          expect(req.headers.containsKey('cookie'), isFalse);
          if (req.method == 'PUT') {
            expect(req.url.toString(), ticket['url']);
            expect(req.bodyBytes, bytes);
            expect(req.headers['content-type'], 'text/plain; charset=utf-8');
            uploaded = true;
            return http.Response('', 200);
          }
          expect(req.url.toString(), download);
          return http.Response.bytes(bytes, 200);
        }),
      );
      await api.updateNote(5, content: content, ifUpdatedAt: 'v1');
      expect((await api.note(5))['content'], content);
    },
  );

  test('После отказа S3 не публикуем вложение', () async {
    final api = Api(
      MockClient((req) async {
        expect(req.url.path, '/me/uploads');
        return json(ticket);
      }),
      'https://app.test',
      storage: MockClient((req) async => http.Response('Access denied', 403)),
    );
    await expectLater(
      api.sendMessageWithFile('/companies/1/messages', 'текст', 'test.bin', [
        1,
      ]),
      throwsA(isA<ApiException>().having((e) => e.status, 'status', 403)),
    );
  });

  test('Аватар, вложение и файл диска скачиваются по ссылке из API', () async {
    final paths = <String>[];
    final api = Api(
      MockClient((req) async {
        paths.add(req.url.path);
        return json({'url': download});
      }),
      'https://app.test',
      storage: MockClient((req) async {
        expect(req.url.toString(), download);
        return http.Response.bytes([2, 1], 200);
      }),
    );
    expect(await api.avatar(2), [2, 1]);
    expect(await api.messageFile('/profiles/3/messages', 5), [2, 1]);
    expect(await api.downloadFile(6), [2, 1]);
    expect(paths, [
      '/profiles/2/avatar',
      '/profiles/3/messages/5/file',
      '/me/notes/6/file',
    ]);
  });
}
