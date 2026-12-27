import 'package:material_ui/material_ui.dart';

class AppMenuItem<T> extends PopupMenuItem<T> {
  AppMenuItem({
    super.key,
    required super.value,
    required String label,
    required this.icon,
    this.shortcut,
    this.selected,
    this.destructive = false,
    super.height,
    super.enabled,
  }) : super(
         padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
         child: Text(label),
       );

  final IconData icon;
  final String? shortcut;
  final bool? selected;
  final bool destructive;

  @override
  PopupMenuItemState<T, AppMenuItem<T>> createState() => _AppMenuItemState<T>();
}

class _AppMenuItemState<T> extends PopupMenuItemState<T, AppMenuItem<T>> {
  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    return Material(
      color: widget.selected == true
          ? colors.primaryContainer
          : Colors.transparent,
      borderRadius: BorderRadius.circular(8),
      clipBehavior: Clip.antiAlias,
      child: super.build(context),
    );
  }

  @override
  Widget buildChild() {
    final colors = Theme.of(context).colorScheme;
    final color = widget.destructive
        ? colors.error
        : widget.selected == true
        ? colors.onPrimaryContainer
        : null;
    return Semantics(
      selected: widget.selected,
      child: Row(
        children: [
          Icon(widget.icon, size: 19, color: color ?? colors.onSurfaceVariant),
          const SizedBox(width: 10),
          Expanded(
            child: DefaultTextStyle.merge(
              style: TextStyle(color: color),
              child: widget.child!,
            ),
          ),
          if (widget.shortcut case final shortcut?) ...[
            const SizedBox(width: 8),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
              decoration: BoxDecoration(
                color: colors.surfaceContainer,
                borderRadius: BorderRadius.circular(5),
              ),
              child: Text(
                shortcut,
                style: TextStyle(
                  fontSize: 11,
                  color: widget.enabled ? colors.onSurfaceVariant : null,
                ),
              ),
            ),
          ],
          if (widget.selected != null) ...[
            const SizedBox(width: 12),
            if (widget.selected!)
              Icon(Icons.check_rounded, size: 18, color: colors.primary)
            else
              const SizedBox(width: 18),
          ],
        ],
      ),
    );
  }
}
