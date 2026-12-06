import 'dart:convert';
import 'dart:typed_data';

import 'package:http/http.dart' as http;
import 'package:http_parser/http_parser.dart';

// Ошибка от сервера: код ответа и текст из поля "error".
class ApiException implements Exception {
  final int status;
  final String message;
  ApiException(this.status, this.message);

  @override
  String toString() => message;
}

// Api — все запросы к бэкенду. Кука сессии ставится и отправляется браузером.
// HTTP-клиент передаётся снаружи: в приложении браузерный, в тестах — заглушка.
class Api {
  final http.Client _client;
  final String apiUrl; // адрес бэкенда — API_URL из frontend/.env
  Api(this._client, this.apiUrl);

  // отправляет запрос и возвращает разобранный JSON (или null для 204)
  Future<dynamic> _send(
    String method,
    String path, [
    Map<String, dynamic>? body,
  ]) async {
    // собираем запрос
    final uri = Uri.parse('$apiUrl$path');
    final headers = {'Content-Type': 'application/json'};
    final data = body == null ? null : jsonEncode(body);

    // отправляем
    final resp = switch (method) {
      'GET' => await _client.get(uri, headers: headers),
      'POST' => await _client.post(uri, headers: headers, body: data),
      'PUT' => await _client.put(uri, headers: headers, body: data),
      'DELETE' => await _client.delete(uri, headers: headers),
      _ => throw ArgumentError(method),
    };

    // разбираем тело
    final text = utf8.decode(resp.bodyBytes);
    final json = text.isEmpty ? null : jsonDecode(text);

    // ошибка — бросаем исключение с текстом от сервера
    if (resp.statusCode >= 400) {
      final msg = json is Map && json['error'] != null
          ? json['error'] as String
          : 'ошибка ${resp.statusCode}';
      throw ApiException(resp.statusCode, msg);
    }

    return json;
  }

  // вход и регистрация
  Future<void> register(String login, String password, String displayName) =>
      _send('POST', '/register', {
        'login': login,
        'password': password,
        'display_name': displayName,
      });
  Future<void> login(String login, String password) =>
      _send('POST', '/login', {'login': login, 'password': password});
  Future<void> logout() => _send('POST', '/logout');

  // аккаунт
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

  // профиль
  Future<Map<String, dynamic>> myProfile() async =>
      await _send('GET', '/me/profile');
  Future<Map<String, dynamic>> profile(int id) async =>
      await _send('GET', '/profiles/$id');
  // несколько профилей одним запросом: id → профиль; удалённых в ответе нет
  Future<Map<int, Map<String, dynamic>>> profiles(Iterable<int> ids) async {
    if (ids.isEmpty) return {};
    final list = await _send('GET', '/profiles?ids=${ids.join(',')}') as List;
    return {for (final p in list) p['id'] as int: p as Map<String, dynamic>};
  }

  // найти пользователя по его секретному коду
  Future<Map<String, dynamic>> profileByCode(String code) async => await _send(
    'GET',
    '/profiles/by-code?code=${Uri.encodeQueryComponent(code)}',
  );
  Future<void> updateProfile(Map<String, dynamic> fields) =>
      _send('PUT', '/me/profile', fields);

  // аватар: ставится картинкой, возвращается профиль с новым avatar_id
  Future<Map<String, dynamic>> setAvatar(
    String fileName,
    List<int> bytes,
  ) async => await _upload('PUT', '/me/avatar', {}, fileName, bytes);
  Future<Map<String, dynamic>> deleteAvatar() async =>
      await _send('DELETE', '/me/avatar');

  // адрес картинки аватара; avatarId в адресе — у нового аватара новый адрес,
  // поэтому браузер не покажет старую картинку из своей памяти
  String avatarUrl(int profileId, int avatarId) =>
      '$apiUrl/profiles/$profileId/avatar?v=$avatarId';

  // сколько места занимают мои файлы: used и quota в байтах
  Future<Map<String, dynamic>> storage() async =>
      await _send('GET', '/me/storage');

  // сессии
  Future<List<dynamic>> sessions() async => await _send('GET', '/me/sessions');
  Future<void> endSession(int id) => _send('DELETE', '/me/sessions/$id');

  // компании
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

  // участники компании; участника указываем по id его профиля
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

  // ---------- сообщения ----------
  // У каждой переписки свой адрес: messagesPath задачи или компании.

  String taskMessagesPath(bool personal, int taskId) =>
      '${_taskPath(personal, taskId)}/messages';
  String companyMessagesPath(int companyId) => '/companies/$companyId/messages';

  // все мои переписки, свежие первыми: kind, id, title, subtitle, last_*
  Future<List<dynamic>> chats() async => await _send('GET', '/me/chats');

  // личная переписка с пользователем profileId
  String directMessagesPath(int profileId) => '/profiles/$profileId/messages';

  // адрес сообщений переписки из списка chats()
  String chatPath(Map<String, dynamic> chat) => switch (chat['kind']) {
    'company' => companyMessagesPath(chat['id']),
    'personal_task' => taskMessagesPath(true, chat['id']),
    'direct' => directMessagesPath(chat['id']),
    _ => taskMessagesPath(false, chat['id']),
  };

  // порция сообщений по порядку отправки: последние, а с beforeId — старше него
  Future<List<dynamic>> messages(String path, {int beforeId = 0}) async =>
      await _send('GET', '$path?before_id=$beforeId');

  // порция найденных по тексту сообщений, по порядку отправки: последние,
  // а с beforeId — старше него
  Future<List<dynamic>> searchMessages(
    String path,
    String query, {
    int beforeId = 0,
  }) async => await _send(
    'GET',
    '$path?q=${Uri.encodeQueryComponent(query)}&before_id=$beforeId',
  );

  // порция сообщений новее afterId — то, что пришло с прошлого раза
  Future<List<dynamic>> newMessages(String path, int afterId) async =>
      await _send('GET', '$path?after_id=$afterId');

  // сообщение только с текстом
  Future<void> sendMessage(String path, String text) =>
      _send('POST', path, {'text': text});

  // сообщение с файлом: отправляется формой, текст можно не писать
  Future<void> sendMessageWithFile(
    String path,
    String text,
    String fileName,
    List<int> bytes,
  ) => _upload('POST', path, {'text': text}, fileName, bytes);

  // отправляет форму с полями fields и файлом в поле file; возвращает разобранный JSON
  Future<dynamic> _upload(
    String method,
    String path,
    Map<String, String> fields,
    String fileName,
    List<int> bytes,
  ) async {
    // собираем форму
    final request = http.MultipartRequest(method, Uri.parse('$apiUrl$path'));
    request.fields.addAll(fields);
    request.files.add(
      http.MultipartFile.fromBytes(
        'file',
        bytes,
        filename: fileName,
        contentType: _contentType(fileName),
      ),
    );

    // отправляем тем же клиентом, чтобы ушла кука сессии
    final resp = await http.Response.fromStream(await _client.send(request));

    // разбираем тело
    final text = utf8.decode(resp.bodyBytes);
    final json = text.isEmpty ? null : jsonDecode(text);

    // ошибка — бросаем исключение с текстом от сервера
    if (resp.statusCode >= 400) {
      final msg = json is Map && json['error'] != null
          ? json['error'] as String
          : 'ошибка ${resp.statusCode}';
      throw ApiException(resp.statusCode, msg);
    }

    return json;
  }

  // скачивает файл сообщения целиком
  Future<Uint8List> messageFile(String path, int messageId) async {
    final resp = await _client.get(Uri.parse('$apiUrl$path/$messageId/file'));

    if (resp.statusCode >= 400) {
      throw ApiException(resp.statusCode, 'не удалось скачать файл');
    }

    return resp.bodyBytes;
  }

  // тип файла по расширению; неизвестный — «просто байты»
  MediaType _contentType(String fileName) {
    final extension = fileName.split('.').last.toLowerCase();
    return switch (extension) {
      'png' => MediaType('image', 'png'),
      'jpg' || 'jpeg' => MediaType('image', 'jpeg'),
      'gif' => MediaType('image', 'gif'),
      'webp' => MediaType('image', 'webp'),
      'mp4' => MediaType('video', 'mp4'),
      'mov' => MediaType('video', 'quicktime'),
      'webm' => MediaType('video', 'webm'),
      'pdf' => MediaType('application', 'pdf'),
      'txt' => MediaType('text', 'plain'),
      _ => MediaType('application', 'octet-stream'),
    };
  }

  // задачи порциями, новые первыми; с beforeId — старше него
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

  // одна задача: у личных и задач компании разные адреса и свои id
  String _taskPath(bool personal, int id) =>
      personal ? '/personal-tasks/$id' : '/company-tasks/$id';

  Future<Map<String, dynamic>> task(bool personal, int id) async =>
      await _send('GET', _taskPath(personal, id));
  Future<void> updateTask(bool personal, int id, Map<String, dynamic> fields) =>
      _send('PUT', _taskPath(personal, id), fields);
  Future<void> deleteTask(bool personal, int id) =>
      _send('DELETE', _taskPath(personal, id));

  // сменить ответственного — только у задачи компании
  Future<void> changeResponsible(int id, int responsibleId) => _send(
    'PUT',
    '/company-tasks/$id/responsible',
    {'responsible_id': responsibleId},
  );
}
