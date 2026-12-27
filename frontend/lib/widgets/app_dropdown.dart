import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

class AppDropdown<T extends Object> extends StatelessWidget {
  const AppDropdown({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.leading,
    required this.onChanged,
    this.validator,
  });

  final String label;
  final T? value;
  final Map<T, String> options;
  final Widget Function(T value) leading;
  final ValueChanged<T> onChanged;
  final FormFieldValidator<T>? validator;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;
    final style = theme.textTheme.bodyMedium!.copyWith(
      fontWeight: FontWeight.w500,
    );
    final fontSize = MediaQuery.textScalerOf(context).scale(style.fontSize!);
    final lines = MediaQuery.sizeOf(context).width < 440 ? 3 : 2;
    // Flutter рассчитывает смещение выбранного пункта ещё до разметки меню.
    final itemHeight = (fontSize * style.height! * lines).roundToDouble() + 14;
    final selectedItem = GlobalKey();
    final border = OutlineInputBorder(
      borderRadius: BorderRadius.circular(10),
      borderSide: BorderSide(color: colors.outlineVariant),
    );

    Widget row(MapEntry<T, String> entry, {bool inMenu = false}) {
      final checked = inMenu && entry.key == value;
      return Row(
        children: [
          IconTheme(
            data: IconThemeData(
              size: 20,
              color: checked || !inMenu
                  ? colors.primary
                  : colors.onSurfaceVariant,
            ),
            child: leading(entry.key),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              entry.value,
              maxLines: inMenu ? lines : 1,
              overflow: TextOverflow.ellipsis,
              style: checked
                  ? TextStyle(
                      color: colors.primary,
                      fontWeight: FontWeight.w600,
                    )
                  : null,
            ),
          ),
          if (checked) ...[
            const SizedBox(width: 8),
            Icon(Icons.check_rounded, size: 18, color: colors.primary),
          ],
        ],
      );
    }

    return Theme(
      data: theme.copyWith(
        buttonTheme: theme.buttonTheme.copyWith(alignedDropdown: true),
        focusColor: Colors.transparent,
        hoverColor: colors.primary.withValues(alpha: .06),
      ),
      child: DropdownButtonFormField<T>(
        initialValue: value,
        isExpanded: true,
        decoration: InputDecoration(
          labelText: label,
          isDense: true,
          contentPadding: const EdgeInsets.symmetric(
            horizontal: 14,
            vertical: 12,
          ),
          border: border,
          enabledBorder: border,
          focusedBorder: border.copyWith(
            borderSide: BorderSide(color: colors.primary, width: 1.5),
          ),
        ),
        icon: const Icon(Icons.expand_more_rounded),
        iconEnabledColor: colors.onSurfaceVariant,
        iconSize: 22,
        style: style,
        itemHeight: math.max(kMinInteractiveDimension, itemHeight),
        dropdownColor: theme.popupMenuTheme.color ?? colors.surface,
        borderRadius: BorderRadius.circular(12),
        elevation: 4,
        menuMaxHeight: 304,
        items: [
          for (final entry in options.entries)
            DropdownMenuItem(
              key: entry.key == value ? selectedItem : null,
              value: entry.key,
              child: _Option(
                selected: entry.key == value,
                child: row(entry, inMenu: true),
              ),
            ),
        ],
        selectedItemBuilder: (_) => [
          for (final entry in options.entries) row(entry),
        ],
        onTap: () {
          // Многострочный пункт может оказаться выше самого поля.
          WidgetsBinding.instance.addPostFrameCallback((_) {
            final item = selectedItem.currentContext;
            if (item != null) Scrollable.ensureVisible(item, alignment: .5);
          });
        },
        onChanged: (id) {
          if (id != null) onChanged(id);
        },
        validator: validator,
        autovalidateMode: AutovalidateMode.onUserInteraction,
      ),
    );
  }
}

class _Option extends StatelessWidget {
  const _Option({required this.selected, required this.child});

  final bool selected;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = theme.colorScheme;
    final focused =
        Focus.of(context).hasFocus &&
        FocusManager.instance.highlightMode == FocusHighlightMode.traditional;
    return Semantics(
      selected: selected,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 3),
        child: Ink(
          height: double.infinity,
          padding: const EdgeInsets.symmetric(horizontal: 8),
          decoration: BoxDecoration(
            color: selected ? colors.primaryContainer : null,
            borderRadius: BorderRadius.circular(8),
            border: Border.all(
              color: focused ? colors.primary : Colors.transparent,
            ),
          ),
          // У выбранной строки и стандартного аватара одинаковый фон.
          child: selected
              ? Theme(
                  data: theme.copyWith(
                    colorScheme: colors.copyWith(
                      primaryContainer: colors.primary,
                      onPrimaryContainer: colors.onPrimary,
                    ),
                  ),
                  child: child,
                )
              : child,
        ),
      ),
    );
  }
}
