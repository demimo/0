import 'package:material_ui/material_ui.dart';

typedef OpenPage = Future<void> Function(Widget page);

class Panel extends StatelessWidget {
  final Widget child;
  const Panel({super.key, required this.child});

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    return Material(
      color: colors.surface,
      shape: RoundedRectangleBorder(
        side: BorderSide(color: colors.outlineVariant),
        borderRadius: BorderRadius.circular(12),
      ),
      clipBehavior: Clip.antiAlias,
      child: child,
    );
  }
}

class Workspace extends StatefulWidget {
  const Workspace({
    super.key,
    required this.sidebar,
    required this.detail,
    required this.showSidebar,
    required this.availableWidth,
  });

  final Widget? sidebar;
  final Widget detail;
  final bool showSidebar;
  final double availableWidth;
  static const breakpoint = 660.0;
  bool get compact => availableWidth < breakpoint;

  @override
  State<Workspace> createState() => _WorkspaceState();
}

class _WorkspaceState extends State<Workspace> {
  static const _initial = 340.0;
  double _width = _initial;
  bool _hover = false;

  @override
  Widget build(BuildContext context) {
    // 360 пикселей для содержимого и 8 для разделителя.
    final max = widget.availableWidth - 368;
    final width = widget.compact
        ? widget.availableWidth
        : _width.clamp(264.0, max);
    final colors = Theme.of(context).colorScheme;
    return Stack(
      fit: StackFit.expand,
      children: [
        Visibility(
          visible: !widget.compact || !widget.showSidebar,
          maintainState: true,
          child: Padding(
            padding: EdgeInsets.only(
              left: widget.showSidebar && !widget.compact ? width + 8 : 0,
            ),
            child: Panel(child: widget.detail),
          ),
        ),
        if (widget.sidebar != null)
          Positioned(
            top: 0,
            bottom: 0,
            left: 0,
            width: width,
            child: Visibility(
              visible: widget.showSidebar,
              maintainState: true,
              child: Panel(child: widget.sidebar!),
            ),
          ),
        if (widget.showSidebar && !widget.compact)
          Positioned(
            top: 0,
            bottom: 0,
            left: width,
            child: MouseRegion(
              cursor: SystemMouseCursors.resizeColumn,
              onEnter: (_) => setState(() => _hover = true),
              onExit: (_) => setState(() => _hover = false),
              child: GestureDetector(
                key: const ValueKey('resize'),
                behavior: HitTestBehavior.opaque,
                onDoubleTap: () => setState(() => _width = _initial),
                onHorizontalDragUpdate: (d) => setState(() {
                  _width = (_width.clamp(264.0, max) + d.delta.dx).clamp(
                    264.0,
                    max,
                  );
                }),
                child: SizedBox(
                  width: 8,
                  child: Center(
                    child: Container(
                      width: 3,
                      height: 34,
                      decoration: BoxDecoration(
                        color: _hover
                            ? colors.primary
                            : colors.onSurfaceVariant.withValues(alpha: .28),
                        borderRadius: BorderRadius.circular(3),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}
