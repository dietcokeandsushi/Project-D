/// Settings the app reads at start.
///
/// Change the API address with:
///   flutter run --dart-define=API_BASE_URL=http://10.0.2.2:8080/api/v1
class AppConfig {
  const AppConfig._();

  static const String appName = 'Vehicle Assist';

  static const String apiBaseUrl = String.fromEnvironment(
    'API_BASE_URL',
    defaultValue: 'http://127.0.0.1:8080/api/v1',
  );

  static const int defaultPageSize = 20;

  /// Full address of a file path the API returned, e.g. `/uploads/a.jpg`.
  static String mediaUrl(String path) {
    if (path.isEmpty) {
      return '';
    }
    if (path.startsWith('http://') || path.startsWith('https://')) {
      return path;
    }
    return '$apiBaseUrl$path';
  }

  /// WebSocket address derived from [apiBaseUrl]
  /// (http -> ws, https -> wss, then append the events path).
  static Uri get serviceRequestEventsUri {
    final base = Uri.parse(apiBaseUrl);
    final scheme = base.scheme == 'https' ? 'wss' : 'ws';
    final path = base.path.endsWith('/')
        ? '${base.path}service-requests/events'
        : '${base.path}/service-requests/events';
    return base.replace(scheme: scheme, path: path);
  }
}
