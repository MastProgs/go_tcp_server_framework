// AI-NOTE-OWNER: Flutter 더미 클라이언트 진입점. Windows 데스크톱 전용.
import 'package:flutter/material.dart';

import 'package:dummy_client/screens/home_screen.dart';

void main() {
  runApp(const DummyClientApp());
}

class DummyClientApp extends StatelessWidget {
  const DummyClientApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'TCP 더미 클라이언트',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorSchemeSeed: Colors.blue,
        useMaterial3: true,
      ),
      home: const HomeScreen(),
    );
  }
}
