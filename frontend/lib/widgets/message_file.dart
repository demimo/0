import 'dart:js_interop';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:web/web.dart' as web;

import '../api.dart';
import '../file_type.dart';

class MessageFile extends StatefulWidget {
  final Api api;
  final String path;
  final Map<String, dynamic> message;

  const MessageFile({
    super.key,
    required this.api,
    required this.path,
    required this.message,
  });

  @override
  State<MessageFile> createState() => _MessageFileState();
}

final Map<String, Future<Uint8List>> _loaded = {};

class _MessageFileState extends State<MessageFile> {
  Future<Uint8List>? _image;

  String get _name => widget.message['file_name'] as String;
  String get _type => widget.message['file_type'] as String? ?? '';
  int get _size => widget.message['file_size'] as int? ?? 0;

  @override
  void initState() {
    super.initState();
    _loadImage();
  }

  @override
  void didUpdateWidget(covariant MessageFile oldWidget) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.path != widget.path ||
        oldWidget.message['id'] != widget.message['id']) {
      _loadImage();
    }
  }

  void _loadImage() {
    if (canPreviewImage(_type)) {
      final key = '${widget.path}/${widget.message['id']}';
      _image = _loaded.putIfAbsent(
        key,
        () => widget.api.messageFile(widget.path, widget.message['id']),
      );
    } else {
      _image = null;
    }
  }

  Future<void> _download() async {
    try {
      final bytes = await widget.api.messageFile(
        widget.path,
        widget.message['id'],
      );

      final blob = web.Blob(
        [bytes.toJS].toJS,
        web.BlobPropertyBag(type: _type),
      );
      final url = web.URL.createObjectURL(blob);
      final link = web.HTMLAnchorElement()
        ..href = url
        ..download = _name;
      link.click();
      web.URL.revokeObjectURL(url);
    } catch (_) {
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('не удалось скачать файл')));
    }
  }

  void _openViewer(Uint8List bytes) {
    showDialog(
      context: context,
      barrierColor: Colors.black87,
      builder: (ctx) => Dialog.fullscreen(
        backgroundColor: Colors.transparent,
        child: Stack(
          children: [
            Positioned.fill(
              child: InteractiveViewer(
                maxScale: 8,
                child: Center(child: Image.memory(bytes)),
              ),
            ),

            Positioned(
              top: 16,
              right: 16,
              child: Row(
                children: [
                  IconButton.filledTonal(
                    tooltip: 'Скачать',
                    icon: const Icon(Icons.download),
                    onPressed: _download,
                  ),
                  const SizedBox(width: 8),
                  IconButton.filledTonal(
                    tooltip: 'Закрыть',
                    icon: const Icon(Icons.close),
                    onPressed: () => Navigator.pop(ctx),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  String _sizeText() {
    if (_size < 1024) return '$_size Б';
    if (_size < 1024 * 1024) return '${(_size / 1024).toStringAsFixed(0)} КБ';
    final mb = (_size / 1024 / 1024).toStringAsFixed(1).replaceAll('.', ',');
    return '$mb МБ';
  }

  @override
  Widget build(BuildContext context) {
    if (_image != null) {
      return SizedBox(
        width: 320,
        height: 240,
        child: FutureBuilder<Uint8List>(
          future: _image,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const Center(child: CircularProgressIndicator());
            }

            if (snapshot.hasError) return Center(child: _fileCard());

            return InkWell(
              onTap: () => _openViewer(snapshot.data!),
              child: ClipRRect(
                borderRadius: BorderRadius.circular(8),
                child: Image.memory(
                  snapshot.data!,
                  fit: BoxFit.contain,

                  cacheHeight: 480,
                ),
              ),
            );
          },
        ),
      );
    }

    return _fileCard();
  }

  Widget _fileCard() {
    final icon = _type.startsWith('video/')
        ? Icons.movie_outlined
        : Icons.insert_drive_file_outlined;

    return Card(
      margin: EdgeInsets.zero,
      child: ListTile(
        leading: Icon(icon),
        title: Text(_name, maxLines: 1, overflow: TextOverflow.ellipsis),
        subtitle: Text(_sizeText()),
        trailing: IconButton(
          tooltip: 'Скачать',
          icon: const Icon(Icons.download),
          onPressed: _download,
        ),
      ),
    );
  }
}
