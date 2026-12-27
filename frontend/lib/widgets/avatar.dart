import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';

import '../api.dart';

class Avatar extends StatefulWidget {
  final Api api;

  final Map<String, dynamic>? profile;
  final double radius;

  const Avatar({
    super.key,
    required this.api,
    required this.profile,
    this.radius = 20,
  });

  static CircleAvatar initial(String name, {required double radius}) {
    final letter = name.isEmpty ? '?' : name.characters.first.toUpperCase();
    return CircleAvatar(
      radius: radius,
      child: Text(letter, style: TextStyle(fontSize: radius * 0.8)),
    );
  }

  @override
  State<Avatar> createState() => _AvatarState();
}

class _AvatarState extends State<Avatar> {
  Future<Uint8List>? _image;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(Avatar oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.profile?['avatar_id'] != oldWidget.profile?['avatar_id'] ||
        widget.profile?['id'] != oldWidget.profile?['id'] ||
        widget.api != oldWidget.api) {
      _load();
    }
  }

  void _load() {
    final profile = widget.profile;
    _image = profile?['avatar_id'] == null
        ? null
        : widget.api.avatar(profile!['id']);
  }

  @override
  Widget build(BuildContext context) {
    final name = widget.profile?['display_name'] as String? ?? '';
    final fallback = Avatar.initial(name, radius: widget.radius);
    if (_image == null) return fallback;
    return FutureBuilder<Uint8List>(
      key: ValueKey(widget.profile!['avatar_id']),
      future: _image,
      builder: (context, snapshot) => snapshot.hasData
          ? CircleAvatar(
              radius: widget.radius,
              backgroundImage: MemoryImage(snapshot.data!),
            )
          : fallback,
    );
  }
}
