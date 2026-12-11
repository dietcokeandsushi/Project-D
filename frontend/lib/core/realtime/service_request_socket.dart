import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:web_socket/web_socket.dart';

import '../config/app_config.dart';
import '../storage/token_storage.dart';

/// One change pushed by the server over WebSocket.
class ServiceRequestPush {
  const ServiceRequestPush({
    required this.type,
    required this.requestId,
    required this.status,
    required this.at,
  });

  factory ServiceRequestPush.fromJson(Map<String, dynamic> json) {
    return ServiceRequestPush(
      type: json['type']?.toString() ?? '',
      requestId: json['requestId']?.toString() ?? '',
      status: json['status']?.toString() ?? '',
      at: DateTime.tryParse(json['at']?.toString() ?? '') ?? DateTime.now(),
    );
  }

  final String type;
  final String requestId;
  final String status;
  final DateTime at;

  bool get isRequestChanged => type == 'service_request.changed';
}

/// Keeps one WebSocket open to the API and reconnects when it drops.
///
/// Tokens cannot travel in a WebSocket URL on the web, so the client
/// sends the token as the first message right after connecting. The
/// server accepts that first message as the login check.
class ServiceRequestSocket with WidgetsBindingObserver {
  ServiceRequestSocket({
    required this.tokenStorage,
    required this.onEvent,
    this.uri,
    this.onConnected,
  });

  final TokenStorage tokenStorage;
  final void Function(ServiceRequestPush event) onEvent;
  final Uri? uri;

  /// Called when this client just (re)connected, so the screen can reload
  /// once and catch changes missed while disconnected.
  final void Function()? onConnected;

  static const Duration _reconnectDelay = Duration(seconds: 3);

  WebSocket? _socket;
  StreamSubscription<WebSocketEvent>? _subscription;
  Timer? _reconnectTimer;
  bool _started = false;
  bool _closed = false;
  bool _appPaused = false;

  /// True while a connection is open.
  bool get isConnected => _socket != null;

  /// Opens the connection. Safe to call once.
  void start() {
    if (_started) {
      return;
    }
    _started = true;
    WidgetsBinding.instance.addObserver(this);
    unawaited(_connect());
  }

  /// Pauses or resumes the connection with the app lifecycle.
  void pause() {
    _appPaused = true;
    _disconnect();
  }

  /// Resumes after [pause].
  void resume() {
    if (!_started || _closed) {
      return;
    }
    _appPaused = false;
    if (_socket == null) {
      unawaited(_connect());
    }
  }

  /// Closes for good. Call from `dispose`.
  void stop() {
    _closed = true;
    _started = false;
    _reconnectTimer?.cancel();
    WidgetsBinding.instance.removeObserver(this);
    _disconnect();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (!_started || _closed) {
      return;
    }
    if (state != AppLifecycleState.resumed) {
      _appPaused = true;
      _disconnect();
    } else if (_appPaused) {
      _appPaused = false;
      unawaited(_connect());
    }
  }

  Future<void> _connect() async {
    if (_closed || _appPaused || _socket != null) {
      return;
    }
    final token = await tokenStorage.readToken();
    if (token == null || token.isEmpty || _closed || _appPaused) {
      _scheduleReconnect();
      return;
    }

    final target = uri ?? _eventsUriWithToken(token);
    WebSocket socket;
    try {
      socket = await WebSocket.connect(target);
    } catch (_) {
      _scheduleReconnect();
      return;
    }
    if (_closed || _appPaused) {
      unawaited(socket.close());
      return;
    }
    _socket = socket;
    // First message carries the login token for the server check.
    try {
      socket.sendText(jsonEncode({'token': token}));
    } catch (_) {
      _handleDrop();
      return;
    }

    _subscription = socket.events.listen(
      (event) {
        if (event is TextDataReceived) {
          _handleText(event.text);
        } else if (event is CloseReceived) {
          _handleDrop();
        }
      },
      onError: (_) => _handleDrop(),
      onDone: _handleDrop,
    );
    onConnected?.call();
  }

  Uri _eventsUriWithToken(String token) {
    // Browsers cannot set headers on WebSocket, and native clients use
    // the same path, so the token travels in the first message instead.
    // The URI itself stays clean; this helper only builds the address.
    return AppConfig.serviceRequestEventsUri;
  }

  void _handleText(String text) {
    if (text == 'ping' || text == 'pong') {
      return;
    }
    try {
      final decoded = jsonDecode(text);
      if (decoded is Map<String, dynamic>) {
        final push = ServiceRequestPush.fromJson(decoded);
        if (push.type == 'connected' || push.type == 'auth.failed') {
          if (push.type == 'auth.failed') {
            _handleDrop();
          }
          return;
        }
        onEvent(push);
      }
    } on FormatException {
      // Ignore malformed frames; the next REST load fixes the screen.
    }
  }

  void _handleDrop() {
    _disconnect();
    _scheduleReconnect();
  }

  void _disconnect() {
    final subscription = _subscription;
    _subscription = null;
    unawaited(subscription?.cancel());
    final socket = _socket;
    _socket = null;
    if (socket != null) {
      unawaited(socket.close());
    }
  }

  void _scheduleReconnect() {
    if (_closed || _appPaused || _reconnectTimer != null) {
      return;
    }
    _reconnectTimer = Timer(_reconnectDelay, () {
      _reconnectTimer = null;
      unawaited(_connect());
    });
  }
}
