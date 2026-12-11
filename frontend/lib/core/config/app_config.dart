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
}
