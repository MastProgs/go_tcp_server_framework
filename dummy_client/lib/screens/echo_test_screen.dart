// AI-NOTE-OWNER: Echo 테스트 위젯. TextField + 전송 버튼 + 응답 표시.
import 'package:flutter/material.dart';

class EchoTestScreen extends StatefulWidget {
  final void Function(String message) onSendEcho;
  final String? lastResponse;

  const EchoTestScreen({
    super.key,
    required this.onSendEcho,
    this.lastResponse,
  });

  @override
  State<EchoTestScreen> createState() => _EchoTestScreenState();
}

class _EchoTestScreenState extends State<EchoTestScreen> {
  final _controller = TextEditingController();

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _send() {
    final text = _controller.text.trim();
    if (text.isEmpty) return;
    widget.onSendEcho(text);
    _controller.clear();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: TextField(
                key: const Key('echo_input'),
                controller: _controller,
                decoration: const InputDecoration(
                  hintText: 'Echo 메시지 입력',
                  border: OutlineInputBorder(),
                  contentPadding:
                      EdgeInsets.symmetric(horizontal: 12, vertical: 8),
                ),
                onSubmitted: (_) => _send(),
              ),
            ),
            const SizedBox(width: 8),
            ElevatedButton(
              key: const Key('echo_send_button'),
              onPressed: _send,
              child: const Text('전송'),
            ),
          ],
        ),
        const SizedBox(height: 12),
        if (widget.lastResponse != null)
          Container(
            key: const Key('echo_response_area'),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: Colors.grey.shade100,
              borderRadius: BorderRadius.circular(4),
              border: Border.all(color: Colors.grey.shade300),
            ),
            child: Text(
              '응답: ${widget.lastResponse}',
              style: const TextStyle(fontSize: 14),
            ),
          ),
      ],
    );
  }
}
