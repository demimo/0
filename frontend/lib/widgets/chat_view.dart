import 'dart:async';
import 'dart:js_interop';

import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:web/web.dart' as web;

import '../api.dart';
import '../screens/profile_screen.dart';
import 'avatar.dart';
import 'message_file.dart';
import 'message_search.dart';

// ChatView — переписка: список сообщений и поле ввода.
// Один и тот же виджет для чата задачи и чата компании: отличается только адрес
// переписки path, например /companies/5/messages.
// Сначала загружаются последние сообщения, более старые — при прокрутке вверх.
// Новые сообщения подгружаются сами раз в 3 секунды.
// К сообщению можно прикрепить один файл: картинку, видео или документ.
class ChatView extends StatefulWidget {
  final String path; // адрес переписки
  // api — сообщения, файлы, профили незнакомых авторов
  final Api api;
  final Map<int, Map<String, dynamic>>
  profiles; // уже известные профили авторов по id
  final int myProfileId;

  const ChatView({
    super.key,
    required this.path,
    required this.api,
    required this.profiles,
    required this.myProfileId,
  });

  @override
  State<ChatView> createState() => _ChatViewState();
}

class _ChatViewState extends State<ChatView> {
  final List<dynamic> _messages = [];
  // профили авторов: сначала те, что передали снаружи, остальные догружаются сами
  late final Map<int, Map<String, dynamic>> _profiles = Map.of(widget.profiles);
  // авторы, удалившие аккаунт: их профиль не открыть
  final Set<int> _deleted = {};
  final _text = TextEditingController();
  final _scroll = ScrollController();
  Timer? _timer;
  bool _ready = false; // первая порция загружена — можно спрашивать новые
  bool _loading = false; // идёт загрузка новых — следующую не начинаем
  bool _loadingOlder = false; // идёт загрузка старых — следующую не начинаем
  bool _olderEnd = false; // старых сообщений больше нет
  // прикреплённый, но ещё не отправленный файл: выбран кнопкой или вставлен Ctrl+V
  String? _fileName;
  Uint8List? _fileBytes;
  bool _sending = false; // файл отправляется — кнопку отправки блокируем

  // поле ввода: вставку файла ловим, только когда курсор в нём
  final _focus = FocusNode();
  late final JSFunction _onPaste = _paste.toJS;

  @override
  void initState() {
    super.initState();
    _loadLast();

    // раз в 3 секунды спрашиваем новые сообщения
    _timer = Timer.periodic(const Duration(seconds: 3), (_) => _loadNew());

    // долистали почти до самого старого — догружаем более старые;
    // список перевёрнут, поэтому старые — «после» видимой части
    _scroll.addListener(() {
      if (_scroll.position.extentAfter < 300) _loadOlder();
    });

    // Ctrl+V: браузер сообщает о вставке событием paste
    web.document.addEventListener('paste', _onPaste);
  }

  @override
  void dispose() {
    // экран закрыт — перестаём спрашивать и слушать вставку
    _timer?.cancel();
    web.document.removeEventListener('paste', _onPaste);
    _text.dispose();
    _focus.dispose();
    _scroll.dispose();
    super.dispose();
  }

  // Ctrl+V: если в буфере файл (например, скриншот) — прикрепляем его.
  // Обычный текст вставляется в поле само, его не трогаем.
  void _paste(web.Event event) {
    // курсор не в поле этой переписки — вставка не нам
    if (!_focus.hasFocus || _sending) return;

    // файлов в буфере нет — это текст
    final files = (event as web.ClipboardEvent).clipboardData?.files;
    if (files == null || files.length == 0) return;

    // файл обрабатываем сами — браузеру вставлять его в поле не даём,
    // иначе поле ввода сбивается и Enter перестаёт отправлять
    event.preventDefault();

    // берём первый файл и читаем его байты
    final file = files.item(0)!;
    file.arrayBuffer().toDart.then((buffer) {
      if (!mounted) return;
      setState(() {
        // у скриншота имени нет — придумываем по типу
        _fileName = file.name.isEmpty ? 'вставка.png' : file.name;
        _fileBytes = buffer.toDart.asUint8List();
      });

      // курсор остаётся в поле: можно дописать текст и нажать Enter
      _focus.requestFocus();
    });
  }

  // загружаем последнюю порцию сообщений — с неё открывается переписка
  Future<void> _loadLast() async {
    try {
      final last = await widget.api.messages(widget.path);
      await _loadAuthors(last);
      if (!mounted) return;

      setState(() {
        _messages.addAll(last);
        _ready = true;
      });
    } catch (_) {
      // не загрузилось — попробуем вместе с новыми через 3 секунды
      _ready = true;
    }
  }

  // догружаем сообщения новее последнего полученного
  Future<void> _loadNew() async {
    if (!_ready || _loading) return;
    _loading = true;

    try {
      // id последнего сообщения; сообщений нет — берём все
      final lastMessageId = _messages.isEmpty ? 0 : _messages.last['id'] as int;
      final fresh = await widget.api.newMessages(widget.path, lastMessageId);

      // новых нет — ничего не делаем
      if (fresh.isEmpty || !mounted) return;

      await _loadAuthors(fresh);
      setState(() => _messages.addAll(fresh));
      _scrollToBottom();
    } catch (_) {
      // ошибку при фоновой загрузке не показываем — попробуем через 3 секунды
    } finally {
      _loading = false;
    }
  }

  // догружаем порцию сообщений старше самого старого полученного
  Future<void> _loadOlder() async {
    if (!_ready || _loadingOlder || _olderEnd || _messages.isEmpty) return;
    _loadingOlder = true;

    try {
      final firstMessageId = _messages.first['id'] as int;
      final older = await widget.api.messages(
        widget.path,
        beforeId: firstMessageId,
      );

      // старше ничего нет — больше не спрашиваем
      if (older.isEmpty) {
        _olderEnd = true;
        return;
      }

      await _loadAuthors(older);
      if (!mounted) return;

      // старые — в начало; список перевёрнут, поэтому видимая часть не сдвигается
      setState(() => _messages.insertAll(0, older));
    } catch (_) {
      // не загрузилось — попробуем при следующей прокрутке
    } finally {
      _loadingOlder = false;
    }
  }

  // догружаем профили авторов, которых ещё не знаем
  // (например, вышли из компании или это сообщения личной задачи)
  Future<void> _loadAuthors(List<dynamic> messages) async {
    // кого ещё не знаем — догружаем одним запросом
    final unknown = messages
        .map((m) => m['author_id'] as int)
        .where((id) => !_profiles.containsKey(id))
        .toSet();
    final loaded = await widget.api.profiles(unknown);

    // кого нет в ответе — тот удалил аккаунт
    for (final id in unknown) {
      if (loaded[id] != null) {
        _profiles[id] = loaded[id]!;
      } else {
        _profiles[id] = {'display_name': 'Удалённый пользователь'};
        _deleted.add(id);
      }
    }
  }

  Future<void> _send() async {
    // прошлое сообщение ещё отправляется — второй раз не шлём
    if (_sending) return;

    final text = _text.text.trim();
    final fileName = _fileName;
    final fileBytes = _fileBytes;

    // пустое и без файла не отправляем
    if (text.isEmpty && fileBytes == null) return;

    setState(() => _sending = true);

    try {
      // с файлом — формой, без файла — обычным сообщением
      if (fileBytes != null) {
        await widget.api.sendMessageWithFile(
          widget.path,
          text,
          fileName!,
          fileBytes,
        );
      } else {
        await widget.api.sendMessage(widget.path, text);
      }

      _text.clear();
      _clearFile();
      await _loadNew();

      // своё сообщение показываем всегда, даже если листали вверх
      if (_scroll.hasClients) _scroll.jumpTo(0);
    } on ApiException catch (e) {
      _toast(e.message);
    } catch (_) {
      _toast('нет связи с сервером');
    } finally {
      if (mounted) setState(() => _sending = false);
      // курсор остаётся в поле — можно сразу писать следующее
      _focus.requestFocus();
    }
  }

  // выбрать файл для прикрепления
  Future<void> _pickFile() async {
    final file = await FilePicker.pickFile();

    // окно закрыли, ничего не выбрав
    if (file == null) return;

    // читаем файл в память — так же, как при вставке
    final bytes = await file.xFile.readAsBytes();
    setState(() {
      _fileName = file.name;
      _fileBytes = bytes;
    });
  }

  // картинка ли это — по расширению имени
  bool _isImage(String name) {
    final extension = name.split('.').last.toLowerCase();
    return ['png', 'jpg', 'jpeg', 'gif', 'webp'].contains(extension);
  }

  // превью прикреплённой картинки с крестиком в углу
  Widget _imagePreview() {
    return Stack(
      children: [
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: Image.memory(_fileBytes!, height: 120, fit: BoxFit.contain),
        ),
        Positioned(
          top: 4,
          right: 4,
          child: IconButton.filledTonal(
            tooltip: 'Убрать',
            iconSize: 16,
            visualDensity: VisualDensity.compact,
            icon: const Icon(Icons.close),
            onPressed: _sending ? null : _clearFile,
          ),
        ),
      ],
    );
  }

  // убрать прикреплённый файл
  void _clearFile() {
    setState(() {
      _fileName = null;
      _fileBytes = null;
    });
  }

  void _toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  // пришли новые сообщения: если пользователь внизу — показываем их;
  // если он листает старые — не дёргаем его (так обычно делают мессенджеры)
  void _scrollToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scroll.hasClients) return;

      // в перевёрнутом списке «низ» — это 0
      final nearBottom = _scroll.offset < 200;
      if (nearBottom) _scroll.jumpTo(0);
    });
  }

  // "2026-10-20T06:33:40Z" → "06:33" сегодня, иначе "20.10 06:33"
  String _time(String iso) {
    final d = DateTime.parse(iso).toLocal();
    final now = DateTime.now();
    String two(int n) => n.toString().padLeft(2, '0');

    final time = '${two(d.hour)}:${two(d.minute)}';
    final today =
        d.year == now.year && d.month == now.month && d.day == now.day;
    if (today) return time;

    return '${two(d.day)}.${two(d.month)} $time';
  }

  // имя автора над сообщением; нажатие открывает его профиль
  Widget _authorName(int authorId) {
    final style = Theme.of(context).textTheme.labelMedium;
    final authorName = _profiles[authorId]?['display_name'] as String? ?? '…';
    final name = Text(authorName, style: style);

    // удалённого пользователя открыть нельзя
    if (_deleted.contains(authorId)) return name;

    return InkWell(
      onTap: () => Navigator.push(
        context,
        MaterialPageRoute(
          builder: (_) => ProfileScreen(api: widget.api, profileId: authorId),
        ),
      ),
      child: Text(
        authorName,
        style: style?.copyWith(
          color: Theme.of(context).colorScheme.primary,
          decoration: TextDecoration.underline,
        ),
      ),
    );
  }

  // пузырь сообщения: имя автора у чужих, файл, текст и время
  Widget _bubble(Map<String, dynamic> m, bool mine) {
    final colors = Theme.of(context).colorScheme;

    return Container(
      constraints: const BoxConstraints(maxWidth: 480),
      margin: const EdgeInsets.symmetric(vertical: 4),
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: mine ? colors.primaryContainer : colors.surfaceContainerHighest,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // имя автора — у чужих сообщений; по нажатию открывается профиль
          if (!mine) _authorName(m['author_id'] as int),
          // файл сообщения: картинка или карточка «Скачать»
          if (m['file_name'] != null) ...[
            const SizedBox(height: 4),
            MessageFile(
              key: ValueKey(m['id']),
              api: widget.api,
              path: widget.path,
              message: m,
            ),
          ],
          // текст; у сообщения только с файлом его нет
          if ((m['text'] as String).isNotEmpty) SelectableText(m['text']),
          const SizedBox(height: 2),
          Text(
            _time(m['created_at']),
            style: Theme.of(context).textTheme.labelSmall,
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        // поиск по этой переписке — справа над сообщениями
        Align(
          alignment: Alignment.centerRight,
          child: TextButton.icon(
            onPressed: () => showDialog(
              context: context,
              builder: (_) => MessageSearch(
                api: widget.api,
                path: widget.path,
                profiles: _profiles,
              ),
            ),
            icon: const Icon(Icons.search),
            label: const Text('Поиск'),
          ),
        ),
        const Divider(height: 1),
        // сообщения
        Expanded(
          child: _messages.isEmpty
              ? const Center(child: Text('Сообщений пока нет'))
              // список перевёрнут (reverse): он начинается снизу, поэтому
              // переписка сразу открывается на последних сообщениях, а
              // догружающиеся картинки не сдвигают её вверх
              : ListView.builder(
                  controller: _scroll,
                  reverse: true,
                  padding: const EdgeInsets.all(16),
                  itemCount: _messages.length,
                  itemBuilder: (_, i) {
                    // i = 0 — самое новое сообщение (внизу)
                    final m = _messages[_messages.length - 1 - i];
                    final mine = m['author_id'] == widget.myProfileId;

                    // свои сообщения — справа, чужие — слева с аватаром и именем автора
                    return KeyedSubtree(
                      key: ValueKey(m['id']),
                      child: Align(
                        alignment: mine
                            ? Alignment.centerRight
                            : Alignment.centerLeft,
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            if (!mine)
                              Padding(
                                padding: const EdgeInsets.only(top: 4, right: 8),
                                child: Avatar(
                                  api: widget.api,
                                  profile: _profiles[m['author_id']],
                                  radius: 16,
                                ),
                              ),
                            Flexible(child: _bubble(m, mine)),
                          ],
                        ),
                      ),
                    );
                  },
                ),
        ),
        const Divider(height: 1),
        // прикреплённый файл над полем ввода: картинка — превью, остальное — имя;
        // крестик — убрать
        if (_fileName != null)
          Padding(
            padding: const EdgeInsets.fromLTRB(8, 8, 8, 0),
            child: Align(
              alignment: Alignment.centerLeft,
              child: _isImage(_fileName!)
                  ? _imagePreview()
                  : InputChip(
                      avatar: const Icon(Icons.attach_file),
                      label: Text(_fileName!),
                      onDeleted: _sending ? null : _clearFile,
                    ),
            ),
          ),
        // поле ввода; Enter — отправить
        Padding(
          padding: const EdgeInsets.all(8),
          child: Row(
            children: [
              IconButton(
                tooltip: 'Прикрепить файл',
                icon: const Icon(Icons.attach_file),
                onPressed: _sending ? null : _pickFile,
              ),
              Expanded(
                // Enter ловим как нажатие клавиши, а не через onSubmitted:
                // после вставки файла браузер иногда не присылает «отправку»
                // полю ввода, а нажатие клавиши приходит всегда
                child: CallbackShortcuts(
                  bindings: {
                    const SingleActivator(LogicalKeyboardKey.enter): _send,
                    const SingleActivator(LogicalKeyboardKey.numpadEnter):
                        _send,
                  },
                  child: TextField(
                    controller: _text,
                    focusNode: _focus,
                    decoration: const InputDecoration(
                      hintText: 'Сообщение',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ),
              ),
              const SizedBox(width: 8),
              // пока файл отправляется — крутилка вместо кнопки
              if (_sending)
                const Padding(
                  padding: EdgeInsets.all(8),
                  child: SizedBox(
                    width: 24,
                    height: 24,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                )
              else
                IconButton.filled(
                  tooltip: 'Отправить',
                  icon: const Icon(Icons.send),
                  onPressed: _send,
                ),
            ],
          ),
        ),
      ],
    );
  }
}
