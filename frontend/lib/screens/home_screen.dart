import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import '../api.dart';
import '../widgets/screen_actions.dart';
import '../dates.dart';
import '../file_type.dart';
import '../widgets/avatar.dart';

class HomeScreen extends StatefulWidget {
  final Api api;
  final VoidCallback onLoggedOut;
  const HomeScreen({super.key, required this.api, required this.onLoggedOut});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen>
    with ScreenActions<HomeScreen> {
  Map<String, dynamic>? _account;
  Map<String, dynamic>? _profile;
  List<dynamic> _sessions = [];
  Map<String, dynamic>? _storage;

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

  @override
  VoidCallback get onUnauthorized => widget.onLoggedOut;

  @override
  void dispose() {
    _name.dispose();
    _bio.dispose();
    _login.dispose();
    _oldPassword.dispose();
    _newPassword.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    await runAction(() async {
      final account = await widget.api.me();
      final profile = await widget.api.myProfile();
      final sessions = await widget.api.sessions();
      final storage = await widget.api.storage();
      if (!mounted) return;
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

  Future<void> _saveProfile() => runAction(
    () => widget.api.updateProfile({
      'display_name': _name.text,
      'bio': _bio.text,
    }),
    done: 'Профиль сохранён',
  );

  Future<void> _setAvatar() async {
    final file = await FilePicker.pickFile();

    if (file == null) return;

    await runAction(() async {
      final bytes = await file.xFile.readAsBytes();
      final profile = await widget.api.setAvatar(file.name, bytes);
      if (mounted) setState(() => _profile = profile);
    }, done: 'Аватар обновлён');
  }

  Future<void> _deleteAvatar() => runAction(() async {
    final profile = await widget.api.deleteAvatar();
    if (mounted) setState(() => _profile = profile);
  }, done: 'Аватар убран');

  Future<void> _saveLogin() => runAction(
    () => widget.api.changeLogin(_login.text),
    done: 'Логин изменён',
  );

  Future<void> _savePassword() => runAction(() async {
    await widget.api.changePassword(_oldPassword.text, _newPassword.text);
    if (!mounted) return;
    _oldPassword.clear();
    _newPassword.clear();
    await _load();
  }, done: 'Пароль изменён, другие сессии завершены');

  Future<void> _regenerateCode() => runAction(() async {
    await widget.api.regenerateSecretCode();
    await _load();
  }, done: 'Новый код выдан');

  Future<void> _endSession(int id) => runAction(() async {
    await widget.api.endSession(id);
    await _load();
  });

  Future<void> _deleteAccount() async {
    final ok = await confirmAction(
      context,
      'Удалить аккаунт?',
      'Аккаунт, профиль и все сессии будут удалены без возможности восстановления.',
      confirm: 'Удалить',
    );
    if (!ok || !mounted) return;
    await runAction(() async {
      await widget.api.deleteAccount();
      if (mounted) widget.onLoggedOut();
    });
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
                  SectionCard('Профиль', [
                    Wrap(
                      spacing: 12,
                      runSpacing: 8,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        Avatar(api: widget.api, profile: _profile, radius: 32),
                        FilledButton.tonal(
                          onPressed: _setAvatar,
                          child: const Text('Загрузить фото'),
                        ),
                        if (_profile!['avatar_id'] != null)
                          TextButton(
                            onPressed: _deleteAvatar,
                            child: const Text('Убрать'),
                          ),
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
                    sectionButton('Сохранить профиль', _saveProfile),
                  ]),

                  if (_storage != null)
                    SectionCard('Место для файлов', [
                      LinearProgressIndicator(
                        value:
                            (_storage!['used'] as int) /
                            (_storage!['quota'] as int),
                      ),
                      const SizedBox(height: 8),
                      Text(
                        'Занято ${fileSizeText(_storage!['used'])} из ${fileSizeText(_storage!['quota'])}',
                      ),
                    ]),
                  SectionCard('Секретный код', [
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
                            toast('Скопировано');
                          },
                        ),
                      ],
                    ),
                    sectionButton('Выдать новый код', _regenerateCode),
                  ]),
                  SectionCard('Логин', [
                    TextField(
                      controller: _login,
                      decoration: const InputDecoration(labelText: 'Логин'),
                    ),
                    sectionButton('Сменить логин', _saveLogin),
                  ]),
                  SectionCard('Пароль', [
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
                    sectionButton('Сменить пароль', _savePassword),
                  ]),
                  SectionCard('Устройства', [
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
                          'Вход: ${formatDateTime(s['created_at'])} · ${s['ip']}',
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
}
