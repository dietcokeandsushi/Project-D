import '../../../core/api/api_client.dart';
import '../../../core/storage/token_storage.dart';

/// Session data of the logged-in user.
class AuthSession {
  const AuthSession({
    required this.fullName,
    required this.role,
    required this.expiresAt,
  });

  final String fullName;
  final String role;
  final DateTime expiresAt;
}

/// Calls the auth endpoints and stores the token.
class AuthRepository {
  AuthRepository(this._apiClient, this._tokenStorage);

  final ApiClient _apiClient;
  final TokenStorage _tokenStorage;

  /// Creates the account, then logs in with the same email and password.
  Future<AuthSession> register({
    required String email,
    required String password,
    required String fullName,
    required String phone,
    required String role,
  }) async {
    await _apiClient.post('/auth/register', body: {
      'email': email.trim(),
      'password': password,
      'fullName': fullName.trim(),
      'phone': phone.trim(),
      'role': role,
    });
    return login(email: email, password: password);
  }

  Future<AuthSession> login({required String email, required String password}) async {
    final body = await _apiClient.post(
      '/auth/login',
      body: {'email': email.trim(), 'password': password},
    );

    final user = body['user'] is Map ? Map<String, dynamic>.from(body['user'] as Map) : <String, dynamic>{};
    final token = body['accessToken']?.toString() ?? '';
    final expiresAt = DateTime.tryParse(body['expiresAt']?.toString() ?? '') ??
        DateTime.now().toUtc().add(const Duration(hours: 24));

    final fullName = user['fullName']?.toString() ?? '';
    final role = user['role']?.toString() ?? 'customer';

    await _tokenStorage.save(
      token: token,
      expiresAt: expiresAt,
      role: role,
      fullName: fullName,
    );

    return AuthSession(fullName: fullName, role: role, expiresAt: expiresAt);
  }

  Future<void> logout() {
    return _tokenStorage.clear();
  }

  Future<String> currentFullName() {
    return _tokenStorage.readFullName();
  }

  Future<String> currentRole() {
    return _tokenStorage.readRole();
  }
}
