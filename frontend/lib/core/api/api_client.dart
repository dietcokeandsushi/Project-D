import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

import '../config/app_config.dart';
import '../storage/token_storage.dart';
import 'api_exception.dart';

/// Small HTTP client for the Vehicle Assist API.
class ApiClient {
  ApiClient({required TokenStorage tokenStorage, http.Client? httpClient})
      : _tokenStorage = tokenStorage,
        _httpClient = httpClient ?? http.Client();

  static const Duration _timeout = Duration(seconds: 20);

  final TokenStorage _tokenStorage;
  final http.Client _httpClient;

  Future<Map<String, dynamic>> get(String path, {Map<String, String>? query}) {
    return _send('GET', path, query: query);
  }

  Future<Map<String, dynamic>> post(String path, {Map<String, dynamic>? body}) {
    return _send('POST', path, body: body);
  }

  Future<Map<String, dynamic>> put(String path, {Map<String, dynamic>? body}) {
    return _send('PUT', path, body: body);
  }

  /// Sends one file as multipart/form-data under the field [field].
  Future<Map<String, dynamic>> postFile(
    String path, {
    required List<int> bytes,
    required String filename,
    String field = 'file',
  }) async {
    final uri = Uri.parse('${AppConfig.apiBaseUrl}$path');
    final request = http.MultipartRequest('POST', uri)
      ..headers['Accept'] = 'application/json'
      ..files.add(http.MultipartFile.fromBytes(field, bytes, filename: filename));

    final token = await _tokenStorage.readToken();
    if (token != null && token.isNotEmpty) {
      request.headers['Authorization'] = 'Bearer $token';
    }

    http.Response response;
    try {
      final streamed = await _httpClient.send(request).timeout(_timeout);
      response = await http.Response.fromStream(streamed).timeout(_timeout);
    } on TimeoutException {
      throw ApiException.network('การเชื่อมต่อใช้เวลานานเกินไป กรุณาลองใหม่');
    } catch (_) {
      throw ApiException.network('เชื่อมต่อเซิร์ฟเวอร์ไม่ได้ กรุณาตรวจว่า API เปิดอยู่');
    }

    final decoded = _decodeBody(utf8.decode(response.bodyBytes, allowMalformed: true));
    if (response.statusCode == 401) {
      await _tokenStorage.clear();
      throw ApiException.fromProblem(response.statusCode, decoded);
    }
    if (response.statusCode >= 400) {
      throw ApiException.fromProblem(response.statusCode, decoded);
    }
    return decoded;
  }

  Future<void> delete(String path) async {
    await _send('DELETE', path);
  }

  Future<Map<String, dynamic>> _send(
    String method,
    String path, {
    Map<String, String>? query,
    Map<String, dynamic>? body,
  }) async {
    final uri = Uri.parse('${AppConfig.apiBaseUrl}$path').replace(queryParameters: query);
    final request = http.Request(method, uri)
      ..headers['Content-Type'] = 'application/json'
      ..headers['Accept'] = 'application/json';

    final token = await _tokenStorage.readToken();
    if (token != null && token.isNotEmpty) {
      request.headers['Authorization'] = 'Bearer $token';
    }
    if (body != null) {
      request.body = jsonEncode(body);
    }

    http.Response response;
    try {
      final streamed = await _httpClient.send(request).timeout(_timeout);
      response = await http.Response.fromStream(streamed).timeout(_timeout);
    } on TimeoutException {
      throw ApiException.network('การเชื่อมต่อใช้เวลานานเกินไป กรุณาลองใหม่');
    } catch (_) {
      throw ApiException.network('เชื่อมต่อเซิร์ฟเวอร์ไม่ได้ กรุณาตรวจว่า API เปิดอยู่');
    }

    // Always read the body as UTF-8: an error response may not name a charset,
    // and the http package then falls back to latin1 and breaks Thai text.
    final decoded = _decodeBody(utf8.decode(response.bodyBytes, allowMalformed: true));

    if (response.statusCode == 401) {
      await _tokenStorage.clear();
      throw ApiException.fromProblem(response.statusCode, decoded);
    }
    if (response.statusCode >= 400) {
      throw ApiException.fromProblem(response.statusCode, decoded);
    }
    return decoded;
  }

  Map<String, dynamic> _decodeBody(String rawBody) {
    if (rawBody.trim().isEmpty) {
      return <String, dynamic>{};
    }
    try {
      final decoded = jsonDecode(rawBody);
      if (decoded is Map<String, dynamic>) {
        return decoded;
      }
      return <String, dynamic>{};
    } on FormatException {
      return <String, dynamic>{};
    }
  }
}
