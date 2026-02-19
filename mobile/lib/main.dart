import 'package:flutter/material.dart';
import 'screens/lists_screen.dart';

void main() {
  runApp(const ZtueApp());
}

class ZtueApp extends StatelessWidget {
  const ZtueApp({super.key});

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
      home: const ListsScreen(),
    );
  }
}
