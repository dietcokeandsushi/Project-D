import 'package:flutter/material.dart';

import '../../../core/theme/app_theme.dart';
import '../../auth/data/auth_repository.dart';
import '../../auth/presentation/profile_page.dart';
import '../../diagnose/data/diagnose_repository.dart';
import '../../estimate/data/estimate_repository.dart';
import '../../history/data/history_repository.dart';
import '../../history/presentation/history_page.dart';
import '../../request/data/service_request_repository.dart';
import '../../shop/data/shop_repository.dart';
import '../../shop/presentation/shop_list_page.dart';
import '../../vehicle/data/vehicle_repository.dart';
import '../../home/data/home_repository.dart';
import '../../home/presentation/home_page.dart';

/// One tab of the main shell.
class _Tab {
  const _Tab({required this.label, required this.icon, required this.selectedIcon});

  final String label;
  final IconData icon;
  final IconData selectedIcon;
}

const List<_Tab> _tabs = [
  _Tab(label: 'หน้าหลัก', icon: Icons.home_outlined, selectedIcon: Icons.home_rounded),
  _Tab(label: 'อู่ซ่อม', icon: Icons.storefront_outlined, selectedIcon: Icons.storefront_rounded),
  _Tab(label: 'ประวัติ', icon: Icons.history_outlined, selectedIcon: Icons.history_rounded),
  _Tab(label: 'โปรไฟล์', icon: Icons.person_outline_rounded, selectedIcon: Icons.person_rounded),
];

/// The logged-in shell: home, shop list, repair history and profile as tabs.
class MainShell extends StatefulWidget {
  const MainShell({
    super.key,
    required this.authRepository,
    required this.homeRepository,
    required this.diagnoseRepository,
    required this.estimateRepository,
    required this.shopRepository,
    required this.serviceRequestRepository,
    required this.historyRepository,
    required this.vehicleRepository,
    required this.onLoggedOut,
  });

  final AuthRepository authRepository;
  final HomeRepository homeRepository;
  final DiagnoseRepository diagnoseRepository;
  final EstimateRepository estimateRepository;
  final ShopRepository shopRepository;
  final ServiceRequestRepository serviceRequestRepository;
  final HistoryRepository historyRepository;
  final VehicleRepository vehicleRepository;
  final Future<void> Function() onLoggedOut;

  @override
  State<MainShell> createState() => _MainShellState();
}

class _MainShellState extends State<MainShell> {
  int _index = 0;
  final List<Widget?> _pages = List<Widget?>.filled(4, null);

  /// Builds a tab the first time it is shown, so a tab only loads its data
  /// when the customer opens it.
  List<Widget> _buildPages() {
    return List<Widget>.generate(4, (index) {
      if (index == _index) {
        return _pages[index] ??= _buildPage(index);
      }
      return _pages[index] ?? const SizedBox.shrink();
    });
  }

  Widget _buildPage(int index) {
    switch (index) {
      case 1:
        return ShopListPage(
          homeRepository: widget.homeRepository,
          shopRepository: widget.shopRepository,
        );
      case 2:
        return HistoryPage(
          repository: widget.historyRepository,
          requestRepository: widget.serviceRequestRepository,
        );
      case 3:
        return ProfilePage(
          authRepository: widget.authRepository,
          onLoggedOut: widget.onLoggedOut,
        );
      default:
        return HomePage(
      homeRepository: widget.homeRepository,
      diagnoseRepository: widget.diagnoseRepository,
      estimateRepository: widget.estimateRepository,
      shopRepository: widget.shopRepository,
      serviceRequestRepository: widget.serviceRequestRepository,
      vehicleRepository: widget.vehicleRepository,
      historyRepository: widget.historyRepository,
      authRepository: widget.authRepository,
      onOpenTab: (index) => setState(() => _index = index),
        );
    }
  }

  @override
  Widget build(BuildContext context) {
    final body = IndexedStack(index: _index, children: _buildPages());
    final isWide = MediaQuery.sizeOf(context).width >= 900;

    if (isWide) {
      return Scaffold(
        body: Row(
          children: [
            NavigationRail(
              selectedIndex: _index,
              onDestinationSelected: (index) => setState(() => _index = index),
              labelType: NavigationRailLabelType.all,
              backgroundColor: AppColors.surface,
              indicatorColor: AppColors.accentSoft,
              destinations: _tabs
                  .map(
                    (tab) => NavigationRailDestination(
                      icon: Icon(tab.icon),
                      selectedIcon: Icon(tab.selectedIcon, color: AppColors.accent),
                      label: Text(tab.label),
                    ),
                  )
                  .toList(),
            ),
            const VerticalDivider(width: 1),
            Expanded(child: body),
          ],
        ),
      );
    }

    return Scaffold(
      body: body,
      bottomNavigationBar: NavigationBar(
        selectedIndex: _index,
        onDestinationSelected: (index) => setState(() => _index = index),
        backgroundColor: AppColors.surface,
        indicatorColor: AppColors.accentSoft,
        destinations: _tabs
            .map(
              (tab) => NavigationDestination(
                icon: Icon(tab.icon),
                selectedIcon: Icon(tab.selectedIcon, color: AppColors.accent),
                label: tab.label,
              ),
            )
            .toList(),
      ),
    );
  }
}
