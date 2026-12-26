import 'package:material_ui/material_ui.dart';

import '../dates.dart';
import '../notes.dart';

class NotesList extends StatelessWidget {
  const NotesList({super.key, required this.notes, required this.onOpen});
  final Notes notes;
  final void Function([int? id]) onOpen;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    return ListenableBuilder(
      listenable: notes,
      builder: (context, _) => Scaffold(
        appBar: AppBar(
          title: const Text('Заметки'),
          actions: [
            IconButton(
              tooltip: 'Новая заметка (Alt+N)',
              onPressed: onOpen,
              icon: const Icon(Icons.note_add_outlined, size: 21),
            ),
            const SizedBox(width: 6),
          ],
        ),
        body: ListView(
          padding: const EdgeInsets.all(8),
          children: [
            if (notes.listError != null)
              ListTile(
                title: Text(
                  notes.listError!,
                  style: TextStyle(color: colors.error),
                ),
                trailing: IconButton(
                  tooltip: 'Повторить',
                  onPressed: notes.loadMore,
                  icon: const Icon(Icons.refresh),
                ),
              ),
            if (notes.items.isEmpty &&
                !notes.loading &&
                notes.listError == null)
              Padding(
                padding: const EdgeInsets.fromLTRB(8, 12, 8, 0),
                child: Text(
                  'Здесь появятся ваши заметки',
                  style: TextStyle(color: colors.onSurfaceVariant),
                ),
              ),
            for (final note in notes.items)
              ListTile(
                key: ValueKey(note['id']),
                selected: note['id'] == notes.id,
                contentPadding: const EdgeInsets.symmetric(horizontal: 10),
                horizontalTitleGap: 10,
                leading: const Icon(Icons.description_outlined, size: 21),
                title: Text(
                  note['title'],
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    fontWeight: FontWeight.w500,
                    fontSize: 14,
                  ),
                ),
                subtitle: Text(
                  _preview(note['preview']),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                trailing: Text(
                  formatMessageTime(note['updated_at'], inChatList: true),
                  style: Theme.of(context).textTheme.labelSmall
                      ?.copyWith(color: colors.onSurfaceVariant),
                ),
                onTap: () => onOpen(note['id']),
              ),
            if (notes.loading)
              const LinearProgressIndicator()
            else if (notes.more && notes.listError == null)
              Builder(
                builder: (context) {
                  // ListView создаёт этот элемент при приближении к концу списка.
                  WidgetsBinding.instance.addPostFrameCallback((_) {
                    if (context.mounted) notes.loadMore();
                  });
                  return const SizedBox.shrink();
                },
              ),
          ],
        ),
      ),
    );
  }

  String _preview(String content) {
    final value = content.trim().replaceAll(RegExp(r'\s+'), ' ');
    return value.isEmpty ? 'Без текста' : value;
  }
}

class NoteEditor extends StatelessWidget {
  const NoteEditor({
    super.key,
    required this.notes,
    required this.focus,
    required this.onNew,
    required this.onShowList,
  });

  final Notes notes;
  final FocusNode focus;
  final VoidCallback onNew;
  final VoidCallback onShowList;

  Future<void> _rename(BuildContext context) async {
    var name = notes.title;
    final result = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Переименовать заметку'),
        content: TextFormField(
          initialValue: name,
          autofocus: true,
          maxLength: 120,
          onChanged: (value) => name = value,
          onFieldSubmitted: (value) => Navigator.pop(ctx, value.trim()),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('Отмена'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, name.trim()),
            child: const Text('Сохранить'),
          ),
        ],
      ),
    );
    if (result != null && result.isNotEmpty && result != notes.title) {
      notes.rename(result);
    }
  }

  Future<void> _delete(BuildContext context) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Удалить заметку?'),
        content: Text(
          '«${notes.title}» будет удалена без возможности восстановления.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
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
    try {
      await notes.close(delete: true);
    } catch (_) {
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Не удалось удалить заметку')),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    return ListenableBuilder(
      listenable: notes,
      builder: (context, _) {
        if (!notes.isOpen) {
          if (notes.opening) {
            return const Center(child: CircularProgressIndicator());
          }
          return _EmptyDesktop(onNew: onNew, onShowList: onShowList);
        }
        return Column(
          children: [
            SizedBox(
              height: 54,
              child: Row(
                children: [
                  const SizedBox(width: 6),
                  IconButton(
                    tooltip: 'Заметки (Alt+1)',
                    onPressed: onShowList,
                    icon: const Icon(Icons.view_sidebar_outlined, size: 20),
                  ),
                  const VerticalDivider(indent: 16, endIndent: 16),
                  Expanded(
                    child: Tooltip(
                      message: 'Переименовать',
                      child: InkWell(
                        onTap: notes.id == null ? null : () => _rename(context),
                        borderRadius: BorderRadius.circular(6),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(vertical: 8),
                          child: Text(
                            notes.title,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(fontWeight: FontWeight.w600),
                          ),
                        ),
                      ),
                    ),
                  ),
                  IconButton(
                    tooltip: 'Новая заметка (Alt+N)',
                    onPressed: onNew,
                    icon: const Icon(Icons.add, size: 21),
                  ),
                  IconButton(
                    tooltip: 'Удалить заметку',
                    onPressed: notes.id == null ? null : () => _delete(context),
                    icon: const Icon(Icons.delete_outline, size: 20),
                  ),
                  IconButton(
                    tooltip: 'Закрыть заметку',
                    onPressed: notes.close,
                    icon: const Icon(Icons.close, size: 20),
                  ),
                  const SizedBox(width: 6),
                ],
              ),
            ),
            const Divider(height: 1),
            Expanded(
              child: TextField(
                key: const ValueKey('note-editor'),
                focusNode: focus,
                controller: notes.text,
                readOnly: notes.opening,
                onChanged: (_) => notes.changed(),
                expands: true,
                maxLines: null,
                textAlignVertical: TextAlignVertical.top,
                keyboardType: TextInputType.multiline,
                style: const TextStyle(fontSize: 16, height: 1.65),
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
                  if (notes.saveError != null)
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
        );
      },
    );
  }
}

class _EmptyDesktop extends StatelessWidget {
  const _EmptyDesktop({required this.onNew, required this.onShowList});
  final VoidCallback onNew;
  final VoidCallback onShowList;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;
    return GestureDetector(
      key: const ValueKey('empty-desktop'),
      behavior: HitTestBehavior.opaque,
      onDoubleTap: onNew,
      child: Center(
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
                            border: Border.all(color: colors.primary, width: 2),
                            borderRadius: BorderRadius.circular(12),
                          ),
                          child: Icon(
                            Icons.edit_note_rounded,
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
              const SizedBox(height: 6),
              TextButton(
                onPressed: onShowList,
                child: const Text('Список заметок'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
