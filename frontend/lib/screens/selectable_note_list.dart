import 'dart:math' as math;

import 'package:flutter/gestures.dart'
    show DragStartBehavior, PointerDeviceKind;
import 'package:flutter/rendering.dart' show RenderSliverList;
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../note_tree.dart';

// При выделении и переносе продолжаем прокрутку, даже если мышь
// остановилась у края, а исходная строка уже вышла за пределы экрана.
class NoteDragScroller {
  NoteDragScroller(this.scrollable);

  final ScrollableState scrollable;
  late final _scroller = EdgeDraggingAutoScroller(
    scrollable,
    velocityScalar: 18,
    onScrollViewScrolled: _scroll,
  );
  Rect? _target;

  void update(Offset position) {
    _target = Rect.fromCenter(
      center: position,
      width: 1,
      height: math.min(40, scrollable.position.viewportDimension),
    );
    _scroll();
  }

  void _scroll() {
    if (_target != null) _scroller.startAutoScrollIfNecessary(_target!);
  }

  void stop() {
    _target = null;
    _scroller.stopAutoScroll();
  }
}

class SelectableNoteList extends StatefulWidget {
  const SelectableNoteList({
    super.key,
    required this.tree,
    required this.rows,
    required this.rowBuilder,
    required this.footer,
    required this.onStart,
  });

  final NoteTree tree;
  final List<TreeRow> rows;
  final Widget Function(BuildContext, TreeRow) rowBuilder;
  final Widget footer;
  final VoidCallback onStart;

  @override
  State<SelectableNoteList> createState() => _SelectableNoteListState();
}

class _SelectableNoteListState extends State<SelectableNoteList> {
  final _sliver = GlobalKey();
  final _box = ValueNotifier<Rect?>(null);
  NoteDragScroller? _scroller;
  late Offset _origin;
  late Offset _pointer;
  late int _first;
  late bool _toggle;
  late bool _add;

  // Строки занимают всю ширину, но высота заметок и папок различается.
  // Используем фактические границы из раскладки, включая прокрутку.
  int _rowAt(double y) {
    final list =
        _sliver.currentContext!.findRenderObject()! as RenderSliverList;
    for (
      var child = list.firstChild;
      child != null;
      child = list.childAfter(child)
    ) {
      if (list.childScrollOffset(child)! + child.size.height > y) {
        return list.indexOf(child);
      }
    }
    return widget.rows.length;
  }

  void _start(DragStartDetails d) {
    widget.onStart();
    final scrollable = Scrollable.of(_sliver.currentContext!);
    _scroller = NoteDragScroller(scrollable);
    _origin = d.localPosition.translate(0, scrollable.position.pixels);
    _pointer = d.localPosition;
    _first = _rowAt(_origin.dy);
    final keys = HardwareKeyboard.instance;
    _toggle = keys.isControlPressed || keys.isMetaPressed;
    _add = keys.isShiftPressed;
    widget.tree.beginMarquee();
  }

  void _update(DragUpdateDetails d) {
    if (_scroller == null) return;
    _pointer = d.localPosition;
    _scroller!.update(d.globalPosition);
    _select();
  }

  void _select() {
    if (!mounted || _scroller == null || !widget.tree.selecting) return;
    final scroll = _scroller!.scrollable.position;
    final start = _origin.translate(0, -scroll.pixels);
    _box.value = Rect.fromPoints(start, _pointer).inflate(.5);

    final end = _rowAt(
      scroll.pixels + _pointer.dy.clamp(0, scroll.viewportDimension),
    );
    final first = math.min(_first, end);
    final limit = math.min(math.max(_first, end) + 1, widget.rows.length);
    final range = widget.rows.sublist(first, limit);
    // Начальная строка может уже уйти за пределы видимой части списка.
    final ordered = end < _first ? range.reversed : range;
    widget.tree.updateMarquee(
      ordered.map((row) => row.ref).whereType<NoteRef>(),
      add: _add,
      toggle: _toggle,
    );
  }

  void _stop() {
    _scroller?.stop();
    _scroller = null;
    _box.value = null;
  }

  void _finish({bool cancel = false}) {
    if (_scroller == null) return;
    _stop();
    widget.tree.finishMarquee(cancel: cancel);
  }

  @override
  void didUpdateWidget(SelectableNoteList oldWidget) {
    super.didUpdateWidget(oldWidget);
    // Esc обрабатывается оболочкой приложения.
    if (_scroller != null && !widget.tree.selecting) _stop();
  }

  @override
  void dispose() {
    _finish(cancel: true);
    _box.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final color = Theme.of(context).colorScheme.primary;
    return GestureDetector(
      supportedDevices: const {PointerDeviceKind.mouse},
      dragStartBehavior: DragStartBehavior.down,
      excludeFromSemantics: true,
      onPanStart: _start,
      onPanUpdate: _update,
      onPanEnd: (_) => _finish(),
      onPanCancel: () => _finish(cancel: true),
      child: Stack(
        fit: StackFit.expand,
        children: [
          NotificationListener<ScrollUpdateNotification>(
            onNotification: (_) {
              if (_scroller != null) {
                WidgetsBinding.instance.addPostFrameCallback((_) => _select());
              }
              return false;
            },
            child: CustomScrollView(
              slivers: [
                SliverList.builder(
                  key: _sliver,
                  itemCount: widget.rows.length,
                  itemBuilder: (ctx, index) =>
                      widget.rowBuilder(ctx, widget.rows[index]),
                ),
                SliverFillRemaining(hasScrollBody: false, child: widget.footer),
              ],
            ),
          ),
          ValueListenableBuilder<Rect?>(
            valueListenable: _box,
            builder: (_, rect, _) => rect == null
                ? const SizedBox.shrink()
                : Positioned.fromRect(
                    rect: rect,
                    child: IgnorePointer(
                      child: DecoratedBox(
                        key: const ValueKey('note-selection-box'),
                        decoration: BoxDecoration(
                          color: color.withValues(alpha: .12),
                          border: Border.all(color: color),
                        ),
                      ),
                    ),
                  ),
          ),
        ],
      ),
    );
  }
}
