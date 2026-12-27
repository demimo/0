import 'package:material_ui/material_ui.dart';

ThemeData appTheme(Brightness brightness) {
  final dark = brightness == Brightness.dark;
  final colors =
      ColorScheme.fromSeed(
        seedColor: const Color(0xff5356ce),
        brightness: brightness,
      ).copyWith(
        primary: dark ? const Color(0xffb1b6ff) : const Color(0xff5053c8),
        onPrimary: dark ? const Color(0xff202362) : Colors.white,
        primaryContainer: dark
            ? const Color(0xff343860)
            : const Color(0xffe9ebff),
        onPrimaryContainer: dark
            ? const Color(0xffe2e4ff)
            : const Color(0xff33379b),
        surface: dark ? const Color(0xff1d2027) : Colors.white,
        surfaceContainerLowest: dark
            ? const Color(0xff14161c)
            : const Color(0xffeef0f5),
        surfaceContainerLow: dark
            ? const Color(0xff242731)
            : const Color(0xfff6f7fb),
        surfaceContainer: dark
            ? const Color(0xff292d37)
            : const Color(0xffeff1f8),
        surfaceContainerHighest: dark
            ? const Color(0xff363b48)
            : const Color(0xffe8ebf3),
        onSurface: dark ? const Color(0xffedf0f8) : const Color(0xff1e2435),
        onSurfaceVariant: dark
            ? const Color(0xffaeb5c7)
            : const Color(0xff616a80),
        outlineVariant: dark
            ? const Color(0xff333844)
            : const Color(0xffdfe3ee),
      );
  final base = ThemeData(colorScheme: colors, useMaterial3: true);
  final shape = RoundedRectangleBorder(borderRadius: BorderRadius.circular(10));
  return base.copyWith(
    scaffoldBackgroundColor: colors.surface,
    appBarTheme: AppBarThemeData(
      backgroundColor: colors.surface,
      scrolledUnderElevation: 0,
      elevation: 0,
      centerTitle: false,
      toolbarHeight: 56,
      titleTextStyle: base.textTheme.titleMedium?.copyWith(
        color: colors.onSurface,
        fontSize: 17,
        fontWeight: FontWeight.w600,
      ),
      shape: Border(bottom: BorderSide(color: colors.outlineVariant)),
    ),
    cardTheme: CardThemeData(
      elevation: 0,
      color: colors.surfaceContainerLow,
      shape: shape.copyWith(side: BorderSide(color: colors.outlineVariant)),
    ),
    popupMenuTheme: PopupMenuThemeData(
      color: dark ? colors.surfaceContainerLow : colors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(color: colors.outlineVariant),
      ),
      elevation: 4,
      shadowColor: colors.shadow.withValues(alpha: dark ? .6 : .22),
      menuPadding: const EdgeInsets.all(6),
    ),
    listTileTheme: ListTileThemeData(
      shape: shape,
      selectedTileColor: colors.primaryContainer,
      selectedColor: colors.onPrimaryContainer,
      subtitleTextStyle: base.textTheme.bodySmall?.copyWith(
        color: colors.onSurfaceVariant,
      ),
    ),
    dividerTheme: DividerThemeData(color: colors.outlineVariant, thickness: 1),
    iconButtonTheme: IconButtonThemeData(
      style: IconButton.styleFrom(shape: shape),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(shape: shape),
    ),
    tooltipTheme: const TooltipThemeData(
      waitDuration: Duration(milliseconds: 350),
      padding: EdgeInsets.symmetric(horizontal: 10, vertical: 6),
    ),
    inputDecorationTheme: InputDecorationThemeData(
      filled: true,
      fillColor: colors.surfaceContainerLow,
      enabledBorder: UnderlineInputBorder(
        borderSide: BorderSide(color: colors.outlineVariant),
      ),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: colors.surface,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
    ),
  );
}
