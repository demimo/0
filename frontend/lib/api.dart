import 'dart:convert';
import 'dart:typed_data';

import 'package:http/http.dart' as http;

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
  final http.Client _storage;
  final String apiUrl;
  Api(this._client, this.apiUrl, {http.Client? storage})
    : _storage = storage ?? http.Client();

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
  }) async {
    final note = await _send('POST', '/me/notes', {
      'folder_id': ?folderId,
      if (content.isNotEmpty) ...await _textUpload(content),
    });
    return {...note, 'content': content};
  }

  Future<Map<String, dynamic>> note(int id) async {
    final note = await _send('GET', '/me/notes/$id') as Map<String, dynamic>;
    final url = note.remove('download_url') as String?;
    if (url != null) {
      final bytes = await _readObject(url);
      if (bytes.length != note['file_size']) {
        throw ApiException(502, 'неверный размер файла');
      }
      note['content'] = _decodeText(bytes);
    } else if (note['editable'] == true) {
      throw ApiException(502, 'нет ссылки на содержимое заметки');
    } else {
      note['content'] = '';
    }
    return note;
  }

  Future<Map<String, dynamic>> updateNote(
    int id, {
    String? title,
    String? content,
    String? ifUpdatedAt,
  }) async {
    final note = await _send('PUT', '/me/notes/$id', {
      'title': ?title,
      'if_updated_at': ?ifUpdatedAt,
      if (content != null) ...await _textUpload(content),
    });
    return {...note, 'content': content ?? ''};
  }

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

  static const _textType = 'text/plain; charset=utf-8';

  // utf8.decode удаляет начальный BOM. Сохраняем его при редактировании.
  String _decodeText(List<int> bytes) {
    final text = utf8.decode(bytes);
    return bytes.length >= 3 &&
            bytes[0] == 0xef &&
            bytes[1] == 0xbb &&
            bytes[2] == 0xbf
        ? '\ufeff$text'
        : text;
  }

  Future<Map<String, dynamic>> _textUpload(String content) async {
    final bytes = utf8.encode(content);
    if (bytes.length > 1 << 20 || content.contains('\u0000')) {
      throw ApiException(
        400,
        'неверное содержимое заметки или размер больше 1 МБ',
      );
    }
    return {
      'upload_id': await _putObject('note.txt', _textType, bytes),
      'preview': String.fromCharCodes(content.runes.take(100)),
    };
  }

  Future<Map<String, dynamic>> uploadFile(
    String name,
    List<int> bytes,
    int? folderId,
  ) async {
    String? text;
    if (name.toLowerCase().endsWith('.txt') && bytes.length <= 1 << 20) {
      try {
        final decoded = _decodeText(bytes);
        if (!decoded.contains('\u0000')) text = decoded;
      } on FormatException {
        // Другая кодировка: оставляем исходные байты без редактора.
      }
    }
    final type = text == null ? fileMimeType(name, bytes) : _textType;
    final item = await _send('POST', '/me/notes/upload', {
      'folder_id': ?folderId,
      'upload_id': await _putObject(name, type, bytes),
      if (text != null) 'preview': String.fromCharCodes(text.runes.take(100)),
    });
    return {...item, 'content': text ?? ''};
  }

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

  Future<Uint8List> avatar(int profileId) =>
      _download('/profiles/$profileId/avatar');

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

  Future<CompanyMembers> members(int companyId) async {
    final list = await _send('GET', '/companies/$companyId/members') as List;
    final people = await profiles(list.map((m) => m['profile_id'] as int));
    return CompanyMembers(list, people);
  }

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
  ) async => _send(method, path, {
    ...fields,
    'upload_id': await _putObject(
      fileName,
      fileMimeType(fileName, bytes),
      bytes,
    ),
  });

  Future<String> _putObject(String name, String type, List<int> bytes) async {
    final ticket = await _send('POST', '/me/uploads', {
      'name': name,
      'type': type,
      'size': bytes.length,
    });
    final resp = await _storage.put(
      Uri.parse(ticket['url']),
      headers: {'Content-Type': type},
      body: bytes,
    );
    if (resp.statusCode < 200 || resp.statusCode >= 300) {
      throw ApiException(
        resp.statusCode,
        'не удалось загрузить файл в хранилище',
      );
    }
    return ticket['upload_id'] as String;
  }

  Future<Uint8List> messageFile(String path, int messageId) =>
      _download('$path/$messageId/file');

  Future<Uint8List> _download(String path) async {
    final ticket = await _send('GET', path);
    return _readObject(ticket['url']);
  }

  Future<Uint8List> _readObject(String url) async {
    final resp = await _storage.get(Uri.parse(url));
    if (resp.statusCode != 200) {
      throw ApiException(resp.statusCode, 'не удалось скачать файл');
    }
    return resp.bodyBytes;
  }

  Future<List<dynamic>> tasks(int? companyId, {int beforeId = 0}) async {
    final owner = companyId == null ? '/me' : '/companies/$companyId';
    return await _send('GET', '$owner/tasks?before_id=$beforeId');
  }

  Future<void> createPersonalTask(String title, String description) =>
      _send('POST', '/me/tasks', {'title': title, 'description': description});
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

class CompanyMembers {
  const CompanyMembers([this.list = const [], this.profiles = const {}]);
  final List<dynamic> list;
  final Map<int, Map<String, dynamic>> profiles;

  String name(int id) => profiles[id]?['display_name'] ?? '—';

  Map<int, String> get names => {
    for (final m in list) m['profile_id'] as int: name(m['profile_id']),
  };

  String role(int? id) {
    for (final m in list) {
      if (m['profile_id'] == id) return m['role'];
    }
    return 'member';
  }

  String taskPeople(Map<String, dynamic> task) =>
      'Поставил: ${name(task['author_id'])} · Ответственный: ${name(task['responsible_id'])}';
}
