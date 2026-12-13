import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../widgets/avatar.dart';
import '../widgets/chat_view.dart';
import 'company_screen.dart';
import 'tasks_screen.dart';

// TaskScreen — одна задача.
// Менять могут постановщик, ответственный, владелец и админ; удалять — владелец и админ.
// Кнопки показываются по правам, но права всё равно проверяет сервер.
class TaskScreen extends StatefulWidget {
  final Api api;
  final bool personal; // true — личная задача, false — задача компании
  final int taskId;
  final List<dynamic> members; // участники компании задачи; у личной — пусто
  final Map<int, Map<String, dynamic>> profiles; // профиль участника по id
  const TaskScreen({
    super.key,
    required this.api,
    required this.personal,
    required this.taskId,
    required this.members,
    required this.profiles,
  });

  @override
  State<TaskScreen> createState() => _TaskScreenState();
}

class _TaskScreenState extends State<TaskScreen> {
  Map<String, dynamic>? _task;
  String? _companyName; // название компании задачи; у личной — нет
  int? _myProfileId;

  final _title = TextEditingController();
  final _description = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  // моя роль в компании задачи
  String get _myRole {
    for (final m in widget.members) {
      if (m['profile_id'] == _myProfileId) return m['role'];
    }
    return 'member';
  }

  // личная задача — видит и меняет только автор
  bool get _personal => widget.personal;

  // менять могут постановщик, ответственный, владелец и админ; личную — автор
  bool get _canEdit {
    if (_task == null) return false;
    if (_task!['author_id'] == _myProfileId) return true;
    if (_task!['responsible_id'] == _myProfileId) return true;
    if (_myRole == 'owner') return true;
    if (_myRole == 'admin') return true;
    return false;
  }

  // имя участника по id профиля
  String _name(int profileId) =>
      widget.profiles[profileId]?['display_name'] as String? ?? '—';

  // строка с человеком задачи: аватар, имя и кем он приходится задаче
  Widget _person(int profileId, String role) {
    return ListTile(
      contentPadding: EdgeInsets.zero,
      leading: Avatar(api: widget.api, profile: widget.profiles[profileId]),
      title: Text(_name(profileId)),
      subtitle: Text(role),
    );
  }

  // удалять могут владелец и админ; личную — автор
  bool get _canDelete {
    if (_personal) return true;
    return _myRole == 'owner' || _myRole == 'admin';
  }

  // загружаем задачу, свой профиль и название компании задачи
  Future<void> _load() async {
    await _run(() async {
      final me = await widget.api.myProfile();
      final task = await widget.api.task(_personal, widget.taskId);
      final company = _personal
          ? null
          : await widget.api.company(task['company_id']);
      setState(() {
        _myProfileId = me['id'];
        _task = task;
        _companyName = company?['name'];
        _title.text = task['title'];
        _description.text = task['description'] ?? '';
      });
    });
  }

  // открываем компанию задачи
  void _openCompany() {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) =>
            CompanyScreen(api: widget.api, companyId: _task!['company_id']),
      ),
    );
  }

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

  Future<void> _save() => _run(() async {
    await widget.api.updateTask(_personal, widget.taskId, {
      'title': _title.text.trim(),
      'description': _description.text,
    });
    await _load();
  }, done: 'Задача сохранена');

  Future<void> _setStatus(String status) => _run(() async {
    await widget.api.updateTask(_personal, widget.taskId, {'status': status});
    await _load();
  });

  Future<void> _setResponsible(int profileId) => _run(() async {
    await widget.api.changeResponsible(widget.taskId, profileId);
    await _load();
  }, done: 'Ответственный изменён');

  Future<void> _delete() async {
    // спрашиваем подтверждение
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Удалить задачу?'),
        content: const Text(
          'Задача будет удалена без возможности восстановления.',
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

    await _run(() async {
      await widget.api.deleteTask(_personal, widget.taskId);
      if (mounted) Navigator.pop(context);
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_task == null) {
      return Scaffold(
        appBar: AppBar(),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    // две вкладки: сама задача и переписка по ней
    return DefaultTabController(
      length: 2,
      child: Scaffold(
        appBar: AppBar(
          title: Text(_task!['title']),
          bottom: const TabBar(
            tabs: [
              Tab(text: 'Задача'),
              Tab(text: 'Обсуждение'),
            ],
          ),
        ),
        body: TabBarView(
          children: [
            ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 560),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        _section('Статус', [
                          // менять статус — кнопками, смотреть — подписью
                          if (_canEdit)
                            SegmentedButton<String>(
                              segments: const [
                                ButtonSegment(
                                  value: 'new',
                                  label: Text('Новая'),
                                ),
                                ButtonSegment(
                                  value: 'in_progress',
                                  label: Text('В работе'),
                                ),
                                ButtonSegment(
                                  value: 'done',
                                  label: Text('Готово'),
                                ),
                              ],
                              selected: {_task!['status']},
                              onSelectionChanged: (s) => _setStatus(s.first),
                            )
                          else
                            Text(statusName(_task!['status'])),
                        ]),
                        // у личной задачи людей и компании нет — это всегда вы
                        if (!_personal)
                          _section('Люди', [
                            // компания задачи; нажатие открывает её
                            ListTile(
                              contentPadding: EdgeInsets.zero,
                              leading: const CircleAvatar(
                                child: Icon(Icons.business),
                              ),
                              title: Text(_companyName ?? '…'),
                              subtitle: const Text('Компания'),
                              trailing: const Icon(Icons.chevron_right),
                              onTap: _openCompany,
                            ),
                            _person(_task!['author_id'], 'Поставил'),
                            const SizedBox(height: 8),
                            if (_canEdit)
                              DropdownButtonFormField<int>(
                                // key: после смены ответственного поле пересоздаётся с новым значением
                                key: ValueKey(_task!['responsible_id']),
                                initialValue: _task!['responsible_id'],
                                decoration: const InputDecoration(
                                  labelText: 'Ответственный',
                                ),
                                items: [
                                  for (final m in widget.members)
                                    DropdownMenuItem(
                                      value: m['profile_id'] as int,
                                      child: Row(
                                        children: [
                                          Avatar(
                                            api: widget.api,
                                            profile: widget
                                                .profiles[m['profile_id']],
                                            radius: 12,
                                          ),
                                          const SizedBox(width: 8),
                                          Text(_name(m['profile_id'])),
                                        ],
                                      ),
                                    ),
                                ],
                                onChanged: (id) {
                                  if (id != null &&
                                      id != _task!['responsible_id']) {
                                    _setResponsible(id);
                                  }
                                },
                              )
                            else
                              _person(
                                _task!['responsible_id'],
                                'Ответственный',
                              ),
                          ]),
                        _section('Задача', [
                          TextField(
                            controller: _title,
                            readOnly: !_canEdit,
                            decoration: const InputDecoration(
                              labelText: 'Название',
                            ),
                          ),
                          TextField(
                            controller: _description,
                            readOnly: !_canEdit,
                            maxLines: 5,
                            decoration: const InputDecoration(
                              labelText: 'Описание',
                            ),
                          ),
                          if (_canEdit)
                            Padding(
                              padding: const EdgeInsets.only(top: 12),
                              child: Align(
                                alignment: Alignment.centerLeft,
                                child: FilledButton.tonal(
                                  onPressed: _save,
                                  child: const Text('Сохранить'),
                                ),
                              ),
                            ),
                        ]),
                        if (_canDelete) ...[
                          const SizedBox(height: 16),
                          OutlinedButton(
                            onPressed: _delete,
                            style: OutlinedButton.styleFrom(
                              foregroundColor: Theme.of(context)
                                  .colorScheme
                                  .error,
                            ),
                            child: const Text('Удалить задачу'),
                          ),
                        ],
                      ],
                    ),
                  ),
                ),
              ],
            ),
            // переписка в задаче
            ChatView(
              path: widget.api.taskMessagesPath(_personal, widget.taskId),
              api: widget.api,
              profiles: widget.profiles,
              myProfileId: _myProfileId!,
            ),
          ],
        ),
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
}
