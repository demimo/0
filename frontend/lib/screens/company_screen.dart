import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import '../api.dart';
import '../widgets/avatar.dart';
import '../widgets/chat_view.dart';
import 'task_screen.dart';
import 'tasks_screen.dart';

// CompanyScreen — одна компания, разделы во вкладках:
//   - Задачи: список задач компании и создание новой;
//   - Участники: список, добавление по коду пользователя, роли, удаление;
//   - Настройки: название, код компании, выход или удаление компании.
// Кнопки показываются по роли, но права всё равно проверяет сервер.
class CompanyScreen extends StatefulWidget {
  final Api api;
  final int companyId;
  const CompanyScreen({super.key, required this.api, required this.companyId});

  @override
  State<CompanyScreen> createState() => _CompanyScreenState();
}

class _CompanyScreenState extends State<CompanyScreen> {
  Map<String, dynamic>? _company;
  List<dynamic> _members = [];
  List<dynamic> _tasks = [];
  bool _loadingMore = false; // идёт загрузка следующей порции задач
  bool _tasksEnd = false; // задач больше нет
  Map<int, Map<String, dynamic>> _profiles = {}; // профиль участника по id
  int? _myProfileId;

  final _name = TextEditingController();
  final _secretCode = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  // моя роль в компании
  String get _myRole {
    for (final m in _members) {
      if (m['profile_id'] == _myProfileId) return m['role'];
    }
    return 'member';
  }

  bool get _isOwner => _myRole == 'owner';
  bool get _isAdmin => _myRole == 'owner' || _myRole == 'admin';

  // загружаем компанию, участников, их профили и первую порцию задач
  Future<void> _load() async {
    await _run(() async {
      final me = await widget.api.myProfile();
      final company = await widget.api.company(widget.companyId);
      final members = await widget.api.members(widget.companyId);
      final tasks = await widget.api.companyTasks(widget.companyId);

      // имена и аватары участников — одним запросом
      final profiles = await widget.api.profiles(
        members.map((m) => m['profile_id'] as int),
      );

      setState(() {
        _myProfileId = me['id'];
        _company = company;
        _members = members;
        _tasks = tasks;
        _tasksEnd = false;
        _profiles = profiles;
        _name.text = company['name'];
      });
    });
  }

  // догружаем следующую порцию задач — старше последней полученной
  Future<void> _loadMoreTasks() async {
    if (_loadingMore || _tasksEnd || _tasks.isEmpty) return;
    _loadingMore = true;

    await _run(() async {
      final more = await widget.api.companyTasks(
        widget.companyId,
        beforeId: _tasks.last['id'] as int,
      );

      // больше задач нет — больше не спрашиваем
      if (more.isEmpty) {
        _tasksEnd = true;
        return;
      }

      setState(() => _tasks.addAll(more));
    });
    _loadingMore = false;
  }

  // имя участника по id профиля
  String _nameOf(int profileId) =>
      _profiles[profileId]?['display_name'] as String? ?? '—';

  // выполняет действие; ошибку показывает внизу
  Future<void> _run(Future<void> Function() action, {String? done}) async {
    try {
      await action();
      if (done != null) _toast(done);
    } on ApiException catch (e) {
      _toast(e.message);
    } catch (e) {
      _toast('нет связи с сервером');
    }
  }

  void _toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  // спрашивает подтверждение
  Future<bool> _confirm(String title, String text) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(title),
        content: Text(text),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Отмена'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Да'),
          ),
        ],
      ),
    );
    return ok == true;
  }

  // ---------- задачи ----------

  // открывает задачу; после возврата всё обновляется
  Future<void> _openTask(int taskId) async {
    await Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => TaskScreen(
          api: widget.api,
          personal: false,
          taskId: taskId,
          members: _members,
          profiles: _profiles,
        ),
      ),
    );
    await _load();
  }

  // диалог новой задачи
  Future<void> _newTask() async {
    final title = TextEditingController();
    final description = TextEditingController();
    int? responsibleId;

    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          title: const Text('Новая задача'),
          content: SizedBox(
            width: 400,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextField(
                  controller: title,
                  decoration: const InputDecoration(labelText: 'Название'),
                ),
                TextField(
                  controller: description,
                  maxLines: 3,
                  decoration: const InputDecoration(labelText: 'Описание'),
                ),
                const SizedBox(height: 12),
                DropdownButtonFormField<int>(
                  initialValue: responsibleId,
                  decoration: const InputDecoration(labelText: 'Ответственный'),
                  items: [
                    for (final m in _members)
                      DropdownMenuItem(
                        value: m['profile_id'] as int,
                        child: Text(_nameOf(m['profile_id'])),
                      ),
                  ],
                  onChanged: (v) => setDialogState(() => responsibleId = v),
                ),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Отмена'),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: const Text('Создать'),
            ),
          ],
        ),
      ),
    );
    if (ok != true) return;

    // ответственный обязателен
    if (responsibleId == null) {
      _toast('выберите ответственного');
      return;
    }

    await _run(() async {
      await widget.api.createTask(
        widget.companyId,
        title.text.trim(),
        description.text,
        responsibleId!,
      );
      await _load();
    }, done: 'Задача создана');
  }

  // ---------- участники ----------

  Future<void> _addByUserCode() => _run(() async {
    await widget.api.addMemberByUserCode(
      widget.companyId,
      _secretCode.text.trim(),
    );
    _secretCode.clear();
    await _load();
  }, done: 'Пользователь добавлен');

  Future<void> _changeRole(int profileId, String role) => _run(() async {
    await widget.api.changeRole(widget.companyId, profileId, role);
    await _load();
  }, done: 'Роль изменена');

  Future<void> _remove(int profileId) async {
    if (!await _confirm(
      'Удалить участника?',
      '${_nameOf(profileId)} будет удалён из компании.',
    )) {
      return;
    }
    await _run(() async {
      await widget.api.removeMember(widget.companyId, profileId);
      await _load();
    }, done: 'Участник удалён');
  }

  Future<void> _transfer(int profileId) async {
    if (!await _confirm(
      'Передать владение?',
      '${_nameOf(profileId)} станет владельцем, а вы — админом.',
    )) {
      return;
    }
    await _run(() async {
      await widget.api.transferOwnership(widget.companyId, profileId);
      await _load();
    }, done: 'Владение передано');
  }

  // ---------- настройки ----------

  Future<void> _rename() => _run(() async {
    await widget.api.renameCompany(widget.companyId, _name.text);
    await _load();
  }, done: 'Название изменено');

  Future<void> _regenerateJoinCode() async {
    if (!await _confirm(
      'Выдать новый код?',
      'Старый код перестанет работать.',
    )) {
      return;
    }
    await _run(() async {
      await widget.api.regenerateJoinCode(widget.companyId);
      await _load();
    }, done: 'Новый код выдан');
  }

  Future<void> _leave() async {
    if (!await _confirm(
      'Выйти из компании?',
      'Вернуться можно будет по коду компании.',
    )) {
      return;
    }
    await _run(() async {
      await widget.api.leaveCompany(widget.companyId);
      if (mounted) Navigator.pop(context);
    });
  }

  Future<void> _delete() async {
    if (!await _confirm(
      'Удалить компанию?',
      'Компания и все участники будут удалены без возможности восстановления.',
    )) {
      return;
    }
    await _run(() async {
      await widget.api.deleteCompany(widget.companyId);
      if (mounted) Navigator.pop(context);
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_company == null) {
      return Scaffold(
        appBar: AppBar(),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    // «Настройки» видят только владелец и админ
    return DefaultTabController(
      length: _isAdmin ? 5 : 4,
      child: Scaffold(
        appBar: AppBar(
          title: Text(_company!['name']),
          bottom: TabBar(
            tabs: [
              const Tab(text: 'Главная'),
              const Tab(text: 'Задачи'),
              const Tab(text: 'Чат'),
              const Tab(text: 'Участники'),
              if (_isAdmin) const Tab(text: 'Настройки'),
            ],
          ),
        ),
        body: TabBarView(
          children: [
            _homeTab(),
            _tasksTab(),
            // общий чат компании для всех участников
            ChatView(
              path: widget.api.companyMessagesPath(widget.companyId),
              api: widget.api,
              profiles: _profiles,
              myProfileId: _myProfileId!,
            ),
            _membersTab(),
            if (_isAdmin) _settingsTab(),
          ],
        ),
      ),
    );
  }

  // вкладка «Главная»: публичная информация о компании для всех участников и выход
  Widget _homeTab() {
    return _page([
      _section('О компании', [
        Text(
          _company!['name'],
          style: Theme.of(context).textTheme.headlineSmall,
        ),
        const SizedBox(height: 12),
        Text('Участников: ${_members.length}'),
        Text('Ваша роль: ${_roleName(_myRole)}'),
      ]),
      const SizedBox(height: 16),
      // владелец выйти не может — сначала передаёт владение
      if (_isOwner)
        const Text(
          'Чтобы выйти из компании, сначала передайте владение другому участнику во вкладке «Участники».',
        )
      else
        OutlinedButton(
          onPressed: _leave,
          child: const Text('Выйти из компании'),
        ),
    ]);
  }

  // вкладка «Задачи»: список и кнопка создания
  Widget _tasksTab() {
    return Scaffold(
      floatingActionButton: FloatingActionButton.extended(
        onPressed: _newTask,
        icon: const Icon(Icons.add),
        label: const Text('Новая задача'),
      ),
      // долистали почти до конца — догружаем следующую порцию задач
      body: NotificationListener<ScrollNotification>(
        onNotification: (n) {
          if (n.metrics.extentAfter < 300) _loadMoreTasks();
          return false;
        },
        child: _page([
          if (_tasks.isEmpty)
            const Padding(
              padding: EdgeInsets.all(24),
              child: Text('Задач пока нет', textAlign: TextAlign.center),
            ),
          for (final t in _tasks)
            Card(
              child: ListTile(
                leading: Avatar(
                  api: widget.api,
                  profile: _profiles[t['responsible_id']],
                ),
                title: Text(t['title']),
                subtitle: Text(
                  'Поставил: ${_nameOf(t['author_id'])} · Ответственный: ${_nameOf(t['responsible_id'])}',
                ),
                trailing: Chip(label: Text(statusName(t['status']))),
                onTap: () => _openTask(t['id']),
              ),
            ),
          const SizedBox(height: 80), // место под кнопку «Новая задача»
        ]),
      ),
    );
  }

  // вкладка «Участники»: список и добавление
  Widget _membersTab() {
    return _page([
      _section('Участники', [for (final m in _members) _memberTile(m)]),
      // добавлять по коду пользователя — владелец и админ
      if (_isAdmin)
        _section('Добавить по коду пользователя', [
          TextField(
            controller: _secretCode,
            decoration: const InputDecoration(
              labelText: 'Секретный код пользователя',
            ),
          ),
          _button('Добавить', _addByUserCode),
        ]),
    ]);
  }

  // вкладка «Настройки» — только для владельца и админа:
  // название (меняет владелец), код компании, удаление компании (владелец)
  Widget _settingsTab() {
    return _page([
      // переименовать — только владелец
      if (_isOwner)
        _section('Название', [
          TextField(
            controller: _name,
            decoration: const InputDecoration(labelText: 'Название'),
          ),
          _button('Переименовать', _rename),
        ]),
      // код компании — владелец и админ
      _section('Код компании', [
        const Text('Передайте его, чтобы человек вступил сам.'),
        const SizedBox(height: 8),
        Row(
          children: [
            Expanded(
              child: SelectableText(
                _company!['join_code'],
                style: const TextStyle(fontSize: 18),
              ),
            ),
            IconButton(
              tooltip: 'Скопировать',
              icon: const Icon(Icons.copy),
              onPressed: () {
                Clipboard.setData(ClipboardData(text: _company!['join_code']));
                _toast('Скопировано');
              },
            ),
          ],
        ),
        _button('Выдать новый код', _regenerateJoinCode),
      ]),
      // удалить компанию — только владелец
      if (_isOwner) ...[
        const SizedBox(height: 16),
        OutlinedButton(
          onPressed: _delete,
          style: OutlinedButton.styleFrom(
            foregroundColor: Theme.of(context).colorScheme.error,
          ),
          child: const Text('Удалить компанию'),
        ),
      ],
    ]);
  }

  // строка участника: имя, роль и доступные действия
  Widget _memberTile(Map<String, dynamic> m) {
    final profileId = m['profile_id'] as int;
    final role = m['role'] as String;
    final isMe = profileId == _myProfileId;

    // действия с владельцем и с собой недоступны
    final canManage = !isMe && role != 'owner';

    return ListTile(
      contentPadding: EdgeInsets.zero,
      leading: Avatar(api: widget.api, profile: _profiles[profileId]),
      title: Text('${_nameOf(profileId)}${isMe ? ' (вы)' : ''}'),
      subtitle: Text(_roleName(role)),
      trailing: Wrap(
        spacing: 4,
        children: [
          // сменить роль — только владелец
          if (_isOwner && canManage)
            TextButton(
              onPressed: () =>
                  _changeRole(profileId, role == 'admin' ? 'member' : 'admin'),
              child: Text(
                role == 'admin' ? 'Сделать участником' : 'Сделать админом',
              ),
            ),
          // передать владение — отдельная кнопка, только владелец
          if (_isOwner && canManage)
            TextButton(
              onPressed: () => _transfer(profileId),
              child: const Text('Передать владение'),
            ),
          // удалить — владелец и админ
          if (_isAdmin && canManage)
            IconButton(
              tooltip: 'Удалить из компании',
              icon: const Icon(Icons.person_remove_outlined),
              onPressed: () => _remove(profileId),
            ),
        ],
      ),
    );
  }

  String _roleName(String role) {
    return switch (role) {
      'owner' => 'Владелец',
      'admin' => 'Админ',
      _ => 'Участник',
    };
  }

  // страница вкладки: колонка по центру с ограниченной шириной
  Widget _page(List<Widget> children) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 720),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: children,
            ),
          ),
        ),
      ],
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
}
