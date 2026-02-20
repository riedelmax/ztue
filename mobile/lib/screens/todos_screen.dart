import 'package:flutter/material.dart';

import '../generated/ztue/v1/todo.pb.dart' as pb;
import '../services/todo_service.dart';

const _monthNames = [
  'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
  'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec',
];

String _fmtDate(DateTime dt) => '${_monthNames[dt.month - 1]} ${dt.day}';

class TodosScreen extends StatefulWidget {
  final TodoService service;
  final pb.List_ list;

  const TodosScreen({super.key, required this.service, required this.list});

  @override
  State<TodosScreen> createState() => _TodosScreenState();
}

class _TodosScreenState extends State<TodosScreen> {
  List<pb.Todo> _todos = [];
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _loadTodos();
  }

  Future<void> _loadTodos() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final todos = await widget.service.getTodos(widget.list.id);
      setState(() {
        _todos = todos;
        _loading = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _loading = false;
      });
    }
  }

  Future<void> _toggleComplete(pb.Todo todo) async {
    final isCompleted = todo.hasCompletedAt();
    try {
      await widget.service.completeTodo(todo.id, !isCompleted);
      await _loadTodos();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Error: $e')),
        );
      }
    }
  }

  Future<void> _deleteTodo(String id) async {
    try {
      await widget.service.deleteTodo(id);
      await _loadTodos();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Error: $e')),
        );
      }
    }
  }

  Future<void> _showCreateDialog() async {
    final titleController = TextEditingController();
    DateTime? selectedDate;

    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          title: const Text('New todo'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: titleController,
                autofocus: true,
                decoration: const InputDecoration(hintText: 'Title'),
                onSubmitted: (_) => Navigator.pop(ctx, true),
              ),
              const SizedBox(height: 8),
              TextButton.icon(
                icon: const Icon(Icons.calendar_today, size: 16),
                label: Text(
                  selectedDate == null
                      ? 'Pick due date'
                      : _fmtDate(selectedDate!),
                ),
                onPressed: () async {
                  final picked = await showDatePicker(
                    context: ctx,
                    initialDate: DateTime.now(),
                    firstDate: DateTime.now(),
                    lastDate: DateTime.now().add(const Duration(days: 365 * 5)),
                  );
                  if (picked != null) {
                    setDialogState(() => selectedDate = picked);
                  }
                },
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Cancel'),
            ),
            TextButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: const Text('Create'),
            ),
          ],
        ),
      ),
    );

    if (confirmed == true && titleController.text.trim().isNotEmpty) {
      try {
        await widget.service.createTodo(
          widget.list.id,
          titleController.text.trim(),
          selectedDate,
        );
        await _loadTodos();
      } catch (e) {
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text('Error: $e')),
          );
        }
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    Widget body;
    if (_loading) {
      body = const Center(child: CircularProgressIndicator());
    } else if (_error != null) {
      body = Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text('Error: $_error', style: const TextStyle(color: Colors.red)),
            const SizedBox(height: 12),
            ElevatedButton(onPressed: _loadTodos, child: const Text('Retry')),
          ],
        ),
      );
    } else if (_todos.isEmpty) {
      body = const Center(child: Text('No todos yet. Tap + to add one.'));
    } else {
      body = ListView.builder(
        itemCount: _todos.length,
        itemBuilder: (ctx, i) {
          final todo = _todos[i];
          final isCompleted = todo.hasCompletedAt();
          final hasDueDate = todo.hasDueDate();
          final dueDate = hasDueDate
              ? DateTime.fromMillisecondsSinceEpoch(
                  todo.dueDate.seconds.toInt() * 1000,
                )
              : null;

          return CheckboxListTile(
            value: isCompleted,
            onChanged: (_) => _toggleComplete(todo),
            title: Text(
              todo.title,
              style: TextStyle(
                decoration:
                    isCompleted ? TextDecoration.lineThrough : null,
                color: isCompleted ? Colors.grey : null,
              ),
            ),
            secondary: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (dueDate != null)
                  Padding(
                    padding: const EdgeInsets.only(right: 4),
                    child: Chip(
                      label: Text(
                        _fmtDate(dueDate),
                        style: const TextStyle(fontSize: 12),
                      ),
                      padding: EdgeInsets.zero,
                      visualDensity: VisualDensity.compact,
                    ),
                  ),
                IconButton(
                  icon: const Icon(Icons.delete_outline, size: 20),
                  onPressed: () => _deleteTodo(todo.id),
                ),
              ],
            ),
          );
        },
      );
    }

    return Scaffold(
      appBar: AppBar(title: Text(widget.list.name)),
      body: body,
      floatingActionButton: FloatingActionButton(
        onPressed: _showCreateDialog,
        child: const Icon(Icons.add),
      ),
    );
  }
}
