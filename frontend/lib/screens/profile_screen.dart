import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../widgets/avatar.dart';
import '../widgets/chat_view.dart';

// ProfileScreen — публичный профиль пользователя: имя, аватар, «о себе».
// Чужому профилю можно написать личное сообщение.
// Только для просмотра; свой профиль меняется в разделе «Профиль».
class ProfileScreen extends StatefulWidget {
  final Api api;
  final int profileId;
  const ProfileScreen({super.key, required this.api, required this.profileId});

  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> {
  Map<String, dynamic>? _profile;
  int? _myProfileId;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  // загружаем публичный профиль и свой id — себе писать нельзя
  Future<void> _load() async {
    try {
      final profile = await widget.api.profile(widget.profileId);
      final me = await widget.api.myProfile();
      setState(() {
        _profile = profile;
        _myProfileId = me['id'];
      });
    } on ApiException catch (e) {
      // профиля нет — пользователь удалил аккаунт
      final text = e.status == 404 ? 'Пользователь удалён' : e.message;
      setState(() => _error = text);
    } catch (_) {
      setState(() => _error = 'нет связи с сервером');
    }
  }

  // открываем личную переписку с этим пользователем
  void _write() {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => Scaffold(
          appBar: AppBar(title: Text(_profile!['display_name'])),
          body: ChatView(
            path: widget.api.directMessagesPath(widget.profileId),
            api: widget.api,
            profiles: {widget.profileId: _profile!},
            myProfileId: _myProfileId!,
          ),
        ),
      ),
    );
  }

  // "2026-10-20T06:33:40Z" → "20.10.2026"
  String _date(String iso) {
    final d = DateTime.parse(iso).toLocal();
    String two(int n) => n.toString().padLeft(2, '0');
    return '${two(d.day)}.${two(d.month)}.${d.year}';
  }

  @override
  Widget build(BuildContext context) {
    // ошибка
    if (_error != null) {
      return Scaffold(
        appBar: AppBar(),
        body: Center(child: Text(_error!)),
      );
    }

    // ещё загружаем
    if (_profile == null) {
      return Scaffold(
        appBar: AppBar(),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    final name = _profile!['display_name'] as String;
    final bio = _profile!['bio'] as String? ?? '';

    return Scaffold(
      appBar: AppBar(title: Text(name)),
      body: ListView(
        padding: const EdgeInsets.all(24),
        children: [
          Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 560),
              child: Column(
                children: [
                  Avatar(api: widget.api, profile: _profile, radius: 48),
                  const SizedBox(height: 16),
                  Text(name, style: Theme.of(context).textTheme.headlineSmall),
                  const SizedBox(height: 4),
                  Text(
                    'С нами с ${_date(_profile!['created_at'])}',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                  // написать можно любому, кроме себя
                  if (widget.profileId != _myProfileId) ...[
                    const SizedBox(height: 16),
                    FilledButton.icon(
                      onPressed: _write,
                      icon: const Icon(Icons.chat_bubble_outline),
                      label: const Text('Написать сообщение'),
                    ),
                  ],
                  if (bio.isNotEmpty) ...[
                    const SizedBox(height: 24),
                    Text(bio, textAlign: TextAlign.center),
                  ],
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}
