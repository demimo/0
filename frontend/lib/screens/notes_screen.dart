import 'dart:convert';

import 'package:material_ui/material_ui.dart';

import '../note_tree.dart';
import '../notes.dart';
import 'file_view.dart';
import 'note_dialogs.dart';

class NoteEditor extends StatelessWidget {
  const NoteEditor({
    super.key,
    required this.notes,
    required this.focus,
    required this.onNew,
    required this.onFind,
    required this.onShowFiles,
    required this.onShowList,
  });

  final Notes notes;
  final FocusNode focus;
  final VoidCallback onNew;
  final VoidCallback onFind;
  final VoidCallback onShowFiles;
  final VoidCallback onShowList;

  Future<void> _rename(BuildContext context) async {
    final result = await noteNameDialog(
      context,
      notes.isFile ? 'Переименовать файл' : 'Переименовать заметку',
      initial: notes.title,
    );
    if (result != null && context.mounted && result != notes.title) {
      notes.rename(result);
    }
  }

  Future<void> _delete(BuildContext context) async {
    if (!await confirmNoteDelete(context, name: notes.title) ||
        !context.mounted) {
      return;
    }
    try {
      await notes.close(delete: true);
    } catch (_) {
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Не удалось переместить в корзину')),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([notes, notes.tree]),
      builder: (context, _) {
        if (!notes.isOpen) {
          if (notes.opening) {
            return const Center(child: CircularProgressIndicator());
          }
          return Column(
            children: [
              if (notes.tabs.isNotEmpty) _Tabs(notes: notes),
              Expanded(
                child: _EmptyDesktop(
                  onNew: onNew,
                  onShowList: onShowFiles,
                  notes: notes,
                ),
              ),
            ],
          );
        }
        return Column(
          children: [
            if (notes.tabs.length > 1) _Tabs(notes: notes),
            SizedBox(
              height: 58,
              child: LayoutBuilder(
                builder: (context, bounds) => Row(
                  children: [
                    const SizedBox(width: 6),
                    IconButton(
                      tooltip: 'Файлы (Alt+1)',
                      onPressed: onShowList,
                      icon: const Icon(Icons.view_sidebar_outlined, size: 20),
                    ),
                    const VerticalDivider(indent: 16, endIndent: 16),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          if (notes.id != null)
                            InkWell(
                              onTap: () {
                                notes.tree.reveal(noteRef(notes.id!));
                                onShowFiles();
                              },
                              child: Text(
                                notes.tree.folderPath(
                                  notes.tree.parent(noteRef(notes.id!)),
                                ),
                                overflow: TextOverflow.ellipsis,
                                maxLines: 1,
                                style: Theme.of(context).textTheme.bodySmall
                                    ?.copyWith(
                                      color: Theme.of(context)
                                          .colorScheme
                                          .onSurfaceVariant,
                                    ),
                              ),
                            ),
                          Tooltip(
                            message: 'Переименовать',
                            child: InkWell(
                              onTap: notes.id == null || notes.opening
                                  ? null
                                  : () => _rename(context),
                              borderRadius: BorderRadius.circular(6),
                              child: Padding(
                                padding: const EdgeInsets.symmetric(
                                  vertical: 2,
                                ),
                                child: Text(
                                  notes.filename,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: const TextStyle(
                                    fontWeight: FontWeight.w600,
                                  ),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                    if (bounds.maxWidth >= 390)
                      IconButton(
                        tooltip: 'Найти файл (Ctrl+P)',
                        onPressed: notes.opening ? null : onFind,
                        icon: const Icon(Icons.search, size: 20),
                      ),
                    if (bounds.maxWidth >= 330)
                      IconButton(
                        tooltip: 'Новая заметка (Alt+N)',
                        onPressed: notes.opening ? null : onNew,
                        icon: const Icon(Icons.add, size: 21),
                      ),
                    IconButton(
                      tooltip: 'Переместить в корзину',
                      onPressed: notes.id == null || notes.opening
                          ? null
                          : () => _delete(context),
                      icon: const Icon(Icons.delete_outline, size: 20),
                    ),
                    IconButton(
                      tooltip: 'Закрыть файл',
                      onPressed: notes.opening ? null : notes.close,
                      icon: const Icon(Icons.close, size: 20),
                    ),
                    const SizedBox(width: 6),
                  ],
                ),
              ),
            ),
            const Divider(height: 1),
            Expanded(
              child: _Document(
                key: ValueKey(notes.documentVersion),
                notes: notes,
                focus: focus,
              ),
            ),
          ],
        );
      },
    );
  }
}

class _Tabs extends StatefulWidget {
  const _Tabs({required this.notes});
  final Notes notes;

  @override
  State<_Tabs> createState() => _TabsState();
}

class _TabsState extends State<_Tabs> {
  final _active = GlobalKey();
  int? _last;

  @override
  Widget build(BuildContext context) {
    final notes = widget.notes;
    final colors = Theme.of(context).colorScheme;
    if (_last != notes.id) {
      _last = notes.id;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        final tab = _active.currentContext;
        if (tab != null) Scrollable.ensureVisible(tab, alignment: .5);
      });
    }
    return Container(
      color: colors.surfaceContainerLow,
      height: 40,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: Row(
          children: [
            for (final tab in notes.tabs)
              Builder(
                builder: (context) {
                  final active = notes.id == tab;
                  final item = notes.tree.items[tab];
                  final String name =
                      item?['filename'] ??
                      (item?['file_type'] != null
                          ? notes.tree.filename(tab)
                          : '${notes.tree.filename(tab)}.txt');
                  return Material(
                    key: active ? _active : ValueKey(tab),
                    color: active ? colors.surface : colors.surfaceContainerLow,
                    child: InkWell(
                      onTap: notes.opening ? null : () => notes.switchTab(tab),
                      child: Container(
                        constraints: const BoxConstraints(maxWidth: 200),
                        padding: const EdgeInsets.only(left: 10),
                        decoration: BoxDecoration(
                          border: Border(
                            top: BorderSide(
                              color: active
                                  ? colors.primary
                                  : Colors.transparent,
                              width: 2,
                            ),
                            right: BorderSide(color: colors.outlineVariant),
                          ),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(
                              fileIcon(item?['file_type'] ?? 'text/plain'),
                              size: 16,
                              color: active
                                  ? colors.primary
                                  : colors.onSurfaceVariant,
                            ),
                            const SizedBox(width: 6),
                            Flexible(
                              child: Tooltip(
                                message:
                                    '${notes.tree.folderPath(item?['folder_id'])} / $name',
                                child: Text(
                                  name,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    fontSize: 13,
                                    color: active
                                        ? colors.primary
                                        : colors.onSurfaceVariant,
                                  ),
                                ),
                              ),
                            ),
                            IconButton(
                              tooltip: 'Закрыть $name',
                              constraints: const BoxConstraints.tightFor(
                                width: 32,
                                height: 32,
                              ),
                              padding: EdgeInsets.zero,
                              onPressed: notes.opening
                                  ? null
                                  : () => notes.closeTab(tab),
                              icon: Icon(
                                active && notes.pending
                                    ? Icons.circle
                                    : Icons.close,
                                size: active && notes.pending ? 8 : 15,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  );
                },
              ),
          ],
        ),
      ),
    );
  }
}

// Каждому открытому документу принадлежит собственная история ввода.
class _Document extends StatefulWidget {
  const _Document({super.key, required this.notes, required this.focus});
  final Notes notes;
  final FocusNode focus;

  @override
  State<_Document> createState() => _DocumentState();
}

class _DocumentState extends State<_Document> {
  final _undo = UndoHistoryController();

  @override
  void dispose() {
    _undo.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final notes = widget.notes;
    final colors = Theme.of(context).colorScheme;
    return Column(
      children: [
        if (notes.isFile)
          Expanded(
            child: FileView(
              key: ValueKey(notes.id),
              api: notes.api,
              id: notes.id!,
              name: notes.title,
              type: notes.fileType!,
              size: notes.tree.items[notes.id]!['file_size'],
            ),
          )
        else
          Expanded(
            child: TextField(
              undoController: _undo,
              key: const ValueKey('note-editor'),
              focusNode: widget.focus,
              controller: notes.text,
              readOnly: notes.opening,
              onChanged: (_) => notes.changed(),
              expands: true,
              maxLines: null,
              textAlignVertical: TextAlignVertical.top,
              keyboardType: TextInputType.multiline,
              style: const TextStyle(
                fontFamily: 'monospace',
                fontSize: 15,
                height: 1.55,
              ),
              decoration:
                  const InputDecoration.collapsed(hintText: 'Начните писать…')
                      .copyWith(
                        filled: false,
                        enabledBorder: InputBorder.none,
                        focusedBorder: InputBorder.none,
                        contentPadding: const EdgeInsets.all(22),
                      ),
            ),
          ),
        if (!notes.isFile || notes.saveError != null || notes.pending) ...[
          const Divider(height: 1),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 4),
            child: Row(
              children: [
                Icon(
                  notes.saveError != null
                      ? Icons.cloud_off_outlined
                      : notes.pending
                      ? Icons.cloud_upload_outlined
                      : Icons.cloud_done_outlined,
                  size: 16,
                  color: notes.saveError != null
                      ? colors.error
                      : colors.onSurfaceVariant,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    notes.saveError ??
                        (notes.pending ? 'Сохранение…' : 'Сохранено'),
                    style: TextStyle(
                      fontSize: 12,
                      color: notes.saveError != null
                          ? colors.error
                          : colors.onSurfaceVariant,
                    ),
                  ),
                ),
                if (!notes.isFile &&
                    MediaQuery.sizeOf(context).width > 800 &&
                    notes.saveError == null)
                  ValueListenableBuilder(
                    valueListenable: notes.text,
                    builder: (_, value, _) {
                      final end = value.selection.extentOffset;
                      if (end < 0) return const SizedBox.shrink();
                      final before = value.text.substring(0, end);
                      final line = '\n'.allMatches(before).length + 1;
                      final column =
                          before
                              .substring(before.lastIndexOf('\n') + 1)
                              .characters
                              .length +
                          1;
                      return Text(
                        'Стр $line, стлб $column   ·   UTF-8',
                        style: TextStyle(
                          fontSize: 12,
                          color: colors.onSurfaceVariant,
                        ),
                      );
                    },
                  ),
                if (!notes.isFile)
                  IconButton(
                    tooltip: 'Скачать текстовый файл',
                    onPressed: notes.opening || notes.id == null
                        ? null
                        : () async {
                            final id = notes.id!;
                            final saved = await notes.save();
                            if (!context.mounted || notes.id != id) {
                              return;
                            }
                            await saveFile(
                              context,
                              notes.api,
                              id,
                              notes.filename,
                              'text/plain',
                              bytes: saved
                                  ? null
                                  : utf8.encode(notes.text.text),
                            );
                          },
                    icon: const Icon(Icons.download_outlined, size: 18),
                  ),
                if (!notes.isFile)
                  ValueListenableBuilder(
                    valueListenable: _undo,
                    builder: (_, value, _) => IconButton(
                      tooltip: 'Отменить ввод (Ctrl+Z)',
                      onPressed: value.canUndo && !notes.opening
                          ? _undo.undo
                          : null,
                      icon: const Icon(Icons.undo, size: 18),
                    ),
                  ),
                if (notes.conflict)
                  TextButton(
                    onPressed: notes.opening ? null : notes.saveCopy,
                    child: const Text('Сохранить копию'),
                  )
                else if (notes.saveError != null)
                  TextButton(
                    onPressed: notes.save,
                    child: const Text('Повторить'),
                  )
                else
                  IconButton(
                    tooltip: 'Сохранить (Ctrl+S)',
                    onPressed: notes.save,
                    constraints: const BoxConstraints.tightFor(
                      width: 32,
                      height: 30,
                    ),
                    padding: EdgeInsets.zero,
                    icon: const Icon(Icons.save_outlined, size: 17),
                  ),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

class _EmptyDesktop extends StatelessWidget {
  const _EmptyDesktop({
    required this.onNew,
    required this.onShowList,
    required this.notes,
  });
  final Notes notes;
  final VoidCallback onNew;
  final VoidCallback onShowList;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;
    return Stack(
      key: const ValueKey('empty-desktop'),
      children: [
        Positioned.fill(
          child: GestureDetector(
            behavior: HitTestBehavior.opaque,
            onDoubleTap: onNew,
          ),
        ),
        Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(20),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                SizedBox(
                  width: 100,
                  height: 92,
                  child: Stack(
                    alignment: Alignment.center,
                    children: [
                      Transform.rotate(
                        angle: -.21,
                        child: Container(
                          width: 62,
                          height: 72,
                          decoration: BoxDecoration(
                            color: colors.primaryContainer,
                            borderRadius: BorderRadius.circular(12),
                          ),
                        ),
                      ),
                      Transform.translate(
                        offset: const Offset(8, 1),
                        child: Transform.rotate(
                          angle: .12,
                          child: Container(
                            width: 60,
                            height: 72,
                            decoration: BoxDecoration(
                              color: colors.surface,
                              border: Border.all(
                                color: colors.primary,
                                width: 2,
                              ),
                              borderRadius: BorderRadius.circular(12),
                            ),
                            child: Icon(
                              Icons.folder_outlined,
                              size: 43,
                              color: colors.primary,
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 18),
                Text(
                  'Рабочий стол',
                  style: theme.textTheme.headlineSmall?.copyWith(
                    fontWeight: FontWeight.w600,
                    letterSpacing: -.5,
                  ),
                ),
                const SizedBox(height: 8),
                Text(
                  'Дважды нажмите на пустое место,\nчтобы создать заметку',
                  textAlign: TextAlign.center,
                  style: TextStyle(color: colors.onSurfaceVariant, height: 1.5),
                ),
                const SizedBox(height: 24),
                FilledButton.icon(
                  onPressed: onNew,
                  icon: const Icon(Icons.add, size: 19),
                  label: const Text('Новая заметка'),
                ),
                const SizedBox(height: 10),
                OutlinedButton.icon(
                  onPressed: notes.opening
                      ? null
                      : () => pickFiles(
                          context,
                          notes,
                          notes.tree.currentFolder,
                          onPicked: onShowList,
                        ),
                  icon: const Icon(Icons.upload_file_outlined, size: 19),
                  label: const Text('Загрузить файлы'),
                ),
                const SizedBox(height: 6),
                TextButton(
                  onPressed: onShowList,
                  child: const Text('Мои файлы'),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
