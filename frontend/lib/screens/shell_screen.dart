import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../note_tree.dart';
import '../notes.dart';
import '../widgets/workspace.dart';
import 'companies_screen.dart';
import 'home_screen.dart';
import 'messages_screen.dart';
import 'notes_list.dart';
import 'notes_screen.dart';
import 'quick_open.dart';
import 'tasks_screen.dart';

enum _Section {
  notes('Файлы', Icons.folder_outlined, LogicalKeyboardKey.digit1),
  tasks('Задачи', Icons.task_alt, LogicalKeyboardKey.digit2),
  messages('Сообщения', Icons.forum_outlined, LogicalKeyboardKey.digit3),
  companies('Компании', Icons.business_outlined, LogicalKeyboardKey.digit4),
  profile('Профиль', Icons.account_circle_outlined, LogicalKeyboardKey.digit5);

  const _Section(this.label, this.icon, this.key);
  final String label;
  final IconData icon;
  final LogicalKeyboardKey key;
}

class ShellScreen extends StatefulWidget {
  final Api api;
  final VoidCallback onLoggedOut;
  final ThemeMode themeMode;
  final ValueChanged<ThemeMode> onThemeChanged;
  const ShellScreen({
    super.key,
    required this.api,
    required this.onLoggedOut,
    required this.themeMode,
    required this.onThemeChanged,
  });

  @override
  State<ShellScreen> createState() => _ShellScreenState();
}

class _ShellScreenState extends State<ShellScreen> {
  _Section? _selected;
  final _pages = GlobalKey<NavigatorState>();
  final _themeMenu = GlobalKey<PopupMenuButtonState<ThemeMode>>();
  final _editor = FocusNode();
  late final Notes _notes = Notes(widget.api, onMessage: _message);

  void _message(String message, bool canUndo) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
      ..removeCurrentSnackBar()
      ..showSnackBar(
        SnackBar(
          content: Text(message),
          duration: const Duration(seconds: 6),
          behavior: SnackBarBehavior.floating,
          width: MediaQuery.sizeOf(context).width >= 520 ? 460 : null,
          persist: false,
          showCloseIcon: true,
          action: canUndo
              ? SnackBarAction(label: 'Отменить', onPressed: _notes.undo)
              : null,
        ),
      );
  }

  Route<void>? _page;
  bool _collapsed = false;
  bool _showDetail = true;
  late final AppLifecycleListener _lifecycle;

  @override
  void initState() {
    super.initState();
    _notes.tree.loadFolders();
    _notes.tree.loadMore();
    _lifecycle = AppLifecycleListener(onInactive: _notes.save);
    FocusManager.instance.addEarlyKeyEventHandler(_onKey);
  }

  @override
  void dispose() {
    FocusManager.instance.removeEarlyKeyEventHandler(_onKey);
    _lifecycle.dispose();
    _notes.dispose();
    _editor.dispose();
    super.dispose();
  }

  KeyEventResult _onKey(KeyEvent event) {
    if (event is! KeyDownEvent) return KeyEventResult.ignored;
    if (event.logicalKey != LogicalKeyboardKey.escape) {
      // Не переключаем раздел под открытым диалогом.
      final focus = FocusManager.instance.primaryFocus?.context;
      if (ModalRoute.of(context)?.isCurrent != true ||
          (focus != null && ModalRoute.of(focus) is PopupRoute)) {
        return KeyEventResult.ignored;
      }
      final keys = HardwareKeyboard.instance;
      if (_page == null &&
          (keys.isControlPressed || keys.isMetaPressed) &&
          !keys.isAltPressed &&
          (_selected == _Section.notes || _selected == null)) {
        if (event.physicalKey == PhysicalKeyboardKey.keyP ||
            event.logicalKey == LogicalKeyboardKey.keyP) {
          _find();
          return KeyEventResult.handled;
        }
        if (event.logicalKey == LogicalKeyboardKey.tab &&
            _notes.tabs.length > 1) {
          final tabs = _notes.tabs;
          final index = tabs.indexOf(_notes.id ?? -1);
          _notes.switchTab(
            tabs[(index + (keys.isShiftPressed ? -1 : 1)) % tabs.length],
          );
          return KeyEventResult.handled;
        }
      }
      if ((_selected == _Section.notes || _selected == null) &&
          _page == null &&
          !_editor.hasFocus &&
          (keys.isControlPressed || keys.isMetaPressed) &&
          !keys.isShiftPressed &&
          !keys.isAltPressed &&
          (event.logicalKey == LogicalKeyboardKey.keyZ ||
              event.physicalKey == PhysicalKeyboardKey.keyZ)) {
        _notes.undo();
        return KeyEventResult.handled;
      }
      for (final binding in _shortcuts.entries) {
        if (binding.key.accepts(event, HardwareKeyboard.instance)) {
          binding.value();
          return KeyEventResult.handled;
        }
      }
      return KeyEventResult.ignored;
    }
    Tooltip.dismissAllToolTips();
    ContextMenuController.removeAny();
    var dismissed = false;
    // Диалоги открываются в корневом Navigator, выпадающие списки — в ближайшем.
    for (final nav in [Navigator.of(context), _pages.currentState]) {
      nav?.popUntil((route) {
        if (route is! PopupRoute) return true;
        dismissed = true;
        return false;
      });
    }
    if (!dismissed && _selected != null && !_collapsed) {
      if (_selected == _Section.notes &&
          (!_compact || !_showDetail) &&
          _notes.showingTrash) {
        _notes.showFiles();
        return KeyEventResult.handled;
      }
      if (_selected == _Section.notes &&
          (!_compact || !_showDetail) &&
          _notes.tree.cancelSelection()) {
        return KeyEventResult.handled;
      }
      _collapse();
    }
    return KeyEventResult.handled;
  }

  void _desktop() {
    _pages.currentState?.popUntil((route) => route.isFirst);
    _page = null;
  }

  Future<void> _openPage(Widget screen) async {
    _desktop();
    final route = MaterialPageRoute<void>(builder: (_) => screen);
    setState(() {
      _page = route;
      _showDetail = true;
    });
    await _pages.currentState!.push(route);
    if (!mounted || route != _page) return;
    setState(() {
      _page = null;
      _showDetail = false;
      if (_selected == _Section.profile) _selected = null;
    });
  }

  void _collapse() {
    if (_selected == _Section.profile) _desktop();
    setState(() {
      _collapsed = true;
      if (_selected == _Section.profile) _selected = null;
    });
  }

  void _select(_Section section) {
    final same = section == _selected;
    if (same &&
        !_collapsed &&
        (!_compact || !_showDetail || section == _Section.profile)) {
      _collapse();
      return;
    }
    if (!same || _compact) _desktop();
    setState(() {
      _selected = section;
      _collapsed = false;
      _showDetail = false;
    });
    if (section == _Section.profile) {
      _openPage(HomeScreen(api: widget.api, onLoggedOut: widget.onLoggedOut));
    }
  }

  void _newNote() => _openNote(null, _notes.tree.currentFolder);

  Future<void> _find() async {
    if (_notes.opening) return;
    final ref = await showDialog<NoteRef>(
      context: context,
      builder: (_) => QuickOpen(tree: _notes.tree),
    );
    if (!mounted || ref == null) return;
    if (ref.folder) {
      _showFiles();
      _notes.tree.reveal(ref);
    } else {
      await _openNote(ref.id);
      if (!mounted || _notes.id != ref.id) return;
      _notes.tree.reveal(ref);
      if (!_notes.isFile) _editor.requestFocus();
    }
  }

  void _showFiles() {
    _notes.showFiles();
    _desktop();
    setState(() {
      _selected = _Section.notes;
      _collapsed = false;
      _showDetail = false;
    });
  }

  Future<void> _openNote([int? id, int? folderId]) async {
    if (_notes.opening) return;
    _notes.showFiles();
    _desktop();
    setState(() {
      _selected = _Section.notes;
      _collapsed = false;
      _showDetail = true;
    });
    try {
      final opened = await _notes.open(id, folderId);
      if (!mounted || !opened || _page != null) return;
      if (!_notes.isFile && (id == null || _compact)) _editor.requestFocus();
    } catch (e) {
      if (!mounted) return;
      setState(() => _showDetail = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            e is ApiException && e.status == 404
                ? 'Файл больше недоступен'
                : 'Не удалось открыть файл',
          ),
        ),
      );
    }
  }

  Future<void> _logout() async {
    if (!await _notes.save()) {
      if (mounted) {
        _desktop();
        setState(() {
          _selected = _Section.notes;
          _collapsed = false;
          _showDetail = true;
        });
      }
      return;
    }
    try {
      await widget.api.logout();
    } catch (_) {}
    if (mounted) widget.onLoggedOut();
  }

  Widget? _sidebar() => switch (_selected) {
    _Section.notes => NotesList(
      notes: _notes,
      onOpen: _openNote,
      onFind: _find,
    ),
    _Section.tasks => TasksScreen(api: widget.api, onOpen: _openPage),
    _Section.messages => MessagesScreen(api: widget.api, onOpen: _openPage),
    _Section.companies => CompaniesScreen(api: widget.api, onOpen: _openPage),
    _ => null,
  };

  // Размер рабочей области может отличаться от размера окна браузера.
  bool _compact = false;

  late final Map<SingleActivator, VoidCallback> _shortcuts = {
    for (final s in _Section.values)
      SingleActivator(s.key, alt: true, includeRepeats: false): () =>
          _select(s),
    const SingleActivator(
      LogicalKeyboardKey.keyN,
      alt: true,
      includeRepeats: false,
    ): _newNote,
    const SingleActivator(
      LogicalKeyboardKey.keyT,
      alt: true,
      includeRepeats: false,
    ): () =>
        _themeMenu.currentState?.showButtonMenu(),
    const SingleActivator(
      LogicalKeyboardKey.digit0,
      alt: true,
      includeRepeats: false,
    ): _logout,
    const SingleActivator(LogicalKeyboardKey.keyS, control: true): _notes.save,
    const SingleActivator(LogicalKeyboardKey.keyS, meta: true): _notes.save,
  };

  @override
  Widget build(BuildContext context) {
    final sidebar = _sidebar();
    return Scaffold(
      backgroundColor: Theme.of(context).colorScheme.surfaceContainerLowest,
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(8),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _rail(),
              const SizedBox(width: 8),
              Expanded(
                child: LayoutBuilder(
                  builder: (context, bounds) {
                    _compact = bounds.maxWidth < Workspace.breakpoint;
                    return Workspace(
                      availableWidth: bounds.maxWidth,
                      sidebar: sidebar,
                      showSidebar:
                          sidebar != null &&
                          !_collapsed &&
                          (!_compact || !_showDetail),
                      detail: Navigator(
                        key: _pages,
                        onGenerateRoute: (_) => MaterialPageRoute(
                          builder: (_) => NoteEditor(
                            notes: _notes,
                            focus: _editor,
                            onNew: _newNote,
                            onFind: _find,
                            onShowFiles: _showFiles,
                            onShowList: () => _select(_Section.notes),
                          ),
                        ),
                      ),
                    );
                  },
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _rail() {
    return SizedBox(
      width: 56,
      child: Panel(
        child: LayoutBuilder(
          builder: (_, bounds) => SingleChildScrollView(
            child: ConstrainedBox(
              constraints: BoxConstraints(minHeight: bounds.maxHeight),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Column(
                    children: [
                      const SizedBox(height: 8),
                      for (final s in _Section.values)
                        if (s != _Section.profile) _destination(s),
                    ],
                  ),
                  Column(
                    children: [
                      _themePicker(),
                      _destination(_Section.profile),
                      IconButton(
                        tooltip: 'Выйти (Alt+0)',
                        icon: const Icon(Icons.logout, size: 21),
                        onPressed: _logout,
                      ),
                      const SizedBox(height: 8),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _destination(_Section section) {
    final colors = Theme.of(context).colorScheme;
    final selected = section == _selected && !_collapsed;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 3),
      child: Semantics(
        selected: selected,
        child: IconButton(
          tooltip: '${section.label} (Alt+${section.index + 1})',
          style: IconButton.styleFrom(
            fixedSize: const Size.square(42),
            backgroundColor: selected ? colors.primaryContainer : null,
            foregroundColor: selected
                ? colors.primary
                : colors.onSurfaceVariant,
          ),
          icon: Icon(section.icon, size: 23),
          onPressed: () => _select(section),
        ),
      ),
    );
  }

  Widget _themePicker() {
    const modes = {
      ThemeMode.system: ('Как в системе', Icons.brightness_auto_outlined),
      ThemeMode.light: ('Светлая', Icons.light_mode_outlined),
      ThemeMode.dark: ('Тёмная', Icons.dark_mode_outlined),
    };
    return PopupMenuButton<ThemeMode>(
      key: _themeMenu,
      tooltip: 'Тема оформления (Alt+T)',
      icon: const Icon(Icons.palette_outlined, size: 22),
      offset: const Offset(48, 0),
      onSelected: widget.onThemeChanged,
      itemBuilder: (_) => [
        for (final entry in modes.entries)
          PopupMenuItem(
            value: entry.key,
            child: Row(
              children: [
                Icon(entry.value.$2, size: 20),
                const SizedBox(width: 12),
                Text(entry.value.$1),
                const Spacer(),
                if (widget.themeMode == entry.key)
                  const Icon(Icons.check, size: 18),
              ],
            ),
          ),
      ],
    );
  }
}
