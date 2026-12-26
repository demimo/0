import 'package:material_ui/material_ui.dart';

typedef TaskDraft = ({String title, String description, int? responsibleId});

// Для личной задачи список участников не передаётся.
Future<TaskDraft?> showNewTaskDialog(
  BuildContext context, {
  Map<int, String>? members,
}) {
  final form = GlobalKey<FormState>();
  var title = '';
  var description = '';
  int? responsibleId;

  return showDialog<TaskDraft>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(members == null ? 'Новая личная задача' : 'Новая задача'),
      scrollable: true,
      content: SizedBox(
        width: 400,
        child: Form(
          key: form,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextFormField(
                decoration: const InputDecoration(labelText: 'Название'),
                validator: (value) => value == null || value.trim().isEmpty
                    ? 'Введите название'
                    : null,
                onSaved: (value) => title = value!.trim(),
              ),
              TextFormField(
                decoration: const InputDecoration(labelText: 'Описание'),
                maxLines: 3,
                onSaved: (value) => description = value ?? '',
              ),
              if (members != null) ...[
                const SizedBox(height: 12),
                DropdownButtonFormField<int>(
                  isExpanded: true,
                  decoration: const InputDecoration(labelText: 'Ответственный'),
                  items: [
                    for (final member in members.entries)
                      DropdownMenuItem(
                        value: member.key,
                        child: Text(
                          member.value,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                  ],
                  onChanged: (value) => responsibleId = value,
                  validator: (value) =>
                      value == null ? 'Выберите ответственного' : null,
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx),
          child: const Text('Отмена'),
        ),
        FilledButton(
          onPressed: () {
            if (!form.currentState!.validate()) return;
            form.currentState!.save();
            Navigator.pop(ctx, (
              title: title,
              description: description,
              responsibleId: responsibleId,
            ));
          },
          child: const Text('Создать'),
        ),
      ],
    ),
  );
}
