import 'dart:async';

import 'package:flutter/foundation.dart'
    show kIsWeb, defaultTargetPlatform, TargetPlatform;
import 'package:flutter/gestures.dart' show PointerDeviceKind, kPrimaryButton;
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../dates.dart';
import '../file_type.dart';
import '../note_tree.dart';
import '../notes.dart';
import 'file_view.dart';
import 'note_dialogs.dart';
import 'selectable_note_list.dart';
import 'trash_list.dart';

enum _Action {
  open('Открыть', Icons.open_in_new, 'Enter'),
  newNote('Новая заметка', Icons.note_add_outlined, 'Alt+N'),
  newFolder('Новая папка', Icons.create_new_folder_outlined),
  upload('Загрузить файлы', Icons.upload_file_outlined),
  download('Скачать', Icons.download_outlined),
  cut('Вырезать', Icons.content_cut, 'Ctrl+X'),
  copy('Копировать', Icons.content_copy, 'Ctrl+C'),
  paste('Вставить', Icons.content_paste, 'Ctrl+V'),
  move('Переместить в…', Icons.drive_file_move_outlined),
  rename('Переименовать', Icons.edit_outlined, 'F2'),
  delete('Удалить', Icons.delete_outline, 'Del');

  const _Action(this.label, this.icon, [this.shortcut]);
  final String label;
  final IconData icon;
  final String? shortcut;
}

class NotesList extends StatefulWidget {
  const NotesList({
    super.key,
    required this.notes,
    required this.onOpen,
    this.onFind,
  });
  final Notes notes;
  final VoidCallback? onFind;
  final void Function([int? id, int? folderId]) onOpen;

  @override
  State<NotesList> createState() => _NotesListState();
}

class _NotesListState extends State<NotesList> {
  final _focus = FocusNode();
  NoteDragScroller? _scroller;
  NoteRef? _reveal;
  Timer? _hover;
  bool _browserMenuDisabled = false;

  Notes get notes => widget.notes;
  NoteTree get tree => notes.tree;

  void _browserMenu(bool disabled) {
    if (!kIsWeb || disabled == _browserMenuDisabled) return;
    _browserMenuDisabled = disabled;
    if (disabled) {
      BrowserContextMenu.disableContextMenu();
    } else {
      BrowserContextMenu.enableContextMenu();
    }
  }

  @override
  void dispose() {
    _browserMenu(false);
    _endDrag();
    _focus.dispose();
    super.dispose();
  }

  void _tap(NoteRef? ref) {
    if (notes.opening) return;
    _focus.requestFocus();
    final keys = HardwareKeyboard.instance;
    final toggle = keys.isControlPressed || keys.isMetaPressed;
    final range = keys.isShiftPressed;
    tree.select(ref, toggle: toggle, range: range);
    if (ref == null || toggle || range) return;
    if (ref.folder) {
      tree.toggleFolder(ref.id);
    } else {
      widget.onOpen(ref.id);
    }
  }

  Future<void> _run(
    _Action action, {
    int? destination,
    Set<NoteRef>? dragged,
  }) async {
    if (notes.opening || notes.showingTrash) return;
    _focus.requestFocus();
    final refs = dragged ?? tree.selected.toSet();
    final one = refs.singleOrNull;
    final target = dragged != null ? destination : tree.currentFolder;
    try {
      switch (action) {
        case _Action.open:
          if (one != null) _tap(one);
        case _Action.newNote:
          widget.onOpen(null, target);
        case _Action.newFolder:
          final name = await noteNameDialog(context, 'Новая папка');
          if (mounted && name != null) await notes.createFolder(name, target);
        case _Action.upload:
          await pickFiles(context, notes, target);
        case _Action.download:
          if (one == null) return;
          if (notes.id == one.id && !await notes.save()) return;
          if (!mounted) return;
          final item = tree.items[one.id]!;
          await saveFile(
            context,
            notes.api,
            one.id,
            tree.filename(one.id),
            item['file_type'] ?? 'text/plain',
          );
        case _Action.rename:
          if (one == null) return;
          final initial = tree.name(one);
          final name = await noteNameDialog(
            context,
            one.folder
                ? 'Переименовать папку'
                : tree.items[one.id]?['editable'] != true &&
                      tree.items[one.id]?['file_type'] != null
                ? 'Переименовать файл'
                : 'Переименовать заметку',
            initial: initial,
          );
          if (!mounted || name == null || name == initial) return;
          await notes.renameEntry(one, name);
        case _Action.delete:
          if (refs.isEmpty) return;
          final ok = await confirmNoteDelete(
            context,
            name: one == null ? null : tree.name(one),
            folders: refs.any((r) => r.folder),
            count: refs.length,
          );
          if (mounted && ok) await notes.apply(NoteOperation.delete, refs);
        case _Action.move:
          if (refs.isEmpty) return;
          if (dragged != null) {
            await notes.apply(NoteOperation.move, refs, destination);
          } else {
            final to = await moveNotesDialog(context, tree, refs);
            if (!mounted || to == null) return;
            await notes.apply(NoteOperation.move, refs, to == 0 ? null : to);
          }
        case _Action.cut:
        case _Action.copy:
          if (refs.isNotEmpty) tree.putClipboard(cut: action == _Action.cut);
        case _Action.paste:
          if (!tree.canPaste(target)) return;
          await notes.apply(
            tree.cut ? NoteOperation.move : NoteOperation.copy,
            tree.clipboard.toSet(),
            target,
          );
      }
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            e is ApiException ? e.message : 'Не удалось выполнить действие',
          ),
        ),
      );
    }
  }

  void _navigate(LogicalKeyboardKey key, bool range) {
    final visible = tree
        .rows()
        .map((row) => row.ref)
        .whereType<NoteRef>()
        .toList();
    if (visible.isEmpty) return;
    final current = tree.selected.lastOrNull;
    final index = current == null ? -1 : visible.indexOf(current);
    NoteRef next;
    if (index < 0) {
      next = visible.first;
    } else if (key == LogicalKeyboardKey.arrowLeft) {
      if (current!.folder && tree.expanded.contains(current.id)) {
        tree.toggleFolder(current.id);
        return;
      }
      final parent = tree.parent(current);
      if (parent == null) return;
      next = folderRef(parent);
    } else if (key == LogicalKeyboardKey.arrowRight) {
      if (!current!.folder) return;
      if (!tree.expanded.contains(current.id)) {
        tree.toggleFolder(current.id);
        return;
      }
      if (index + 1 == visible.length ||
          tree.parent(visible[index + 1]) != current.id) {
        return;
      }
      next = visible[index + 1];
    } else {
      final delta = key == LogicalKeyboardKey.arrowUp ? -1 : 1;
      next = visible[(index + delta).clamp(0, visible.length - 1)];
    }
    _reveal = next;
    tree.select(next, range: range);
  }

  KeyEventResult _key(FocusNode _, KeyEvent event) {
    if (tree.selecting && event is KeyDownEvent) {
      if (event.logicalKey == LogicalKeyboardKey.escape) tree.cancelSelection();
      return KeyEventResult.handled;
    }
    if (event is KeyUpEvent || HardwareKeyboard.instance.isAltPressed) {
      return KeyEventResult.ignored;
    }
    final key = event.logicalKey;
    final keys = HardwareKeyboard.instance;
    final ctrl = keys.isControlPressed || keys.isMetaPressed;
    if (ctrl &&
        !keys.isShiftPressed &&
        (key == LogicalKeyboardKey.keyZ ||
            event.physicalKey == PhysicalKeyboardKey.keyZ)) {
      if (event is KeyDownEvent) notes.undo();
      return KeyEventResult.handled;
    }
    if (notes.showingTrash) return KeyEventResult.ignored;
    if (!ctrl &&
        const [
          LogicalKeyboardKey.arrowUp,
          LogicalKeyboardKey.arrowDown,
          LogicalKeyboardKey.arrowLeft,
          LogicalKeyboardKey.arrowRight,
        ].contains(key)) {
      _navigate(key, keys.isShiftPressed);
      return KeyEventResult.handled;
    }
    if (event is! KeyDownEvent) return KeyEventResult.ignored;
    if (ctrl && key == LogicalKeyboardKey.keyA) {
      tree.selectAll();
      return KeyEventResult.handled;
    }
    final action = ctrl
        ? switch (key) {
            LogicalKeyboardKey.keyC => _Action.copy,
            LogicalKeyboardKey.keyX => _Action.cut,
            LogicalKeyboardKey.keyV => _Action.paste,
            _ => null,
          }
        : switch (key) {
            LogicalKeyboardKey.enter => _Action.open,
            LogicalKeyboardKey.f2 => _Action.rename,
            LogicalKeyboardKey.delete => _Action.delete,
            _ => null,
          };
    if (action == null) return KeyEventResult.ignored;
    _run(action);
    return KeyEventResult.handled;
  }

  Future<void> _menu(Offset position, NoteRef? ref) async {
    _focus.requestFocus();
    if (ref == null || !tree.selected.contains(ref)) tree.select(ref);
    final single = tree.selected.length == 1;
    final colors = Theme.of(context).colorScheme;
    final overlay =
        Overlay.of(context).context.findRenderObject()! as RenderBox;
    PopupMenuItem<_Action> item(_Action action, {bool enabled = true}) {
      final color = action == _Action.delete ? colors.error : null;
      return PopupMenuItem(
        value: action,
        enabled: enabled,
        height: 38,
        child: Row(
          children: [
            Icon(action.icon, size: 18, color: color),
            const SizedBox(width: 12),
            Expanded(
              child: Text(
                action.label,
                style: TextStyle(color: color, fontSize: 14),
              ),
            ),
            if (action.shortcut != null)
              Text(
                action.shortcut!,
                style: TextStyle(fontSize: 12, color: colors.onSurfaceVariant),
              ),
          ],
        ),
      );
    }

    final action = await showMenu<_Action>(
      context: context,
      position: RelativeRect.fromSize(
        overlay.globalToLocal(position) & Size.zero,
        overlay.size,
      ),
      constraints: const BoxConstraints.tightFor(width: 250),
      items: [
        if (ref != null && single && !ref.folder) ...[
          item(_Action.open),
          item(_Action.download),
        ],
        if (ref == null || single && ref.folder) ...[
          item(_Action.newNote),
          item(_Action.newFolder),
          item(_Action.upload),
        ],
        if (ref != null) ...[
          if (single) const PopupMenuDivider(),
          item(_Action.cut),
          item(_Action.copy),
        ],
        if (ref == null || single)
          item(_Action.paste, enabled: tree.canPaste(tree.currentFolder)),
        if (ref != null) ...[
          item(_Action.move),
          const PopupMenuDivider(),
          if (single) item(_Action.rename),
          item(_Action.delete),
        ],
      ],
    );
    if (mounted && action != null) await _run(action);
  }

  Widget _interactive(NoteRef? ref, Widget child) {
    return GestureDetector(
      // Долгое нажатие мышью не должно открывать меню вместо выделения.
      supportedDevices: const {
        PointerDeviceKind.touch,
        PointerDeviceKind.stylus,
      },
      behavior: HitTestBehavior.opaque,
      onLongPressStart: (d) => _menu(d.globalPosition, ref),
      child: InkWell(
        mouseCursor: tree.selected.contains(ref) && !notes.opening
            ? SystemMouseCursors.grab
            : null,
        onTap: () => _tap(ref),
        onSecondaryTapUp: (d) => _menu(d.globalPosition, ref),
        child: child,
      ),
    );
  }

  Widget _dropTarget(int? folder, Widget child) {
    final color = Theme.of(context).colorScheme.primary;
    return DragTarget<Set<NoteRef>>(
      onWillAcceptWithDetails: (d) {
        if (!tree.canMove(d.data, folder)) return false;
        if (folder != null && !tree.expanded.contains(folder)) {
          _hover?.cancel();
          _hover = Timer(const Duration(milliseconds: 650), () {
            if (mounted && !tree.expanded.contains(folder)) {
              tree.toggleFolder(folder);
            }
          });
        }
        return true;
      },
      onLeave: (_) => _hover?.cancel(),
      onAcceptWithDetails: (d) {
        _hover?.cancel();
        _run(_Action.move, dragged: d.data, destination: folder);
      },
      builder: (_, candidates, _) => DecoratedBox(
        position: DecorationPosition.foreground,
        decoration: candidates.isEmpty
            ? const BoxDecoration()
            : BoxDecoration(
                color: color.withValues(alpha: .08),
                border: Border.all(color: color, width: 1.5),
                borderRadius: BorderRadius.circular(7),
              ),
        child: child,
      ),
    );
  }

  void _endDrag() {
    _hover?.cancel();
    _scroller?.stop();
    _scroller = null;
  }

  Widget _draggable(BuildContext rowContext, NoteRef ref, Widget child) {
    // На телефоне оставляем вертикальную прокрутку и меню по удержанию.
    if (defaultTargetPlatform == TargetPlatform.android ||
        defaultTargetPlatform == TargetPlatform.iOS) {
      return child;
    }
    final refs = tree.selected.contains(ref) ? tree.selected.toSet() : {ref};
    final colors = Theme.of(context).colorScheme;
    return Draggable<Set<NoteRef>>(
      data: refs,
      hitTestBehavior: HitTestBehavior.opaque,
      maxSimultaneousDrags: notes.opening ? 0 : 1,
      allowedButtonsFilter: (buttons) {
        final keys = HardwareKeyboard.instance;
        // С модификатором можно изменить выделение рамкой с любой строки.
        return buttons == kPrimaryButton &&
            !keys.isControlPressed &&
            !keys.isMetaPressed &&
            !keys.isShiftPressed;
      },
      dragAnchorStrategy: pointerDragAnchorStrategy,
      onDragStarted: () {
        _focus.requestFocus();
        _scroller = NoteDragScroller(Scrollable.of(rowContext));
        if (!tree.selected.contains(ref)) tree.select(ref);
      },
      onDragEnd: (_) => _endDrag(),
      feedback: FractionalTranslation(
        translation: const Offset(.05, .3),
        child: Material(
          color: colors.primaryContainer,
          elevation: 5,
          borderRadius: BorderRadius.circular(8),
          child: Container(
            constraints: const BoxConstraints(maxWidth: 220),
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            child: Text(
              refs.length > 1 ? 'Выбрано: ${refs.length}' : tree.name(ref),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(color: colors.onPrimaryContainer),
            ),
          ),
        ),
      ),
      child: child,
    );
  }

  Widget _entry(BuildContext rowContext, NoteRef ref, int depth) {
    if (_reveal == ref) {
      _reveal = null;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!rowContext.mounted) return;
        Scrollable.ensureVisible(
          rowContext,
          alignmentPolicy: ScrollPositionAlignmentPolicy.keepVisibleAtEnd,
        );
        Scrollable.ensureVisible(
          rowContext,
          alignmentPolicy: ScrollPositionAlignmentPolicy.keepVisibleAtStart,
        );
      });
    }
    final colors = Theme.of(context).colorScheme;
    final selected = tree.selected.contains(ref);
    final open = ref.folder
        ? tree.expanded.contains(ref.id)
        : notes.id == ref.id;
    final color = selected
        ? colors.onPrimaryContainer
        : open
        ? colors.primary
        : colors.onSurface;
    final item = ref.folder ? null : tree.items[ref.id]!;
    final String? fileType = item?['file_type'];
    final preview = (item?['preview'] as String? ?? '').trim().replaceAll(
      RegExp(r'\s+'),
      ' ',
    );
    final label = Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          SizedBox(
            width: 20,
            child: ref.folder
                ? Icon(
                    open ? Icons.expand_more : Icons.chevron_right,
                    size: 18,
                    color: color,
                  )
                : open
                ? Icon(Icons.circle, size: 6, color: colors.primary)
                : null,
          ),
          Icon(
            ref.folder
                ? (open ? Icons.folder_open_outlined : Icons.folder_outlined)
                : fileType != null
                ? fileIcon(fileType)
                : Icons.description_outlined,
            size: 19,
            color: ref.folder ? colors.primary : color,
          ),
          const SizedBox(width: 8),
          Flexible(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  ref.folder ? tree.name(ref) : tree.filename(ref.id),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: color,
                    fontWeight: open || ref.folder
                        ? FontWeight.w600
                        : FontWeight.w500,
                    fontSize: 14,
                  ),
                ),
                if (item != null)
                  Text(
                    fileType != null && item['editable'] != true
                        ? fileSizeText(item['file_size'])
                        : preview.isEmpty
                        ? 'Без текста'
                        : preview,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: colors.onSurfaceVariant,
                      fontSize: 12,
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
    // Выделение можно захватить за любую часть строки. Для остальных
    // элементов оставляем место рядом с названием для начала рамки.
    final tile = Material(
      color: selected ? colors.primaryContainer : Colors.transparent,
      borderRadius: BorderRadius.circular(6),
      clipBehavior: Clip.antiAlias,
      child: _interactive(
        ref,
        Padding(
          padding: EdgeInsets.only(
            left: 4 + depth.clamp(0, 7) * 13.0,
            right: 8,
          ),
          child: Row(
            children: [
              Expanded(
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: selected ? label : _draggable(rowContext, ref, label),
                ),
              ),
              if (item != null && depth < 5) ...[
                const SizedBox(width: 6),
                Text(
                  formatMessageTime(item['updated_at'], inChatList: true),
                  style: TextStyle(
                    color: colors.onSurfaceVariant,
                    fontSize: 11,
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
    final child = selected ? _draggable(rowContext, ref, tile) : tile;
    return Semantics(
      key: ValueKey(ref),
      selected: selected,
      expanded: ref.folder ? open : null,
      child: Opacity(
        opacity: tree.cut && tree.clipboard.contains(ref) ? .5 : 1,
        child: ref.folder ? _dropTarget(ref.id, child) : child,
      ),
    );
  }

  Widget _error(String message, VoidCallback retry) => ListTile(
    title: Text(
      message,
      style: TextStyle(
        color: Theme.of(context).colorScheme.error,
        fontSize: 13,
      ),
    ),
    trailing: IconButton(
      tooltip: 'Повторить',
      icon: const Icon(Icons.refresh),
      onPressed: retry,
    ),
  );

  Widget _more(int? parent) {
    final page = tree.pages[parent];
    if (page?.error != null) {
      return _error(page!.error!, () => tree.loadMore(parent));
    }
    if (page?.loading == true) return const LinearProgressIndicator();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && (parent == null || tree.expanded.contains(parent))) {
        tree.loadMore(parent);
      }
    });
    return const SizedBox.shrink();
  }

  Widget _root() {
    final colors = Theme.of(context).colorScheme;
    final row = Row(
      children: [
        const SizedBox(width: 6),
        Icon(Icons.home_outlined, size: 17, color: colors.onSurfaceVariant),
        const SizedBox(width: 6),
        Text(
          'Корень',
          style: TextStyle(fontSize: 13, color: colors.onSurfaceVariant),
        ),
        Expanded(
          child: tree.selected.length > 1
              ? Text(
                  'Выбрано: ${tree.selected.length}',
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  textAlign: TextAlign.end,
                  style: TextStyle(fontSize: 12, color: colors.primary),
                )
              : const SizedBox.shrink(),
        ),
        if (widget.onFind != null)
          IconButton(
            onPressed: notes.opening ? null : widget.onFind,
            icon: const Icon(Icons.search, size: 19),
            tooltip: 'Быстрый поиск (Ctrl+P)',
          ),
        IconButton(
          onPressed: tree.expanded.isEmpty ? null : tree.collapseAll,
          icon: const Icon(Icons.unfold_less, size: 17),
          tooltip: 'Свернуть все папки',
        ),
      ],
    );
    return _dropTarget(
      null,
      _interactive(null, SizedBox(height: 38, child: row)),
    );
  }

  Widget _list() {
    final rows = tree.rows();
    final empty = Align(
      alignment: Alignment.topLeft,
      child: rows.isEmpty && tree.folderError == null
          ? Padding(
              padding: const EdgeInsets.all(10),
              child: Text(
                'Здесь появятся ваши файлы',
                style: TextStyle(
                  color: Theme.of(context).colorScheme.onSurfaceVariant,
                ),
              ),
            )
          : null,
    );
    // Исходная строка может уйти за границы списка во время автопрокрутки.
    return Listener(
      onPointerMove: (e) => _scroller?.update(e.position),
      onPointerUp: (_) => _endDrag(),
      onPointerCancel: (_) => _endDrag(),
      child: SelectableNoteList(
        tree: tree,
        rows: rows,
        onStart: _focus.requestFocus,
        rowBuilder: (ctx, row) => row.ref == null
            ? _more(row.parent)
            : _entry(ctx, row.ref!, row.depth),
        footer: _dropTarget(null, _interactive(null, empty)),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return MouseRegion(
      onEnter: (_) => _browserMenu(true),
      onExit: (_) => _browserMenu(false),
      child: Focus(
        focusNode: _focus,
        onKeyEvent: _key,
        child: ListenableBuilder(
          listenable: Listenable.merge([notes, tree]),
          builder: (context, _) => notes.showingTrash
              ? TrashList(notes: notes)
              : Scaffold(
                  appBar: AppBar(
                    title: const Text('Файлы'),
                    titleSpacing: 12,
                    actions: [
                      IconButton(
                        tooltip: 'Загрузить файлы',
                        onPressed: notes.opening
                            ? null
                            : () => _run(_Action.upload),
                        icon: const Icon(Icons.upload_file_outlined, size: 21),
                      ),
                      IconButton(
                        tooltip: 'Новая заметка (Alt+N)',
                        onPressed: notes.opening
                            ? null
                            : () => _run(_Action.newNote),
                        icon: const Icon(Icons.note_add_outlined, size: 21),
                      ),
                      IconButton(
                        tooltip: 'Новая папка',
                        onPressed: notes.opening
                            ? null
                            : () => _run(_Action.newFolder),
                        icon: const Icon(
                          Icons.create_new_folder_outlined,
                          size: 21,
                        ),
                      ),
                      const SizedBox(width: 6),
                    ],
                  ),
                  body: Padding(
                    padding: const EdgeInsets.fromLTRB(8, 4, 8, 0),
                    child: Column(
                      children: [
                        if (notes.uploading != null) ...[
                          const LinearProgressIndicator(),
                          Text(
                            'Загрузка: ${notes.uploading}',
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                        ],
                        _root(),
                        if (tree.folderError != null)
                          _error(tree.folderError!, tree.loadFolders),
                        Expanded(child: _list()),
                        const Divider(height: 1),
                        Row(
                          children: [
                            TextButton.icon(
                              onPressed: notes.opening
                                  ? null
                                  : () {
                                      _focus.requestFocus();
                                      notes.loadTrash();
                                    },
                              icon: const Icon(Icons.delete_outline, size: 20),
                              label: const Text('Корзина'),
                            ),
                            const Spacer(),
                            IconButton(
                              tooltip: 'Отменить действие (Ctrl+Z)',
                              onPressed: notes.canUndo && !notes.opening
                                  ? notes.undo
                                  : null,
                              icon: const Icon(Icons.undo, size: 20),
                            ),
                          ],
                        ),
                      ],
                    ),
                  ),
                ),
        ),
      ),
    );
  }
}
