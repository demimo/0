import 'package:material_ui/material_ui.dart';

import '../note_tree.dart';

Future<String?> noteNameDialog(
  BuildContext context,
  String title, {
  String initial = '',
}) {
  final form = GlobalKey<FormState>();
  var name = initial;
  return showDialog<String>(
    context: context,
    builder: (ctx) {
      void submit() {
        if (form.currentState!.validate()) Navigator.pop(ctx, name.trim());
      }

      return AlertDialog(
        title: Text(title),
        content: Form(
          key: form,
          child: TextFormField(
            initialValue: initial,
            autofocus: true,
            selectAllOnFocus: true,
            maxLength: 120,
            decoration: const InputDecoration(labelText: 'Название'),
            onChanged: (value) => name = value,
            validator: (value) {
              final name = value!.trim();
              if (name.isEmpty) return 'Введите название';
              if (name == '.' ||
                  name == '..' ||
                  name.contains(RegExp(r'[/\\]'))) {
                return 'Укажите имя без пути';
              }
              return null;
            },
            onFieldSubmitted: (_) => submit(),
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('Отмена'),
          ),
          FilledButton(
            onPressed: submit,
            child: Text(initial.isEmpty ? 'Создать' : 'Сохранить'),
          ),
        ],
      );
    },
  );
}

Future<bool> confirmNoteDelete(
  BuildContext context, {
  String? name,
  bool folders = false,
  int count = 1,
}) async {
  final title = count > 1
      ? 'Переместить в корзину ($count)?'
      : 'Переместить в корзину?';
  return await showDialog<bool>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: Text(title),
          content: Text(
            [
              if (name != null) '«$name»',
              if (folders) 'Вложенные папки и файлы тоже попадут в корзину.',
              'Данные можно будет восстановить из корзины.',
            ].join('\n'),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx),
              child: const Text('Отмена'),
            ),
            FilledButton(
              style: FilledButton.styleFrom(
                backgroundColor: Theme.of(ctx).colorScheme.error,
              ),
              onPressed: () => Navigator.pop(ctx, true),
              child: const Text('Удалить'),
            ),
          ],
        ),
      ) ??
      false;
}

// В результате диалога 0 — корень, null — отмена.
Future<int?> moveNotesDialog(
  BuildContext context,
  NoteTree tree,
  Set<NoteRef> refs,
) {
  final folders = tree.rows(foldersOnly: true);
  return showDialog<int>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: const Text('Переместить в…'),
      content: SizedBox(
        width: 340,
        height: 320,
        child: ListView.builder(
          itemCount: folders.length + 1,
          itemBuilder: (_, i) {
            final row = i == 0 ? null : folders[i - 1];
            final ref = row?.ref;
            return ListTile(
              enabled: tree.canMove(refs, ref?.id),
              contentPadding: EdgeInsets.only(
                left:
                    8 + (row == null ? 0 : (row.depth + 1).clamp(0, 6) * 14.0),
              ),
              leading: Icon(
                ref == null ? Icons.home_outlined : Icons.folder_outlined,
              ),
              title: Text(
                ref == null ? 'Корень' : tree.name(ref),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
              onTap: () => Navigator.pop(ctx, ref?.id ?? 0),
            );
          },
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx),
          child: const Text('Отмена'),
        ),
      ],
    ),
  );
}
