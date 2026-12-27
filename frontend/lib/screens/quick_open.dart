import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../note_tree.dart';
import 'file_view.dart';

class QuickOpen extends StatefulWidget {
  const QuickOpen({super.key, required this.tree});
  final NoteTree tree;

  @override
  State<QuickOpen> createState() => _QuickOpenState();
}

typedef _Result = ({NoteRef ref, String name, int? parent, IconData icon});

class _QuickOpenState extends State<QuickOpen> {
  final _scroll = ScrollController();
  final _results = <_Result>[];
  late final _focus = FocusNode(onKeyEvent: _key);
  Timer? _timer;
  String _query = '';
  int _version = 0;
  int _cursor = 0;
  int _index = 0;
  bool _loading = false;
  bool _more = true;
  bool _failed = false;
  static const _height = 58.0;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _timer?.cancel();
    _scroll.dispose();
    _focus.dispose();
    super.dispose();
  }

  void _search(String value) {
    _timer?.cancel();
    _version++;
    if (_scroll.hasClients) _scroll.jumpTo(0);
    setState(() {
      _query = value.trim();
      _results.clear();
      _cursor = _index = 0;
      _more = _loading = true;
      _failed = false;
      if (_query.isNotEmpty) {
        for (final dir in widget.tree.folders.values) {
          final String name = dir['name'];
          if (name.toLowerCase().contains(_query.toLowerCase())) {
            _results.add((
              ref: folderRef(dir['id']),
              name: name,
              parent: dir['parent_id'],
              icon: Icons.folder_outlined,
            ));
          }
        }
      }
    });
    _timer = Timer(const Duration(milliseconds: 180), _load);
  }

  Future<void> _load() async {
    final version = _version;
    setState(() {
      _loading = true;
      _failed = false;
    });
    try {
      final list = await widget.tree.api.findFiles(_query, beforeId: _cursor);
      if (!mounted || version != _version) return;
      for (final file in list) {
        _cursor = file['id'];
        _results.add((
          ref: noteRef(_cursor),
          name: file['filename'] ?? file['title'],
          parent: file['folder_id'],
          icon: fileIcon(file['file_type'] ?? 'text/plain'),
        ));
      }
      _more = list.isNotEmpty;
    } catch (_) {
      if (version == _version) _failed = true;
    } finally {
      if (mounted && version == _version) setState(() => _loading = false);
    }
  }

  KeyEventResult _key(FocusNode node, KeyEvent event) {
    if (event is KeyUpEvent) return KeyEventResult.ignored;
    final delta = switch (event.logicalKey) {
      LogicalKeyboardKey.arrowUp => -1,
      LogicalKeyboardKey.arrowDown => 1,
      _ => 0,
    };
    if (delta == 0 || _results.isEmpty) return KeyEventResult.ignored;
    setState(() => _index = (_index + delta).clamp(0, _results.length - 1));
    final pos = _scroll.position;
    final top = _index * _height;
    if (top < pos.pixels) {
      _scroll.jumpTo(top);
    } else if (top + _height > pos.pixels + pos.viewportDimension) {
      _scroll.jumpTo(top + _height - pos.viewportDimension);
    }
    if (_index == _results.length - 1 && _more && !_loading && !_failed) {
      _load();
    }
    return KeyEventResult.handled;
  }

  @override
  Widget build(BuildContext context) {
    return Dialog(
      insetPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 24),
      clipBehavior: Clip.antiAlias,
      child: SizedBox(
        width: 540,
        height: 410,
        child: Column(
          children: [
            TextField(
              autofocus: true,
              focusNode: _focus,
              onChanged: _search,
              onSubmitted: (_) {
                if (_results.isNotEmpty) {
                  Navigator.pop(context, _results[_index].ref);
                }
              },
              decoration: InputDecoration(
                hintText: 'Найти файл или папку',
                prefixIcon: const Icon(Icons.search),
                suffixIcon: IconButton(
                  tooltip: 'Закрыть поиск',
                  onPressed: () => Navigator.pop(context),
                  icon: const Icon(Icons.close),
                ),
              ),
            ),
            if (_loading) const LinearProgressIndicator(),
            Expanded(
              child: _results.isEmpty && !_more
                  ? const Center(child: Text('Ничего не найдено'))
                  : ListView.builder(
                      controller: _scroll,
                      itemExtent: _height,
                      padding: const EdgeInsets.symmetric(horizontal: 6),
                      itemCount: _results.length + (_more && !_loading ? 1 : 0),
                      itemBuilder: (context, index) {
                        if (index == _results.length) {
                          return TextButton(
                            onPressed: _load,
                            child: Text(
                              _failed ? 'Повторить поиск' : 'Показать ещё',
                            ),
                          );
                        }
                        final item = _results[index];
                        return ListTile(
                          dense: true,
                          selected: _index == index,
                          leading: Icon(item.icon, size: 21),
                          title: Text(
                            item.name,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                          subtitle: Text(
                            widget.tree.folderPath(item.parent),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                          onTap: () => Navigator.pop(context, item.ref),
                        );
                      },
                    ),
            ),
          ],
        ),
      ),
    );
  }
}
