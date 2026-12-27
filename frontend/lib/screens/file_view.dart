import 'dart:typed_data';

import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../file_type.dart';
import '../notes.dart';

Future<void> pickFiles(
  BuildContext context,
  Notes notes,
  int? folder, {
  VoidCallback? onPicked,
}) async {
  if (notes.opening) return;
  try {
    final files = await FilePicker.pickFiles();
    if (!context.mounted || files.isEmpty) return;
    onPicked?.call();
    await notes.upload(files, folder);
  } catch (_) {
    if (context.mounted) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('Не удалось выбрать файлы')));
    }
  }
}

IconData fileIcon(String type) {
  if (type.startsWith('text/')) return Icons.description_outlined;
  if (type.startsWith('image/')) return Icons.image_outlined;
  if (type.startsWith('video/')) return Icons.movie_outlined;
  if (type.startsWith('audio/')) return Icons.audio_file_outlined;
  if (type == 'application/pdf') return Icons.picture_as_pdf_outlined;
  return Icons.insert_drive_file_outlined;
}

Future<void> saveFile(
  BuildContext context,
  Api api,
  int id,
  String name,
  String type, {
  Uint8List? bytes,
}) async {
  try {
    final data = bytes ?? await api.downloadFile(id);
    if (!context.mounted) return;
    await FilePicker.saveFile(fileName: name, bytes: data, mimeType: type);
  } catch (e) {
    if (!context.mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(
          e is ApiException ? e.message : 'Не удалось скачать файл',
        ),
      ),
    );
  }
}

class FileView extends StatefulWidget {
  const FileView({
    super.key,
    required this.api,
    required this.id,
    required this.name,
    required this.type,
    required this.size,
  });
  final Api api;
  final int id;
  final String name;
  final String type;
  final int size;

  @override
  State<FileView> createState() => _FileViewState();
}

class _FileViewState extends State<FileView> {
  late final Future<Uint8List>? _preview = canPreviewImage(widget.type)
      ? widget.api.downloadFile(widget.id)
      : null;
  bool _saving = false;

  Future<void> _save(Uint8List? bytes) async {
    setState(() => _saving = true);
    try {
      await saveFile(
        context,
        widget.api,
        widget.id,
        widget.name,
        widget.type,
        bytes: bytes,
      );
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return FutureBuilder<Uint8List>(
      future: _preview,
      builder: (context, snapshot) {
        final loading = snapshot.connectionState == ConnectionState.waiting;
        return Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            children: [
              Expanded(
                child: Center(
                  child: loading
                      ? const CircularProgressIndicator()
                      : snapshot.hasData
                      ? InteractiveViewer(
                          maxScale: 8,
                          child: Image.memory(
                            snapshot.data!,
                            fit: BoxFit.contain,
                            errorBuilder: (_, _, _) =>
                                const Text('Предпросмотр недоступен'),
                          ),
                        )
                      : snapshot.hasError
                      ? const Text('Предпросмотр недоступен')
                      : Icon(
                          fileIcon(widget.type),
                          size: 76,
                          color: theme.colorScheme.primary,
                        ),
                ),
              ),
              const SizedBox(height: 12),
              Text(
                widget.name,
                style: theme.textTheme.titleMedium,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 4),
              Text(
                '${fileSizeText(widget.size)} · ${widget.type}',
                style: theme.textTheme.bodySmall,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
              const SizedBox(height: 16),
              FilledButton.icon(
                onPressed: loading || _saving
                    ? null
                    : () => _save(snapshot.data),
                icon: const Icon(Icons.download_outlined),
                label: Text(_saving ? 'Скачивание…' : 'Скачать'),
              ),
            ],
          ),
        );
      },
    );
  }
}
