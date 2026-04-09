// AI-NOTE-OWNER: TCP 연결 관리 클래스. dart:io Socket을 사용하여
// 서버와의 연결, 데이터 송수신, 연결 해제를 처리한다.

import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:dummy_client/tcp/packet.dart';

enum TcpConnectionState { disconnected, connecting, connected }

/// TCP 클라이언트. 연결 상태 관리 및 Envelope 단위 패킷 송수신을 담당한다.
class TcpClient {
  Socket? _socket;
  final PacketParser _parser = PacketParser();

  TcpConnectionState _state = TcpConnectionState.disconnected;
  TcpConnectionState get state => _state;

  /// 연결 상태 변경 스트림
  final _stateController = StreamController<TcpConnectionState>.broadcast();
  Stream<TcpConnectionState> get stateStream => _stateController.stream;

  /// 수신된 Envelope 바이트 스트림
  final _packetController = StreamController<Uint8List>.broadcast();
  Stream<Uint8List> get packetStream => _packetController.stream;

  StreamSubscription<Uint8List>? _subscription;

  /// 서버에 연결한다.
  Future<void> connect(String host, int port) async {
    if (_state != TcpConnectionState.disconnected) return;

    _state = TcpConnectionState.connecting;
    _stateController.add(_state);

    try {
      _socket = await Socket.connect(host, port,
          timeout: const Duration(seconds: 5));
      _state = TcpConnectionState.connected;
      _stateController.add(_state);

      _parser.reset();

      _subscription = _socket!.listen(
        (data) {
          final envelopes = _parser.feed(Uint8List.fromList(data));
          for (final envelope in envelopes) {
            _packetController.add(envelope);
          }
        },
        onError: (error) {
          _disconnect();
        },
        onDone: () {
          _disconnect();
        },
      );
    } catch (e) {
      _state = TcpConnectionState.disconnected;
      _stateController.add(_state);
      rethrow;
    }
  }

  /// 서버 연결을 해제한다.
  Future<void> disconnect() async {
    await _subscription?.cancel();
    _subscription = null;
    await _socket?.close();
    _socket = null;
    _parser.reset();

    if (_state != TcpConnectionState.disconnected) {
      _state = TcpConnectionState.disconnected;
      _stateController.add(_state);
    }
  }

  void _disconnect() {
    _subscription?.cancel();
    _subscription = null;
    _socket?.destroy();
    _socket = null;
    _parser.reset();

    if (_state != TcpConnectionState.disconnected) {
      _state = TcpConnectionState.disconnected;
      _stateController.add(_state);
    }
  }

  /// Envelope 패킷을 전송한다.
  void send(int appId, int messageId, Uint8List? payload) {
    if (_state != TcpConnectionState.connected || _socket == null) return;
    final wire = buildWirePacket(appId, messageId, payload);
    _socket!.add(wire);
  }

  /// AI-NOTE-OWNER: 테스트에서 수신 패킷을 시뮬레이션하기 위한 메서드.
  /// 실제 네트워크 없이 _onPacketReceived 경로를 검증할 수 있다.
  void injectPacketForTest(Uint8List envelopeBytes) {
    _packetController.add(envelopeBytes);
  }

  void dispose() {
    _subscription?.cancel();
    _socket?.destroy();
    _stateController.close();
    _packetController.close();
  }
}
