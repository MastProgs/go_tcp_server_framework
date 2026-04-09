// AI-NOTE-OWNER: 메인 화면. 연결 바 + 앱 선택 + 테스트 영역 + 로그 뷰어를 포함한다.

import 'dart:async';
import 'dart:typed_data';

import 'package:dummy_client/models/log_entry.dart';
import 'package:dummy_client/schemas/common/envelope.dart';
import 'package:dummy_client/schemas/echo/echo_request.dart';
import 'package:dummy_client/schemas/echo/echo_response.dart';
import 'package:dummy_client/screens/echo_test_screen.dart';
import 'package:dummy_client/tcp/packet.dart';
import 'package:dummy_client/tcp/tcp_client.dart';
import 'package:flutter/material.dart';

class HomeScreen extends StatefulWidget {
  // AI-NOTE-OWNER: 테스트에서 TcpClient를 mock으로 주입할 수 있도록 선택적 파라미터 제공.
  final TcpClient? client;

  const HomeScreen({super.key, this.client});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  late final TcpClient _client;
  final _addrController = TextEditingController(text: '127.0.0.1:9000');
  final List<LogEntry> _logs = [];
  final _scrollController = ScrollController();

  TcpConnectionState _connState = TcpConnectionState.disconnected;
  String _selectedApp = 'Echo';
  String? _lastEchoResponse;

  StreamSubscription<TcpConnectionState>? _stateSub;
  StreamSubscription<Uint8List>? _packetSub;

  @override
  void initState() {
    super.initState();
    _client = widget.client ?? TcpClient();
    _stateSub = _client.stateStream.listen((state) {
      setState(() => _connState = state);
    });
    _packetSub = _client.packetStream.listen(_onPacketReceived);
  }

  @override
  void dispose() {
    _stateSub?.cancel();
    _packetSub?.cancel();
    _client.dispose();
    _addrController.dispose();
    _scrollController.dispose();
    super.dispose();
  }

  void _onPacketReceived(Uint8List envelopeBytes) {
    final parsed = parseEnvelope(envelopeBytes);
    final appId = parsed.appId;
    final messageId = parsed.messageId;
    final payload = parsed.payload;

    String summary;
    bool isError = false;

    // AI-NOTE-OWNER: app_id=0은 시스템 에러 응답.
    if (appId == 0 && messageId == 0 && payload != null) {
      final errResp = ErrorResponse(payload);
      summary = '[에러] code=${errResp.code}, msg=${errResp.message ?? ""}';
      isError = true;
    } else if (appId == 1 && messageId == 1 && payload != null) {
      // Echo 응답
      final resp = EchoResponse(payload);
      final msg = resp.message ?? '';
      summary = msg;
      setState(() => _lastEchoResponse = msg);
    } else {
      summary = 'payload=${payload?.length ?? 0}bytes';
    }

    _addLog(
      LogEntry(
        direction: PacketDirection.receive,
        timestamp: DateTime.now(),
        appId: appId,
        messageId: messageId,
        rawEnvelope: envelopeBytes,
        payload: payload,
        summary: summary,
        isError: isError,
      ),
    );
  }

  void _addLog(LogEntry entry) {
    setState(() {
      _logs.add(entry);
    });
    // 스크롤을 최하단으로
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (_scrollController.hasClients) {
        _scrollController.animateTo(
          _scrollController.position.maxScrollExtent,
          duration: const Duration(milliseconds: 100),
          curve: Curves.easeOut,
        );
      }
    });
  }

  Future<void> _toggleConnection() async {
    if (_connState == TcpConnectionState.connected) {
      await _client.disconnect();
      return;
    }

    final parts = _addrController.text.split(':');
    if (parts.length != 2) return;
    final host = parts[0];
    final port = int.tryParse(parts[1]);
    if (port == null) return;

    try {
      await _client.connect(host, port);
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('연결 실패: $e')));
      }
    }
  }

  void _sendEcho(String message) {
    if (_connState != TcpConnectionState.connected) return;

    // 보낼 메세지를 바이트로 변환
    final payload = buildEchoRequest(message);

    // 서버에서 정한 (App id, 패킷 고유 id, 실제 데이터) 순서로 전송
    _client.send(1, 1, payload);

    // 전송 로그
    final envelopeBytes = buildEnvelope(1, 1, payload);
    _addLog(
      LogEntry(
        direction: PacketDirection.send,
        timestamp: DateTime.now(),
        appId: 1,
        messageId: 1,
        rawEnvelope: Uint8List.fromList(envelopeBytes),
        payload: payload,
        summary: message,
      ),
    );
  }

  void _showPacketDetail(LogEntry entry) {
    showDialog(
      context: context,
      builder:
          (ctx) => AlertDialog(
            key: const Key('packet_detail_dialog'),
            title: Text(
              '${entry.directionArrow} 패킷 상세 (${entry.formattedTime})',
            ),
            content: SizedBox(
              width: 500,
              child: SingleChildScrollView(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text('app_id: ${entry.appId}'),
                    Text('message_id: ${entry.messageId}'),
                    const Divider(),
                    const Text(
                      'HEX 덤프:',
                      style: TextStyle(fontWeight: FontWeight.bold),
                    ),
                    const SizedBox(height: 4),
                    Container(
                      padding: const EdgeInsets.all(8),
                      color: Colors.grey.shade100,
                      child: SelectableText(
                        _hexDump(entry.rawEnvelope),
                        style: const TextStyle(
                          fontFamily: 'monospace',
                          fontSize: 12,
                        ),
                      ),
                    ),
                    if (entry.payload != null) ...[
                      const Divider(),
                      const Text(
                        'Payload HEX:',
                        style: TextStyle(fontWeight: FontWeight.bold),
                      ),
                      const SizedBox(height: 4),
                      Container(
                        padding: const EdgeInsets.all(8),
                        color: Colors.grey.shade100,
                        child: SelectableText(
                          _hexDump(entry.payload!),
                          style: const TextStyle(
                            fontFamily: 'monospace',
                            fontSize: 12,
                          ),
                        ),
                      ),
                    ],
                    if (entry.isError && entry.payload != null) ...[
                      const Divider(),
                      const Text(
                        '에러 정보:',
                        style: TextStyle(fontWeight: FontWeight.bold),
                      ),
                      Builder(
                        builder: (_) {
                          final errResp = ErrorResponse(entry.payload!);
                          return Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text('code: ${errResp.code}'),
                              Text('message: ${errResp.message ?? ""}'),
                            ],
                          );
                        },
                      ),
                    ],
                  ],
                ),
              ),
            ),
            actions: [
              TextButton(
                key: const Key('packet_detail_close_button'),
                onPressed: () => Navigator.of(ctx).pop(),
                child: const Text('닫기'),
              ),
            ],
          ),
    );
  }

  String _hexDump(Uint8List data) {
    final sb = StringBuffer();
    for (var i = 0; i < data.length; i += 16) {
      final end = (i + 16 > data.length) ? data.length : i + 16;
      final hex = data
          .sublist(i, end)
          .map((b) => b.toRadixString(16).padLeft(2, '0'))
          .join(' ');
      sb.writeln('${i.toRadixString(16).padLeft(4, '0')}: $hex');
    }
    return sb.toString().trimRight();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          children: [
            // 상단 바: 서버 주소 + 연결 버튼 + 상태 인디케이터
            SizedBox(
              height: 56,
              child: Row(
                children: [
                  Expanded(
                    flex: 3,
                    child: TextField(
                      key: const Key('server_address_input'),
                      controller: _addrController,
                      decoration: const InputDecoration(
                        hintText: '서버 주소 (host:port)',
                        border: OutlineInputBorder(),
                        contentPadding: EdgeInsets.symmetric(
                          horizontal: 12,
                          vertical: 8,
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  ElevatedButton(
                    key: const Key('connect_button'),
                    onPressed: _toggleConnection,
                    child: Text(
                      _connState == TcpConnectionState.connected ? '해제' : '연결',
                    ),
                  ),
                  const SizedBox(width: 8),
                  Container(
                    key: const Key('connection_status_indicator'),
                    width: 12,
                    height: 12,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color:
                          _connState == TcpConnectionState.connected
                              ? const Color(0xFF4CAF50)
                              : const Color(0xFFF44336),
                    ),
                  ),
                ],
              ),
            ),

            const SizedBox(height: 8),

            // 앱 선택
            SizedBox(
              height: 48,
              child: DropdownButton<String>(
                key: const Key('app_selector'),
                value: _selectedApp,
                isExpanded: true,
                items: const [
                  DropdownMenuItem(
                    value: 'Echo',
                    child: Text('Echo (app_id=1)'),
                  ),
                ],
                onChanged: (val) {
                  if (val != null) setState(() => _selectedApp = val);
                },
              ),
            ),

            const SizedBox(height: 8),

            // 중앙: 앱별 테스트 위젯
            Expanded(flex: 6, child: _buildAppWidget()),

            const Divider(),

            // 하단: 송수신 로그
            Expanded(
              flex: 4,
              child: ListView.builder(
                key: const Key('log_list'),
                controller: _scrollController,
                itemCount: _logs.length,
                itemBuilder: (ctx, index) {
                  final entry = _logs[index];
                  return InkWell(
                    key: Key('log_item_$index'),
                    onTap: () => _showPacketDetail(entry),
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        vertical: 2,
                        horizontal: 4,
                      ),
                      child: Text(
                        '${entry.formattedTime} ${entry.directionArrow} '
                        'app=${entry.appId} msg=${entry.messageId} '
                        '${entry.payloadSummary}',
                        style: TextStyle(
                          fontFamily: 'monospace',
                          fontSize: 12,
                          color: entry.isError ? const Color(0xFFF44336) : null,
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
    );
  }

  Widget _buildAppWidget() {
    switch (_selectedApp) {
      case 'Echo':
        return EchoTestScreen(
          onSendEcho: _sendEcho,
          lastResponse: _lastEchoResponse,
        );
      default:
        return const Center(child: Text('앱을 선택하세요'));
    }
  }
}
