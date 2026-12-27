import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

/// Хранилище для тестов редактора. Обработчик API видит только метаданные.
Api driveClient(MockClientHandler handle) {
  final objects = <String, List<int>>{};
  var sequence = 0;
  return Api(
    MockClient((request) async {
      if (request.url.path == '/me/uploads') {
        final id = 'upload-${++sequence}';
        return http.Response(
          jsonEncode({'url': 'https://storage.test/$id', 'upload_id': id}),
          201,
        );
      }
      final response = await handle(request);
      if (request.method != 'GET' ||
          !RegExp(r'^/me/notes/\d+$').hasMatch(request.url.path) ||
          response.statusCode != 200) {
        return response;
      }
      final note =
          jsonDecode(utf8.decode(response.bodyBytes)) as Map<String, dynamic>;
      if (note['file_type'] != null && note['editable'] != true) {
        return response;
      }
      final key = note.remove('upload_id') ?? 'note-${note['id']}';
      objects[key] ??= utf8.encode(note['content'] ?? '');
      note.remove('content');
      note['download_url'] = 'https://storage.test/$key';
      note['file_size'] = objects[key]!.length;
      return http.Response.bytes(utf8.encode(jsonEncode(note)), 200);
    }),
    'http://localhost',
    storage: MockClient((request) async {
      expect(request.url.host, 'storage.test');
      final key = request.url.pathSegments.last;
      if (request.method == 'PUT') {
        objects[key] = request.bodyBytes;
        return http.Response('', 200);
      }
      expect(request.method, 'GET');
      return http.Response.bytes(objects[key]!, 200);
    }),
  );
}
