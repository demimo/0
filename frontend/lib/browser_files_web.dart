import 'dart:js_interop';
import 'dart:typed_data';

import 'package:web/web.dart' as web;

void Function() listenForPaste({
  required bool Function() enabled,
  required void Function(String name, Uint8List bytes) onFile,
}) {
  void paste(web.Event event) {
    if (!enabled()) return;
    final files = (event as web.ClipboardEvent).clipboardData?.files;
    if (files == null || files.length == 0) return;
    event.preventDefault();
    final file = files.item(0)!;
    file.arrayBuffer().toDart.then((buffer) {
      onFile(file.name, buffer.toDart.asUint8List());
    });
  }

  final listener = paste.toJS;
  web.document.addEventListener('paste', listener);
  return () => web.document.removeEventListener('paste', listener);
}

void downloadFile(String name, String type, Uint8List bytes) {
  final blob = web.Blob([bytes.toJS].toJS, web.BlobPropertyBag(type: type));
  final url = web.URL.createObjectURL(blob);
  final link = web.HTMLAnchorElement()
    ..href = url
    ..download = name;
  link.click();
  web.URL.revokeObjectURL(url);
}
