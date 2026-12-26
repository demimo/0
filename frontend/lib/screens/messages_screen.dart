import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../dates.dart';
import '../widgets/avatar.dart';
import '../widgets/chat_view.dart';
import 'company_screen.dart';
import 'profile_screen.dart';
import 'task_screen.dart';

class MessagesScreen extends StatefulWidget {
  final Api api;
  const MessagesScreen({super.key, required this.api});

  @override
  State<MessagesScreen> createState() => _MessagesScreenState();
}

class _MessagesScreenState extends State<MessagesScreen> {
  List<dynamic>? _chats;
  int? _myProfileId;

  final Map<int, Map<String, dynamic>> _profiles = {};
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    _load();

    _timer = Timer.periodic(const Duration(seconds: 5), (_) => _load());
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      _myProfileId ??= (await widget.api.myProfile())['id'];
      final chats = await widget.api.chats();

      final ids = <int>{
        for (final c in chats)
          if (c['kind'] == 'direct') c['id'] as int,
        for (final c in chats)
          if (c['last_author_id'] != null) c['last_author_id'] as int,
      };

      final unknown = ids.where((id) => !_profiles.containsKey(id)).toList();
      final loaded = await widget.api.profiles(unknown);
      for (final id in unknown) {
        _profiles[id] =
            loaded[id] ?? {'display_name': 'Удалённый пользователь'};
      }

      if (mounted) setState(() => _chats = chats);
    } catch (_) {}
  }

  Map<String, dynamic>? _open;

  bool _same(Map<String, dynamic> a, Map<String, dynamic>? b) =>
      b != null && a['kind'] == b['kind'] && a['id'] == b['id'];

  IconData _icon(String kind) => switch (kind) {
    'company' => Icons.business,
    'personal_task' => Icons.person_outline,
    'direct' => Icons.account_circle_outlined,
    _ => Icons.task_alt,
  };

  Future<void> _findByCode() async {
    final code = TextEditingController();
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Найти по коду'),
        content: TextField(
          controller: code,
          autofocus: true,
          decoration: const InputDecoration(
            labelText: 'Секретный код пользователя',
          ),
          onSubmitted: (_) => Navigator.pop(ctx, true),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Отмена'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Найти'),
          ),
        ],
      ),
    );
    if (ok != true || code.text.trim().isEmpty) return;

    try {
      final profile = await widget.api.profileByCode(code.text.trim());
      if (!mounted) return;
      await Navigator.push(
        context,
        MaterialPageRoute(
          builder: (_) =>
              ProfileScreen(api: widget.api, profileId: profile['id']),
        ),
      );
      await _load();
    } on ApiException catch (e) {
      _toast(
        e.status == 404 ? 'Пользователь с таким кодом не найден' : e.message,
      );
    } catch (_) {
      _toast('нет связи с сервером');
    }
  }

  String _sourceName(String kind) => switch (kind) {
    'company' => 'Открыть компанию',
    'direct' => 'Открыть профиль',
    _ => 'Открыть задачу',
  };

  Future<void> _openSource() async {
    final chat = _open!;
    final id = chat['id'] as int;

    try {
      final Widget screen = switch (chat['kind']) {
        'company' => CompanyScreen(api: widget.api, companyId: id),
        'direct' => ProfileScreen(api: widget.api, profileId: id),
        'personal_task' => TaskScreen(
          api: widget.api,
          personal: true,
          taskId: id,
          members: const [],
          profiles: const {},
        ),
        _ => await _companyTaskScreen(id),
      };

      if (!mounted) return;
      await Navigator.push(context, MaterialPageRoute(builder: (_) => screen));
      await _load();
    } on ApiException catch (e) {
      _toast(e.message);
    } catch (_) {
      _toast('нет связи с сервером');
    }
  }

  Future<Widget> _companyTaskScreen(int taskId) async {
    final task = await widget.api.task(false, taskId);
    final members = await widget.api.members(task['company_id']);

    final profiles = await widget.api.profiles(
      members.map((m) => m['profile_id'] as int),
    );

    return TaskScreen(
      api: widget.api,
      personal: false,
      taskId: taskId,
      members: members,
      profiles: profiles,
    );
  }

  void _toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  String _preview(Map<String, dynamic> chat) {
    final where = switch (chat['kind']) {
      'company' => 'Чат компании',
      'personal_task' => 'Личная задача',
      'direct' => 'Личные сообщения',
      _ => chat['subtitle'] ?? 'Задача',
    };

    final authorId = chat['last_author_id'] as int?;
    if (authorId == null) return '$where · сообщений пока нет';

    final author = authorId == _myProfileId
        ? 'Вы'
        : _profiles[authorId]?['display_name'] ?? '…';
    final text = (chat['last_text'] as String? ?? '').isNotEmpty
        ? chat['last_text']
        : '📎 ${chat['last_file_name'] ?? 'файл'}';
    return '$where · $author: $text';
  }

  @override
  Widget build(BuildContext context) {
    if (_chats == null) {
      return Scaffold(
        appBar: AppBar(title: const Text('Сообщения')),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    return Scaffold(
      appBar: AppBar(
        title: Text(_open == null ? 'Сообщения' : _open!['title']),
        actions: [
          if (_open != null)
            TextButton.icon(
              onPressed: _openSource,
              icon: Icon(_icon(_open!['kind'])),
              label: Text(_sourceName(_open!['kind'])),
            ),
          IconButton(
            tooltip: 'Найти по коду',
            icon: const Icon(Icons.person_search),
            onPressed: _findByCode,
          ),
        ],
      ),
      body: Row(
        children: [
          SizedBox(width: 360, child: _list()),
          const VerticalDivider(width: 1),
          Expanded(child: _dialog()),
        ],
      ),
    );
  }

  Widget _dialog() {
    if (_open == null) {
      return const Center(child: Text('Выберите переписку слева'));
    }

    return ChatView(
      key: ValueKey(widget.api.chatPath(_open!)),
      path: widget.api.chatPath(_open!),
      api: widget.api,
      profiles: _profiles,
      myProfileId: _myProfileId!,
    );
  }

  Widget _list() {
    final query = _search.text.trim().toLowerCase();
    final chats = _chats!
        .where((c) => _matches(c['kind']))
        .where(
          (c) => '${c['title']} ${c['subtitle'] ?? ''}'.toLowerCase().contains(
            query,
          ),
        )
        .toList();

    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(8, 8, 8, 0),
          child: TextField(
            controller: _search,
            decoration: InputDecoration(
              hintText: 'Найти переписку',
              prefixIcon: const Icon(Icons.search, size: 20),
              filled: true,
              fillColor: Theme.of(context).colorScheme.surfaceContainerHighest,
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(24),
                borderSide: BorderSide.none,
              ),
              contentPadding: const EdgeInsets.symmetric(
                vertical: 0,
                horizontal: 16,
              ),
              isDense: true,
            ),
            onChanged: (_) => setState(() {}),
          ),
        ),

        Padding(
          padding: const EdgeInsets.all(8),
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: Row(
              children: [
                for (final f in _filters.entries)
                  Padding(
                    padding: const EdgeInsets.only(right: 6),
                    child: ChoiceChip(
                      label: Text(f.value),
                      selected: _filter == f.key,
                      onSelected: (_) => setState(() => _filter = f.key),
                    ),
                  ),
              ],
            ),
          ),
        ),
        const Divider(height: 1),
        Expanded(
          child: chats.isEmpty
              ? const Center(child: Text('Переписок пока нет'))
              : _tiles(chats),
        ),
      ],
    );
  }

  static const _filters = {
    'all': 'Все',
    'direct': 'Личные',
    'tasks': 'Задачи',
    'companies': 'Компании',
  };

  String _filter = 'all';

  final _search = TextEditingController();

  bool _matches(String kind) => switch (_filter) {
    'direct' => kind == 'direct',
    'tasks' => kind == 'company_task' || kind == 'personal_task',
    'companies' => kind == 'company',
    _ => true,
  };

  Widget _tiles(List<dynamic> chats) {
    return ListView(
      padding: const EdgeInsets.symmetric(vertical: 8),
      children: [
        for (final c in chats)
          ListTile(
            selected: _same(c, _open),

            leading: c['kind'] == 'direct'
                ? Avatar(api: widget.api, profile: _profiles[c['id']])
                : CircleAvatar(child: Icon(_icon(c['kind']))),
            title: Text(
              c['title'],
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
            subtitle: Text(
              _preview(c),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
            trailing: Text(formatMessageTime(c['last_at'], inChatList: true)),
            onTap: () => setState(() => _open = c),
          ),
      ],
    );
  }
}
