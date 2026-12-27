import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../dates.dart';
import '../note_tree.dart';
import '../notes.dart';
import 'file_view.dart';

class TrashList extends StatefulWidget {
  const TrashList({super.key, required this.notes});
  final Notes notes;

  @override
  State<TrashList> createState() => _TrashListState();
}

class _TrashListState extends State<TrashList> {
  final _selected = <NoteRef>{};
  Notes get notes => widget.notes;

  Future<void> _apply(NoteOperation op) async {
    final refs = _selected.isEmpty
        ? notes.trash.keys.toSet()
        : _selected.toSet();
    if (refs.isEmpty) return;
    if (op == NoteOperation.purge) {
      final ok = await showDialog<bool>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: Text(
            _selected.isEmpty ? 'Очистить корзину?' : 'Удалить навсегда?',
          ),
          content: Text(
            'Элементов: ${refs.length}. Восстановить их и содержимое выбранных папок будет невозможно.',
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Отмена'),
            ),
            FilledButton(
              style: FilledButton.styleFrom(
                backgroundColor: Theme.of(ctx).colorScheme.error,
              ),
              onPressed: () => Navigator.pop(ctx, true),
              child: const Text('Удалить навсегда'),
            ),
          ],
        ),
      );
      if (!mounted || ok != true) return;
    }
    try {
      await notes.apply(op, refs);
      if (mounted) setState(() => _selected.clear());
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            e is ApiException ? e.message : 'Не удалось выполнить действие',
          ),
        ),
      );
      notes.loadTrash();
    }
  }

  @override
  Widget build(BuildContext context) {
    final items = notes.trash.entries.toList();
    _selected.retainAll(notes.trash.keys.toSet());
    final busy = notes.opening || notes.trashLoading;
    final colors = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(
        leading: IconButton(
          tooltip: 'К файлам',
          onPressed: notes.showFiles,
          icon: const Icon(Icons.arrow_back),
        ),
        titleSpacing: 0,
        title: const Text('Корзина'),
        actions: [
          IconButton(
            tooltip: 'Отменить действие (Ctrl+Z)',
            onPressed: busy || !notes.canUndo ? null : notes.undo,
            icon: const Icon(Icons.undo, size: 20),
          ),
          IconButton(
            tooltip: 'Обновить',
            onPressed: busy ? null : notes.loadTrash,
            icon: const Icon(Icons.refresh, size: 20),
          ),
        ],
      ),
      body: notes.trashLoading
          ? const Center(child: CircularProgressIndicator())
          : notes.trashError != null
          ? Center(child: Text(notes.trashError!))
          : items.isEmpty
          ? Center(
              child: Text(
                'Корзина пуста',
                style: TextStyle(color: colors.onSurfaceVariant),
              ),
            )
          : Column(
              children: [
                CheckboxListTile(
                  dense: true,
                  controlAffinity: ListTileControlAffinity.leading,
                  title: Text(
                    _selected.isEmpty
                        ? 'Выбрать все'
                        : 'Выбрано: ${_selected.length}',
                  ),
                  value: _selected.length == items.length,
                  onChanged: busy
                      ? null
                      : (value) => setState(() {
                          if (value == true) {
                            _selected.addAll(notes.trash.keys);
                          } else {
                            _selected.clear();
                          }
                        }),
                ),
                const Divider(height: 1),
                Expanded(
                  child: ListView.builder(
                    itemCount: items.length,
                    itemBuilder: (_, i) {
                      final ref = items[i].key;
                      final item = items[i].value;
                      final String? type = item['file_type'];
                      return CheckboxListTile(
                        value: _selected.contains(ref),
                        dense: true,
                        controlAffinity: ListTileControlAffinity.leading,
                        contentPadding: const EdgeInsets.only(
                          left: 16,
                          right: 12,
                        ),
                        title: Text(
                          item['filename'] ?? item['name'],
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                        subtitle: Text(
                          '${formatDateTime(item['deleted_at'])}\n${item['parent_name'] ?? 'Корень'}',
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                        secondary: Icon(
                          ref.folder
                              ? Icons.folder_outlined
                              : type != null
                              ? fileIcon(type)
                              : Icons.description_outlined,
                          size: 20,
                        ),
                        onChanged: busy
                            ? null
                            : (checked) => setState(() {
                                if (checked == true) {
                                  _selected.add(ref);
                                } else {
                                  _selected.remove(ref);
                                }
                              }),
                      );
                    },
                  ),
                ),
                const Divider(height: 1),
                if (_selected.isNotEmpty)
                  TextButton.icon(
                    onPressed: busy
                        ? null
                        : () => _apply(NoteOperation.restore),
                    icon: const Icon(Icons.restore_from_trash_outlined),
                    label: const Text('Восстановить'),
                  ),
                TextButton.icon(
                  style: TextButton.styleFrom(foregroundColor: colors.error),
                  onPressed: busy ? null : () => _apply(NoteOperation.purge),
                  icon: const Icon(Icons.delete_forever_outlined),
                  label: Text(
                    _selected.isEmpty ? 'Очистить корзину' : 'Удалить навсегда',
                  ),
                ),
              ],
            ),
    );
  }
}
