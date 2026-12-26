import 'package:material_ui/material_ui.dart';

import '../api.dart';

class Avatar extends StatelessWidget {
  final Api api;

  final Map<String, dynamic>? profile;
  final double radius;

  const Avatar({
    super.key,
    required this.api,
    required this.profile,
    this.radius = 20,
  });

  @override
  Widget build(BuildContext context) {
    final name = profile?['display_name'] as String? ?? '';
    final avatarId = profile?['avatar_id'] as int?;
    final letter = name.isEmpty ? '?' : name.characters.first.toUpperCase();

    return CircleAvatar(
      radius: radius,
      backgroundImage: avatarId == null
          ? null
          : NetworkImage(api.avatarUrl(profile!['id'], avatarId)),
      child: avatarId == null
          ? Text(letter, style: TextStyle(fontSize: radius * 0.8))
          : null,
    );
  }
}
