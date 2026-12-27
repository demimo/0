import 'package:material_ui/material_ui.dart';

import 'app_dropdown.dart';
import 'avatar.dart';

typedef TaskDraft = ({String title, String description, int? responsibleId});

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
                StatefulBuilder(
                  builder: (_, setState) => AppDropdown<int>(
                    label: 'Ответственный',
                    value: responsibleId,
                    options: members,
                    leading: (id) => Avatar.initial(members[id]!, radius: 12),
                    onChanged: (id) => setState(() => responsibleId = id),
                    validator: (value) =>
                        value == null ? 'Выберите ответственного' : null,
                  ),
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
