import 'package:material_ui/material_ui.dart';

import '../api.dart';

// MessageSearch — окно поиска по одной переписке.
// Сначала список найденных сообщений (новые сверху); нажатие на найденное
// показывает его вместе с соседними сообщениями, само оно подсвечено.
class MessageSearch extends StatefulWidget {
  final Api api;
  final String path; // адрес переписки, например /companies/5/messages
  final Map<int, Map<String, dynamic>>
  profiles; // уже известные профили авторов

  const MessageSearch({
    super.key,
    required this.api,
    required this.path,
    required this.profiles,
  });

  @override
  State<MessageSearch> createState() => _MessageSearchState();
}

class _MessageSearchState extends State<MessageSearch> {
  final _query = TextEditingController();
  // профили авторов: сначала те, что передали снаружи, остальные догружаются
  late final Map<int, Map<String, dynamic>> _profiles = Map.of(widget.profiles);

  // найденные сообщения; null — ещё не искали
  List<dynamic>? _results;
  // найденное с соседями; null — показываем список найденного
  List<dynamic>? _around;
  // id найденного сообщения, вокруг которого показываем
  int? _aroundId;
  // подсвеченное сообщение — к нему прокручиваем
  final _highlight = GlobalKey();

  // ищем заново по введённому тексту и показываем всё найденное, новые сверху.
  // Сервер отдаёт порциями по порядку отправки — спрашиваем всё более старые,
  // пока порции не кончатся
  Future<void> _search() async {
    final query = _query.text.trim();
    if (query.isEmpty) return;

    await _run(() async {
      final found = <dynamic>[]; // по порядку отправки
      while (true) {
        final page = await widget.api.searchMessages(
          widget.path,
          query,
          beforeId: found.isEmpty ? 0 : found.first['id'] as int,
        );
        if (page.isEmpty) break;
        found.insertAll(0, page);
      }

      await _loadAuthors(found);
      setState(() => _results = found.reversed.toList());
    });
  }

  // показываем найденное сообщение вместе с соседними и прокручиваем к нему:
  // порция до него (вместе с ним) и порция после
  Future<void> _openAround(int messageId) async {
    await _run(() async {
      final before = await widget.api.messages(
        widget.path,
        beforeId: messageId + 1,
      );
      final after = await widget.api.newMessages(widget.path, messageId);
      final around = [...before, ...after];
      await _loadAuthors(around);
      setState(() {
        _around = around;
        _aroundId = messageId;
      });

      // после отрисовки прокручиваем к подсвеченному сообщению
      WidgetsBinding.instance.addPostFrameCallback((_) {
        final target = _highlight.currentContext;
        if (target != null) Scrollable.ensureVisible(target, alignment: 0.5);
      });
    });
  }

  // догружаем профили авторов, которых ещё не знаем
  Future<void> _loadAuthors(List<dynamic> messages) async {
    // кого ещё не знаем — догружаем одним запросом;
    // кого нет в ответе — тот удалил аккаунт
    final unknown = messages
        .map((m) => m['author_id'] as int)
        .where((id) => !_profiles.containsKey(id))
        .toSet();
    final loaded = await widget.api.profiles(unknown);
    for (final id in unknown) {
      _profiles[id] = loaded[id] ?? {'display_name': 'Удалённый пользователь'};
    }
  }

  // выполняет действие; ошибку показывает внизу
  Future<void> _run(Future<void> Function() action) async {
    try {
      await action();
    } on ApiException catch (e) {
      _toast(e.message);
    } catch (_) {
      _toast('нет связи с сервером');
    }
  }

  void _toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  // "2026-10-20T06:33:40Z" → "20.10.2026 06:33"
  String _date(String iso) {
    final d = DateTime.parse(iso).toLocal();
    String two(int n) => n.toString().padLeft(2, '0');
    return '${two(d.day)}.${two(d.month)}.${d.year} ${two(d.hour)}:${two(d.minute)}';
  }

  // текст сообщения; у сообщения только с файлом — имя файла
  String _text(Map<String, dynamic> m) {
    final text = m['text'] as String;
    return text.isNotEmpty ? text : '📎 ${m['file_name'] ?? 'файл'}';
  }

  String _author(Map<String, dynamic> m) =>
      _profiles[m['author_id']]?['display_name'] as String? ?? '…';

  @override
  Widget build(BuildContext context) {
    return Dialog(
      child: SizedBox(
        width: 600,
        height: 640,
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: _around == null ? _resultsView() : _aroundView(),
        ),
      ),
    );
  }

  // поле поиска и найденные сообщения
  Widget _resultsView() {
    return Column(
      children: [
        TextField(
          controller: _query,
          autofocus: true,
          decoration: InputDecoration(
            hintText: 'Поиск по переписке',
            border: const OutlineInputBorder(),
            suffixIcon: IconButton(
              tooltip: 'Найти',
              icon: const Icon(Icons.search),
              onPressed: _search,
            ),
          ),
          onSubmitted: (_) => _search(),
        ),
        const SizedBox(height: 8),
        Expanded(
          child: _results == null
              ? const Center(child: Text('Введите слово или его часть'))
              : _results!.isEmpty
              ? const Center(child: Text('Ничего не найдено'))
              : ListView(
                  children: [
                    for (final m in _results!)
                      ListTile(
                        title: Text(_author(m)),
                        subtitle: Text(
                          _text(m),
                          maxLines: 3,
                          overflow: TextOverflow.ellipsis,
                        ),
                        trailing: Text(_date(m['created_at'])),
                        onTap: () => _openAround(m['id']),
                      ),
                  ],
                ),
        ),
        Align(
          alignment: Alignment.centerRight,
          child: TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Закрыть'),
          ),
        ),
      ],
    );
  }

  // найденное сообщение вместе с соседними; оно само подсвечено
  Widget _aroundView() {
    final colors = Theme.of(context).colorScheme;

    return Column(
      children: [
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            onPressed: () => setState(() => _around = null),
            icon: const Icon(Icons.arrow_back),
            label: const Text('К результатам'),
          ),
        ),
        Expanded(
          child: SingleChildScrollView(
            child: Column(
              children: [
                for (final m in _around!)
                  Container(
                    key: m['id'] == _aroundId ? _highlight : null,
                    width: double.infinity,
                    margin: const EdgeInsets.symmetric(vertical: 2),
                    padding: const EdgeInsets.all(8),
                    decoration: BoxDecoration(
                      color: m['id'] == _aroundId
                          ? colors.primaryContainer
                          : null,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          '${_author(m)} · ${_date(m['created_at'])}',
                          style: Theme.of(context).textTheme.labelMedium,
                        ),
                        SelectableText(_text(m)),
                      ],
                    ),
                  ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
