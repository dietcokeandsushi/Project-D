import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import 'core/api/api_client.dart';
import 'core/config/app_config.dart';
import 'core/storage/token_storage.dart';
import 'core/theme/app_theme.dart';
import 'features/auth/data/auth_repository.dart';
import 'features/auth/presentation/login_page.dart';
import 'features/diagnose/data/diagnose_repository.dart';
import 'features/estimate/data/estimate_repository.dart';
import 'features/shop/data/shop_repository.dart';
import 'features/home/data/home_repository.dart';
import 'features/history/data/history_repository.dart';
import 'features/request/data/service_request_repository.dart';
import 'features/vehicle/data/vehicle_repository.dart';
import 'features/shell/presentation/main_shell.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  // Load the Thai font before the first frame, so no text is drawn with a
  // fallback font that has no Thai glyphs.
  await _loadThaiFont();

  final tokenStorage = TokenStorage();
  final apiClient = ApiClient(tokenStorage: tokenStorage);
  final authRepository = AuthRepository(apiClient, tokenStorage);
  final homeRepository = HomeRepository(apiClient);
  final diagnoseRepository = DiagnoseRepository(apiClient);
  final estimateRepository = EstimateRepository(apiClient);
  final shopRepository = ShopRepository(apiClient);
  final serviceRequestRepository = ServiceRequestRepository(apiClient, tokenStorage: tokenStorage);
  final historyRepository = HistoryRepository(apiClient);
  final vehicleRepository = VehicleRepository(apiClient);

  final hasSession = await tokenStorage.hasValidSession();

  runApp(
    VehicleAssistApp(
      authRepository: authRepository,
      homeRepository: homeRepository,
      diagnoseRepository: diagnoseRepository,
      estimateRepository: estimateRepository,
      shopRepository: shopRepository,
      serviceRequestRepository: serviceRequestRepository,
      historyRepository: historyRepository,
      vehicleRepository: vehicleRepository,
      initialLoggedIn: hasSession,
    ),
  );
}

class VehicleAssistApp extends StatefulWidget {
  const VehicleAssistApp({
    super.key,
    required this.authRepository,
    required this.homeRepository,
    required this.diagnoseRepository,
    required this.estimateRepository,
    required this.shopRepository,
    required this.serviceRequestRepository,
    required this.historyRepository,
    required this.vehicleRepository,
    required this.initialLoggedIn,
  });

  final AuthRepository authRepository;
  final HomeRepository homeRepository;
  final DiagnoseRepository diagnoseRepository;
  final EstimateRepository estimateRepository;
  final ShopRepository shopRepository;
  final ServiceRequestRepository serviceRequestRepository;
  final HistoryRepository historyRepository;
  final VehicleRepository vehicleRepository;
  final bool initialLoggedIn;

  @override
  State<VehicleAssistApp> createState() => _VehicleAssistAppState();
}

/// Loads the bundled fonts and waits until they are ready.
Future<void> _loadThaiFont() async {
  final sans = FontLoader('IBM Plex Sans Thai');
  for (final asset in const [
    'assets/fonts/IBMPlexSansThai-Regular.ttf',
    'assets/fonts/IBMPlexSansThai-Medium.ttf',
    'assets/fonts/IBMPlexSansThai-SemiBold.ttf',
    'assets/fonts/IBMPlexSansThai-Bold.ttf',
  ]) {
    sans.addFont(rootBundle.load(asset));
  }
  final mono = FontLoader('IBM Plex Mono');
  for (final asset in const [
    'assets/fonts/IBMPlexMono-Regular.ttf',
    'assets/fonts/IBMPlexMono-Medium.ttf',
  ]) {
    mono.addFont(rootBundle.load(asset));
  }
  await Future.wait([sans.load(), mono.load()]);
}

class _VehicleAssistAppState extends State<VehicleAssistApp> {
  late bool _isLoggedIn = widget.initialLoggedIn;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: AppConfig.appName,
      debugShowCheckedModeBanner: false,
      theme: buildAppTheme(),
      home: _isLoggedIn
          ? MainShell(
              homeRepository: widget.homeRepository,
              diagnoseRepository: widget.diagnoseRepository,
              estimateRepository: widget.estimateRepository,
              shopRepository: widget.shopRepository,
              serviceRequestRepository: widget.serviceRequestRepository,
              historyRepository: widget.historyRepository,
              vehicleRepository: widget.vehicleRepository,
              authRepository: widget.authRepository,
              onLoggedOut: () async {
                setState(() => _isLoggedIn = false);
              },
            )
          : LoginPage(
              authRepository: widget.authRepository,
              onLoggedIn: (_) async {
                setState(() => _isLoggedIn = true);
              },
            ),
    );
  }
}
