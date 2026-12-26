import 'dart:async';
import 'dart:js_interop';

import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:web/web.dart' as web;

import '../api.dart';
import '../dates.dart';
import '../file_type.dart';
import '../screens/profile_screen.dart';
import 'avatar.dart';
import 'message_file.dart';

class ChatView extends StatefulWidget {
  final String path;

  final Api api;
  final Map<int, Map<String, dynamic>> profiles;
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

  late final Map<int, Map<String, dynamic>> _profiles = Map.of(widget.profiles);

  final Set<int> _deleted = {};
  final _text = TextEditingController();
  final _scroll = ScrollController();
  Timer? _timer;
  bool _ready = false;
  bool _loading = false;
  bool _loadingOlder = false;
  bool _olderEnd = false;

  String? _fileName;
  Uint8List? _fileBytes;
  bool _sending = false;

  final _focus = FocusNode();
  late final JSFunction _onPaste = _paste.toJS;

  @override
  void initState() {
    super.initState();
    _loadLast();

    _timer = Timer.periodic(const Duration(seconds: 3), (_) => _loadNew());

    _scroll.addListener(() {
      if (_scroll.position.extentAfter < 300) _loadOlder();
    });

    web.document.addEventListener('paste', _onPaste);
  }

  @override
  void dispose() {
    _timer?.cancel();
    web.document.removeEventListener('paste', _onPaste);
    _text.dispose();
    _focus.dispose();
    _scroll.dispose();
    super.dispose();
  }

  void _paste(web.Event event) {
    if (!_focus.hasFocus || _sending) return;

    final files = (event as web.ClipboardEvent).clipboardData?.files;
    if (files == null || files.length == 0) return;

    event.preventDefault();

    final file = files.item(0)!;
    file.arrayBuffer().toDart.then((buffer) {
      if (!mounted) return;
      setState(() {
        _fileName = file.name.isEmpty ? 'вставка.png' : file.name;
        _fileBytes = buffer.toDart.asUint8List();
      });

      _focus.requestFocus();
    });
  }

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
      _ready = true;
    }
  }

  Future<void> _loadNew() async {
    if (!_ready || _loading) return;
    _loading = true;

    try {
      final lastMessageId = _messages.isEmpty ? 0 : _messages.last['id'] as int;
      final fresh = await widget.api.newMessages(widget.path, lastMessageId);

      if (fresh.isEmpty || !mounted) return;

      await _loadAuthors(fresh);
      setState(() => _messages.addAll(fresh));
      _scrollToBottom();
    } catch (_) {
    } finally {
      _loading = false;
    }
  }

  Future<void> _loadOlder() async {
    if (!_ready || _loadingOlder || _olderEnd || _messages.isEmpty) return;
    _loadingOlder = true;

    try {
      final firstMessageId = _messages.first['id'] as int;
      final older = await widget.api.messages(
        widget.path,
        beforeId: firstMessageId,
      );

      if (older.isEmpty) {
        _olderEnd = true;
        return;
      }

      await _loadAuthors(older);
      if (!mounted) return;

      setState(() => _messages.insertAll(0, older));
    } catch (_) {
    } finally {
      _loadingOlder = false;
    }
  }

  Future<void> _loadAuthors(List<dynamic> messages) async {
    final unknown = messages
        .map((m) => m['author_id'] as int)
        .where((id) => !_profiles.containsKey(id))
        .toSet();
    final loaded = await widget.api.profiles(unknown);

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
    if (_sending) return;

    final text = _text.text.trim();
    final fileName = _fileName;
    final fileBytes = _fileBytes;

    if (text.isEmpty && fileBytes == null) return;

    setState(() => _sending = true);

    try {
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

      if (_scroll.hasClients) _scroll.jumpTo(0);
    } on ApiException catch (e) {
      _toast(e.message);
    } catch (_) {
      _toast('нет связи с сервером');
    } finally {
      if (mounted) setState(() => _sending = false);

      _focus.requestFocus();
    }
  }

  Future<void> _pickFile() async {
    final file = await FilePicker.pickFile();

    if (file == null) return;

    final bytes = await file.xFile.readAsBytes();
    setState(() {
      _fileName = file.name;
      _fileBytes = bytes;
    });
  }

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

  void _scrollToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scroll.hasClients) return;

      final nearBottom = _scroll.offset < 200;
      if (nearBottom) _scroll.jumpTo(0);
    });
  }

  Widget _authorName(int authorId) {
    final style = Theme.of(context).textTheme.labelMedium;
    final authorName = _profiles[authorId]?['display_name'] as String? ?? '…';
    final name = Text(authorName, style: style);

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
          if (!mine) _authorName(m['author_id'] as int),

          if (m['file_name'] != null) ...[
            const SizedBox(height: 4),
            MessageFile(
              key: ValueKey(m['id']),
              api: widget.api,
              path: widget.path,
              message: m,
            ),
          ],

          if ((m['text'] as String).isNotEmpty) SelectableText(m['text']),
          const SizedBox(height: 2),
          Text(
            formatMessageTime(m['created_at']),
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
        Expanded(
          child: _messages.isEmpty
              ? const Center(child: Text('Сообщений пока нет'))
              : ListView.builder(
                  controller: _scroll,
                  reverse: true,
                  padding: const EdgeInsets.all(16),
                  itemCount: _messages.length,
                  itemBuilder: (_, i) {
                    final m = _messages[_messages.length - 1 - i];
                    final mine = m['author_id'] == widget.myProfileId;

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
                                padding: const EdgeInsets.only(
                                  top: 4,
                                  right: 8,
                                ),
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

        if (_fileName != null)
          Padding(
            padding: const EdgeInsets.fromLTRB(8, 8, 8, 0),
            child: Align(
              alignment: Alignment.centerLeft,
              child: canPreviewImage(fileMimeType(_fileName!, _fileBytes!))
                  ? _imagePreview()
                  : InputChip(
                      avatar: const Icon(Icons.attach_file),
                      label: Text(_fileName!),
                      onDeleted: _sending ? null : _clearFile,
                    ),
            ),
          ),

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
