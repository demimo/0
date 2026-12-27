import 'dart:convert';
import 'dart:typed_data';

import 'package:http/http.dart' as http;
import 'package:http_parser/http_parser.dart';

import 'file_type.dart';

enum NoteOperation { move, copy, delete, restore, purge }

class ApiException implements Exception {
  final int status;
  final String message;
  ApiException(this.status, this.message);

  @override
  String toString() => message;
}

class Api {
  final http.Client _client;
  final String apiUrl;
  Api(this._client, this.apiUrl);

  Future<dynamic> _send(
    String method,
    String path, [
    Map<String, dynamic>? body,
  ]) async {
    final uri = Uri.parse('$apiUrl$path');
    final headers = {'Content-Type': 'application/json'};
    final data = body == null ? null : jsonEncode(body);

    final resp = switch (method) {
      'GET' => await _client.get(uri, headers: headers),
      'POST' => await _client.post(uri, headers: headers, body: data),
      'PUT' => await _client.put(uri, headers: headers, body: data),
      'DELETE' => await _client.delete(uri, headers: headers),
      _ => throw ArgumentError(method),
    };

    final text = utf8.decode(resp.bodyBytes);
    final json = text.isEmpty ? null : jsonDecode(text);

    if (resp.statusCode >= 400) {
      final msg = json is Map && json['error'] != null
          ? json['error'] as String
          : 'ошибка ${resp.statusCode}';
      throw ApiException(resp.statusCode, msg);
    }

    return json;
  }

  Future<void> register(String login, String password, String displayName) =>
      _send('POST', '/register', {
        'login': login,
        'password': password,
        'display_name': displayName,
      });
  Future<void> login(String login, String password) =>
      _send('POST', '/login', {'login': login, 'password': password});
  Future<void> logout() => _send('POST', '/logout');

  Future<List<dynamic>> notes({int beforeId = 0, int? folderId}) async =>
      await _send(
        'GET',
        '/me/notes?before_id=$beforeId&folder_id=${folderId ?? 0}',
      );
  Future<List<dynamic>> findFiles(String query, {int beforeId = 0}) async =>
      await _send(
        'GET',
        '/me/notes?q=${Uri.encodeQueryComponent(query)}&before_id=$beforeId',
      );

  Future<Map<String, dynamic>> createNote(
    String content, {
    int? folderId,
  }) async => await _send('POST', '/me/notes', {
    'content': content,
    'folder_id': ?folderId,
  });
  Future<Map<String, dynamic>> note(int id) async =>
      await _send('GET', '/me/notes/$id');
  Future<Map<String, dynamic>> updateNote(
    int id, {
    String? title,
    String? content,
    String? ifUpdatedAt,
  }) async => await _send('PUT', '/me/notes/$id', {
    'title': ?title,
    'content': ?content,
    'if_updated_at': ?ifUpdatedAt,
  });
  Future<void> deleteNote(int id) => _send('DELETE', '/me/notes/$id');

  Future<List<dynamic>> noteFolders() async =>
      await _send('GET', '/me/note-folders');
  Future<Map<String, dynamic>> createNoteFolder(
    String name,
    int? parentId,
  ) async => await _send('POST', '/me/note-folders', {
    'name': name,
    'parent_id': ?parentId,
  });
  Future<void> renameNoteFolder(int id, String name) =>
      _send('PUT', '/me/note-folders/$id', {'name': name});
  Future<List<dynamic>> trash() async => await _send('GET', '/me/notes/trash');

  Future<Map<String, dynamic>> uploadFile(
    String name,
    List<int> bytes,
    int? folderId,
  ) async => await _upload(
    'POST',
    '/me/notes/upload',
    {if (folderId != null) 'folder_id': folderId.toString()},
    name,
    bytes,
  );

  Future<Uint8List> downloadFile(int id) => _download('/me/notes/$id/file');

  Future<void> moveGroups(List<Map<String, dynamic>> groups) =>
      _send('POST', '/me/notes/move', {'groups': groups});

  Future<Map<String, dynamic>?> changeNotes(
    NoteOperation operation, {
    required List<int> noteIds,
    required List<int> folderIds,
    int? target,
  }) async => await _send(
    'POST',
    '/me/notes/${operation.name}${operation == NoteOperation.copy ? '?return_ids=1' : ''}',
    {'note_ids': noteIds, 'folder_ids': folderIds, 'folder_id': target},
  );

  Future<Map<String, dynamic>> me() async => await _send('GET', '/me');
  Future<void> changeLogin(String login) =>
      _send('PUT', '/me', {'login': login});
  Future<void> changePassword(String oldPassword, String newPassword) => _send(
    'PUT',
    '/me/password',
    {'old_password': oldPassword, 'new_password': newPassword},
  );
  Future<void> regenerateSecretCode() => _send('POST', '/me/secret-code');
  Future<void> deleteAccount() => _send('DELETE', '/me');

  Future<Map<String, dynamic>> myProfile() async =>
      await _send('GET', '/me/profile');
  Future<Map<String, dynamic>> profile(int id) async =>
      await _send('GET', '/profiles/$id');

  Future<Map<int, Map<String, dynamic>>> profiles(Iterable<int> ids) async {
    if (ids.isEmpty) return {};
    final list = await _send('GET', '/profiles?ids=${ids.join(',')}') as List;
    return {for (final p in list) p['id'] as int: p as Map<String, dynamic>};
  }

  Future<Map<String, dynamic>> profileByCode(String code) async => await _send(
    'GET',
    '/profiles/by-code?code=${Uri.encodeQueryComponent(code)}',
  );
  Future<void> updateProfile(Map<String, dynamic> fields) =>
      _send('PUT', '/me/profile', fields);

  Future<Map<String, dynamic>> setAvatar(
    String fileName,
    List<int> bytes,
  ) async => await _upload('PUT', '/me/avatar', {}, fileName, bytes);
  Future<Map<String, dynamic>> deleteAvatar() async =>
      await _send('DELETE', '/me/avatar');

  String avatarUrl(int profileId, int avatarId) =>
      '$apiUrl/profiles/$profileId/avatar?v=$avatarId';

  Future<Map<String, dynamic>> storage() async =>
      await _send('GET', '/me/storage');

  Future<List<dynamic>> sessions() async => await _send('GET', '/me/sessions');
  Future<void> endSession(int id) => _send('DELETE', '/me/sessions/$id');

  Future<List<dynamic>> myCompanies() async => await _send('GET', '/companies');
  Future<Map<String, dynamic>> createCompany(String name) async =>
      await _send('POST', '/companies', {'name': name});
  Future<void> joinByCompanyCode(String code) =>
      _send('POST', '/companies/join', {'code': code});
  Future<Map<String, dynamic>> company(int id) async =>
      await _send('GET', '/companies/$id');
  Future<void> renameCompany(int id, String name) =>
      _send('PUT', '/companies/$id', {'name': name});
  Future<void> regenerateJoinCode(int id) =>
      _send('POST', '/companies/$id/join-code');
  Future<void> deleteCompany(int id) => _send('DELETE', '/companies/$id');
  Future<void> leaveCompany(int id) => _send('POST', '/companies/$id/leave');

  Future<List<dynamic>> members(int companyId) async =>
      await _send('GET', '/companies/$companyId/members');
  Future<void> addMemberByUserCode(int companyId, String secretCode) => _send(
    'POST',
    '/companies/$companyId/members',
    {'secret_code': secretCode},
  );
  Future<void> changeRole(int companyId, int profileId, String role) =>
      _send('PUT', '/companies/$companyId/members/$profileId', {'role': role});
  Future<void> removeMember(int companyId, int profileId) =>
      _send('DELETE', '/companies/$companyId/members/$profileId');
  Future<void> transferOwnership(int companyId, int profileId) => _send(
    'POST',
    '/companies/$companyId/members/$profileId/transfer-ownership',
  );

  String companyTaskMessagesPath(int taskId) =>
      '/company-tasks/$taskId/messages';
  String companyMessagesPath(int companyId) => '/companies/$companyId/messages';

  Future<List<dynamic>> chats() async {
    final chats = await _send('GET', '/me/chats') as List;
    const kinds = {'company', 'company_task', 'direct'};
    return chats.where((chat) => kinds.contains(chat['kind'])).toList();
  }

  String directMessagesPath(int profileId) => '/profiles/$profileId/messages';

  String chatPath(Map<String, dynamic> chat) => switch (chat['kind']) {
    'company' => companyMessagesPath(chat['id']),
    'company_task' => companyTaskMessagesPath(chat['id']),
    'direct' => directMessagesPath(chat['id']),
    _ => throw ArgumentError.value(chat['kind'], 'kind'),
  };

  Future<List<dynamic>> messages(String path, {int beforeId = 0}) async =>
      await _send('GET', '$path?before_id=$beforeId');

  Future<List<dynamic>> newMessages(String path, int afterId) async =>
      await _send('GET', '$path?after_id=$afterId');

  Future<void> sendMessage(String path, String text) =>
      _send('POST', path, {'text': text});

  Future<void> sendMessageWithFile(
    String path,
    String text,
    String fileName,
    List<int> bytes,
  ) => _upload('POST', path, {'text': text}, fileName, bytes);

  Future<dynamic> _upload(
    String method,
    String path,
    Map<String, String> fields,
    String fileName,
    List<int> bytes,
  ) async {
    final request = http.MultipartRequest(method, Uri.parse('$apiUrl$path'));
    request.fields.addAll(fields);
    request.files.add(
      http.MultipartFile.fromBytes(
        'file',
        bytes,
        filename: fileName,
        contentType: MediaType.parse(fileMimeType(fileName, bytes)),
      ),
    );

    final resp = await http.Response.fromStream(await _client.send(request));

    final text = utf8.decode(resp.bodyBytes);
    final json = text.isEmpty ? null : jsonDecode(text);

    if (resp.statusCode >= 400) {
      final msg = json is Map && json['error'] != null
          ? json['error'] as String
          : 'ошибка ${resp.statusCode}';
      throw ApiException(resp.statusCode, msg);
    }

    return json;
  }

  Future<Uint8List> messageFile(String path, int messageId) =>
      _download('$path/$messageId/file');

  Future<Uint8List> _download(String path) async {
    final resp = await _client.get(Uri.parse('$apiUrl$path'));

    if (resp.statusCode >= 400) {
      throw ApiException(resp.statusCode, 'не удалось скачать файл');
    }

    return resp.bodyBytes;
  }

  Future<List<dynamic>> personalTasks({int beforeId = 0}) async =>
      await _send('GET', '/me/tasks?before_id=$beforeId');
  Future<void> createPersonalTask(String title, String description) =>
      _send('POST', '/me/tasks', {'title': title, 'description': description});
  Future<List<dynamic>> companyTasks(int companyId, {int beforeId = 0}) async =>
      await _send('GET', '/companies/$companyId/tasks?before_id=$beforeId');
  Future<void> createTask(
    int companyId,
    String title,
    String description,
    int responsibleId,
  ) => _send('POST', '/companies/$companyId/tasks', {
    'title': title,
    'description': description,
    'responsible_id': responsibleId,
  });

  String _taskPath(bool personal, int id) =>
      personal ? '/personal-tasks/$id' : '/company-tasks/$id';

  Future<Map<String, dynamic>> task(bool personal, int id) async =>
      await _send('GET', _taskPath(personal, id));
  Future<void> updateTask(bool personal, int id, Map<String, dynamic> fields) =>
      _send('PUT', _taskPath(personal, id), fields);
  Future<void> deleteTask(bool personal, int id) =>
      _send('DELETE', _taskPath(personal, id));

  Future<void> changeResponsible(int id, int responsibleId) => _send(
    'PUT',
    '/company-tasks/$id/responsible',
    {'responsible_id': responsibleId},
  );
}
