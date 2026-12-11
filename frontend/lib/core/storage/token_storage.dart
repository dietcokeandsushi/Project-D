import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Saves the session in the secure store of the device.
class TokenStorage {
  TokenStorage({FlutterSecureStorage? storage})
      : _storage = storage ?? const FlutterSecureStorage();

  static const String _tokenKey = 'accessToken';
  static const String _expiresKey = 'expiresAt';
  static const String _roleKey = 'role';
  static const String _nameKey = 'fullName';

  final FlutterSecureStorage _storage;

  Future<void> save({
    required String token,
    required DateTime expiresAt,
    required String role,
    required String fullName,
  }) async {
    await _storage.write(key: _tokenKey, value: token);
    await _storage.write(key: _expiresKey, value: expiresAt.toUtc().toIso8601String());
    await _storage.write(key: _roleKey, value: role);
    await _storage.write(key: _nameKey, value: fullName);
  }

  /// Returns the token when it exists and has not expired.
  Future<String?> readToken() async {
    final rawExpiresAt = await _storage.read(key: _expiresKey);
    if (rawExpiresAt == null) {
      return null;
    }

    final expiresAt = DateTime.tryParse(rawExpiresAt);
    if (expiresAt == null || expiresAt.isBefore(DateTime.now().toUtc())) {
      await clear();
      return null;
    }
    return _storage.read(key: _tokenKey);
  }

  Future<bool> hasValidSession() async {
    final token = await readToken();
    return token != null && token.isNotEmpty;
  }

  Future<String> readRole() async {
    return await _storage.read(key: _roleKey) ?? 'customer';
  }

  Future<String> readFullName() async {
    return await _storage.read(key: _nameKey) ?? '';
  }

  Future<void> clear() async {
    await _storage.delete(key: _tokenKey);
    await _storage.delete(key: _expiresKey);
    await _storage.delete(key: _roleKey);
    await _storage.delete(key: _nameKey);
  }
}
