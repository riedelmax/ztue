import 'package:flutter/material.dart';
import 'screens/lists_screen.dart';
import 'services/todo_service.dart';

void main() {
  final service = TodoService('10.0.2.2', 50051);
  runApp(ZtueApp(service: service));
}

class ZtueApp extends StatelessWidget {
  final TodoService service;

  const ZtueApp({super.key, required this.service});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'ztue',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.black),
        useMaterial3: true,
        scaffoldBackgroundColor: Colors.white,
        appBarTheme: const AppBarTheme(
          backgroundColor: Colors.white,
          foregroundColor: Colors.black,
          elevation: 0,
          centerTitle: false,
        ),
      ),
      home: ListsScreen(service: service),
    );
  }
}
