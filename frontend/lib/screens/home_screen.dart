import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import '../api.dart';
import '../widgets/avatar.dart';

// HomeScreen — личный кабинет: профиль, аккаунт, сессии.
class HomeScreen extends StatefulWidget {
  final Api api;
  final VoidCallback onLoggedOut;
  const HomeScreen({super.key, required this.api, required this.onLoggedOut});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  Map<String, dynamic>? _account;
  Map<String, dynamic>? _profile;
  List<dynamic> _sessions = [];
  Map<String, dynamic>? _storage; // занятое место: used и quota в байтах

  final _name = TextEditingController();
  final _bio = TextEditingController();
  final _login = TextEditingController();
  final _oldPassword = TextEditingController();
  final _newPassword = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  // загружаем аккаунт, профиль и сессии
  Future<void> _load() async {
    await _run(() async {
      final account = await widget.api.me();
      final profile = await widget.api.myProfile();
      final sessions = await widget.api.sessions();
      final storage = await widget.api.storage();
      setState(() {
        _storage = storage;
        _account = account;
        _profile = profile;
        _sessions = sessions;
        _login.text = account['login'];
        _name.text = profile['display_name'] ?? '';
        _bio.text = profile['bio'] ?? '';
      });
    });
  }

  // выполняет действие; ошибку показывает внизу, при 401 возвращает на вход
  Future<void> _run(Future<void> Function() action, {String? done}) async {
    try {
      await action();
      if (done != null) _toast(done);
    } on ApiException catch (e) {
      if (e.status == 401) {
        widget.onLoggedOut();
        return;
      }
      _toast(e.message);
    } catch (e) {
      _toast('нет связи с сервером');
    }
  }

  void _toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  Future<void> _saveProfile() => _run(
    () => widget.api.updateProfile({
      'display_name': _name.text,
      'bio': _bio.text,
    }),
    done: 'Профиль сохранён',
  );

  // выбрать картинку и поставить её аватаром
  Future<void> _setAvatar() async {
    final file = await FilePicker.pickFile();

    // окно закрыли, ничего не выбрав
    if (file == null) return;

    await _run(() async {
      final bytes = await file.xFile.readAsBytes();
      final profile = await widget.api.setAvatar(file.name, bytes);
      setState(() => _profile = profile);
    }, done: 'Аватар обновлён');
  }

  Future<void> _deleteAvatar() => _run(() async {
    final profile = await widget.api.deleteAvatar();
    setState(() => _profile = profile);
  }, done: 'Аватар убран');

  Future<void> _saveLogin() =>
      _run(() => widget.api.changeLogin(_login.text), done: 'Логин изменён');

  Future<void> _savePassword() => _run(() async {
    await widget.api.changePassword(_oldPassword.text, _newPassword.text);
    _oldPassword.clear();
    _newPassword.clear();
    await _load();
  }, done: 'Пароль изменён, другие сессии завершены');

  Future<void> _regenerateCode() => _run(() async {
    await widget.api.regenerateSecretCode();
    await _load();
  }, done: 'Новый код выдан');

  Future<void> _endSession(int id) => _run(() async {
    await widget.api.endSession(id);
    await _load();
  });

  Future<void> _deleteAccount() async {
    // спрашиваем подтверждение
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Удалить аккаунт?'),
        content: const Text(
          'Аккаунт, профиль и все сессии будут удалены без возможности восстановления.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Отмена'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Удалить'),
          ),
        ],
      ),
    );
    if (ok != true) return;

    await _run(widget.api.deleteAccount);
    widget.onLoggedOut();
  }

  @override
  Widget build(BuildContext context) {
    if (_account == null || _profile == null) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }

    return Scaffold(
      appBar: AppBar(title: Text(_profile!['display_name'])),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 560),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _section('Профиль', [
                    // аватар: загрузить картинку или убрать
                    Row(
                      children: [
                        Avatar(api: widget.api, profile: _profile, radius: 32),
                        const SizedBox(width: 16),
                        FilledButton.tonal(
                          onPressed: _setAvatar,
                          child: const Text('Загрузить фото'),
                        ),
                        if (_profile!['avatar_id'] != null) ...[
                          const SizedBox(width: 8),
                          TextButton(
                            onPressed: _deleteAvatar,
                            child: const Text('Убрать'),
                          ),
                        ],
                      ],
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: _name,
                      decoration: const InputDecoration(labelText: 'Имя'),
                    ),
                    TextField(
                      controller: _bio,
                      decoration: const InputDecoration(labelText: 'О себе'),
                    ),
                    _button('Сохранить профиль', _saveProfile),
                  ]),
                  // занятое место: все мои файлы в сообщениях и аватар
                  if (_storage != null)
                    _section('Место для файлов', [
                      LinearProgressIndicator(
                        value:
                            (_storage!['used'] as int) /
                            (_storage!['quota'] as int),
                      ),
                      const SizedBox(height: 8),
                      Text(
                        'Занято ${_size(_storage!['used'])} из ${_size(_storage!['quota'])}',
                      ),
                    ]),
                  _section('Секретный код', [
                    const Text('Передайте его, чтобы вас добавили в компанию.'),
                    const SizedBox(height: 8),
                    Row(
                      children: [
                        Expanded(
                          child: SelectableText(
                            _account!['secret_code'],
                            style: const TextStyle(fontSize: 18),
                          ),
                        ),
                        IconButton(
                          tooltip: 'Скопировать',
                          icon: const Icon(Icons.copy),
                          onPressed: () {
                            Clipboard.setData(
                              ClipboardData(text: _account!['secret_code']),
                            );
                            _toast('Скопировано');
                          },
                        ),
                      ],
                    ),
                    _button('Выдать новый код', _regenerateCode),
                  ]),
                  _section('Логин', [
                    TextField(
                      controller: _login,
                      decoration: const InputDecoration(labelText: 'Логин'),
                    ),
                    _button('Сменить логин', _saveLogin),
                  ]),
                  _section('Пароль', [
                    TextField(
                      controller: _oldPassword,
                      obscureText: true,
                      decoration: const InputDecoration(
                        labelText: 'Текущий пароль',
                      ),
                    ),
                    TextField(
                      controller: _newPassword,
                      obscureText: true,
                      decoration: const InputDecoration(
                        labelText: 'Новый пароль',
                      ),
                    ),
                    _button('Сменить пароль', _savePassword),
                  ]),
                  _section('Устройства', [
                    for (final s in _sessions)
                      ListTile(
                        contentPadding: EdgeInsets.zero,
                        title: Text(
                          s['user_agent'] == ''
                              ? 'Неизвестное устройство'
                              : s['user_agent'],
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                        subtitle: Text(
                          'Вход: ${_date(s['created_at'])} · ${s['ip']}',
                        ),
                        trailing: s['current'] == true
                            ? const Chip(label: Text('Это устройство'))
                            : TextButton(
                                onPressed: () => _endSession(s['id']),
                                child: const Text('Завершить'),
                              ),
                      ),
                  ]),
                  const SizedBox(height: 16),
                  OutlinedButton(
                    onPressed: _deleteAccount,
                    style: OutlinedButton.styleFrom(
                      foregroundColor: Theme.of(context).colorScheme.error,
                    ),
                    child: const Text('Удалить аккаунт'),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  // карточка с заголовком
  Widget _section(String title, List<Widget> children) {
    return Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(title, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            ...children,
          ],
        ),
      ),
    );
  }

  Widget _button(String text, VoidCallback onPressed) {
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Align(
        alignment: Alignment.centerLeft,
        child: FilledButton.tonal(onPressed: onPressed, child: Text(text)),
      ),
    );
  }

  // байты → "230 КБ", "12.5 МБ", "1.0 ГБ"
  String _size(int bytes) {
    if (bytes < 1 << 20) return '${(bytes / 1024).round()} КБ';
    if (bytes < 1 << 30) return '${(bytes / (1 << 20)).toStringAsFixed(1)} МБ';
    return '${(bytes / (1 << 30)).toStringAsFixed(1)} ГБ';
  }

  // "2026-10-10T06:33:40Z" → "10.10.2026 06:33"
  String _date(String iso) {
    final d = DateTime.parse(iso).toLocal();
    String two(int n) => n.toString().padLeft(2, '0');
    return '${two(d.day)}.${two(d.month)}.${d.year} ${two(d.hour)}:${two(d.minute)}';
  }
}
