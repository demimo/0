import 'dart:js_interop';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:web/web.dart' as web;

import '../api.dart';
import '../file_type.dart';

// MessageFile — файл в сообщении: картинка показывается сразу и открывается
// на весь экран по нажатию, видео и остальные файлы — карточкой с кнопкой «Скачать».
//
// Файл скачивается через api, а не обычной ссылкой: браузер должен
// отправить куку сессии, иначе сервер не отдаст файл.
class MessageFile extends StatefulWidget {
  final Api api;
  final String path; // адрес переписки, например /companies/5/messages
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

// уже скачанные картинки: адрес переписки/id сообщения → загрузка
final Map<String, Future<Uint8List>> _loaded = {};

class _MessageFileState extends State<MessageFile> {
  Future<Uint8List>? _image; // загрузка картинки; у остальных файлов — null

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
    // виджет переиспользован для другого сообщения (нет ключа в списке) —
    // перезагружаем картинку под новое сообщение
    if (oldWidget.path != widget.path ||
        oldWidget.message['id'] != widget.message['id']) {
      _loadImage();
    }
  }

  // картинку загружаем сразу, чтобы показать её в сообщении.
  // Список строит только видимые сообщения: при прокрутке назад этот виджет
  // создаётся заново, поэтому скачанное храним в _loaded и не качаем повторно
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

  // скачивает файл и отдаёт его браузеру как обычную загрузку
  Future<void> _download() async {
    try {
      final bytes = await widget.api.messageFile(
        widget.path,
        widget.message['id'],
      );

      // кладём байты в blob и «нажимаем» на невидимую ссылку со скачиванием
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

  // просмотр картинки на весь экран: колесом мыши или двумя пальцами —
  // увеличить, перетаскиванием — двигать; Esc или крестик — закрыть
  void _openViewer(Uint8List bytes) {
    showDialog(
      context: context,
      barrierColor: Colors.black87,
      builder: (ctx) => Dialog.fullscreen(
        backgroundColor: Colors.transparent,
        child: Stack(
          children: [
            // сама картинка
            Positioned.fill(
              child: InteractiveViewer(
                maxScale: 8,
                child: Center(child: Image.memory(bytes)),
              ),
            ),
            // сверху справа: скачать и закрыть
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

  // 1536000 → "1,5 МБ"
  String _sizeText() {
    if (_size < 1024) return '$_size Б';
    if (_size < 1024 * 1024) return '${(_size / 1024).toStringAsFixed(0)} КБ';
    final mb = (_size / 1024 / 1024).toStringAsFixed(1).replaceAll('.', ',');
    return '$mb МБ';
  }

  @override
  Widget build(BuildContext context) {
    // картинка — прямо в сообщении. Место под неё всегда одного размера:
    // и пока грузится, и после. Иначе сообщение «вырастает» уже на экране,
    // переписка сдвигается и прокрутка дёргается.
    if (_image != null) {
      return SizedBox(
        width: 320,
        height: 240,
        child: FutureBuilder<Uint8List>(
          future: _image,
          builder: (context, snapshot) {
            // загружается
            if (snapshot.connectionState != ConnectionState.done) {
              return const Center(child: CircularProgressIndicator());
            }

            // не загрузилась — показываем карточкой, как обычный файл
            if (snapshot.hasError) return Center(child: _fileCard());

            // по нажатию — просмотр на весь экран; скачать можно оттуда
            return InkWell(
              onTap: () => _openViewer(snapshot.data!),
              child: ClipRRect(
                borderRadius: BorderRadius.circular(8),
                child: Image.memory(
                  snapshot.data!,
                  fit: BoxFit.contain,
                  // декодируем под размер места, а не в полном разрешении
                  cacheHeight: 480,
                ),
              ),
            );
          },
        ),
      );
    }

    // видео и остальные файлы — карточкой
    return _fileCard();
  }

  // карточка файла: значок, имя, размер, «Скачать»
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
