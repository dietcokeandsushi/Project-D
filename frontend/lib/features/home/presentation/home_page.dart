import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../../auth/data/auth_repository.dart';
import '../../diagnose/data/diagnose_repository.dart';
import '../../diagnose/presentation/diagnose_page.dart';
import '../../estimate/data/estimate_repository.dart';
import '../../estimate/presentation/price_estimate_page.dart';
import '../../history/data/history_repository.dart';
import '../../request/data/service_request_repository.dart';
import '../../request/presentation/my_requests_page.dart';
import '../../request/presentation/request_form_page.dart';
import '../../request/presentation/shop_requests_page.dart';
import '../../shop/data/shop_repository.dart';
import '../../shop/presentation/my_shop_page.dart';
import '../../shop/presentation/shop_card.dart';
import '../../shop/presentation/shop_detail_page.dart';
import '../../vehicle/data/vehicle_repository.dart';
import '../../vehicle/presentation/my_vehicles_page.dart';
import '../data/home_repository.dart';

/// Home tab: emergency call, shortcuts, the chosen vehicle and a shop preview.
class HomePage extends StatefulWidget {
  const HomePage({
    super.key,
    required this.homeRepository,
    required this.diagnoseRepository,
    required this.estimateRepository,
    required this.shopRepository,
    required this.serviceRequestRepository,
    required this.vehicleRepository,
    required this.historyRepository,
    required this.authRepository,
    required this.onOpenTab,
  });

  final HomeRepository homeRepository;
  final DiagnoseRepository diagnoseRepository;
  final EstimateRepository estimateRepository;
  final ShopRepository shopRepository;
  final ServiceRequestRepository serviceRequestRepository;
  final VehicleRepository vehicleRepository;
  final HistoryRepository historyRepository;
  final AuthRepository authRepository;

  /// Switches the shell to another tab (1 = shops, 2 = history, 3 = profile).
  final ValueChanged<int> onOpenTab;

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  List<ShopSummary> _shops = const [];
  List<SymptomSummary> _symptoms = const [];
  List<VehicleItem> _vehicles = const [];
  List<MaintenanceReminder> _reminders = const [];
  String _fullName = '';
  String _role = 'customer';
  bool _isLoading = true;
  String? _errorMessage;

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// Loads the profile, the symptoms, the vehicle summary and a shop preview.
  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    try {
      final results = await Future.wait([
        widget.homeRepository.fetchSymptoms(),
        widget.authRepository.currentFullName(),
        widget.authRepository.currentRole(),
      ]);
      if (!mounted) {
        return;
      }
      setState(() {
        _symptoms = results[0] as List<SymptomSummary>;
        _fullName = results[1] as String;
        _role = results[2] as String;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _errorMessage = error.message);
    }

    await _loadVehicleSummary();
    await _loadShopPreview();
    if (mounted) {
      setState(() => _isLoading = false);
    }
  }

  /// Loads the first vehicle and its next maintenance reminder.
  /// This block is optional: a failure keeps the rest of the screen.
  Future<void> _loadVehicleSummary() async {
    try {
      final vehicles = await widget.vehicleRepository.fetchMine();
      final reminders = await widget.historyRepository.fetchReminders();
      if (!mounted) {
        return;
      }
      setState(() {
        _vehicles = vehicles;
        _reminders = reminders;
      });
    } on ApiException {
      // Keep the screen even when this part fails.
    }
  }

  /// Loads three shops for the preview block.
  Future<void> _loadShopPreview() async {
    try {
      final page = await widget.homeRepository.fetchShops(page: 1, pageSize: 3);
      if (!mounted) {
        return;
      }
      setState(() => _shops = page.items);
    } on ApiException {
      // Keep the screen even when this part fails.
    }
  }

  /// The most urgent reminder of one vehicle, if there is one.
  MaintenanceReminder? _nextReminderFor(String vehicleId) {
    for (final reminder in _reminders) {
      if (reminder.vehicleId == vehicleId) {
        return reminder;
      }
    }
    return null;
  }

  void _openDiagnose({String? symptomId}) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => DiagnosePage(
          diagnoseRepository: widget.diagnoseRepository,
          initialSymptomId: symptomId,
        ),
      ),
    );
  }

  void _openPriceEstimate() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => PriceEstimatePage(
          estimateRepository: widget.estimateRepository,
        ),
      ),
    );
  }

  Future<void> _openRequestForm() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => RequestFormPage(
          repository: widget.serviceRequestRepository,
          vehicleRepository: widget.vehicleRepository,
          estimateRepository: widget.estimateRepository,
        ),
      ),
    );
  }

  Future<void> _openMyRequests() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => MyRequestsPage(
          repository: widget.serviceRequestRepository,
          vehicleRepository: widget.vehicleRepository,
          estimateRepository: widget.estimateRepository,
        ),
      ),
    );
  }

  Future<void> _openShopRequests() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ShopRequestsPage(repository: widget.serviceRequestRepository),
      ),
    );
  }

  Future<void> _openMyShop() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => MyShopPage(shopRepository: widget.shopRepository),
      ),
    );
  }

  void _openMyVehicles() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => MyVehiclesPage(repository: widget.vehicleRepository),
      ),
    );
  }

  void _openShopDetail(ShopSummary shop) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ShopDetailPage(
          shopRepository: widget.shopRepository,
          shopId: shop.id,
          shopName: shop.name,
        ),
      ),
    );
  }

  Future<void> _openHistoryTab() async {
    widget.onOpenTab(2);
  }

  String get _roleText {
    switch (_role) {
      case 'shopOwner':
        return 'เจ้าของอู่ซ่อม';
      case 'admin':
        return 'ผู้ดูแลระบบ';
      default:
        return 'ผู้ใช้บริการ';
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(_fullName.isEmpty ? 'สวัสดี' : 'สวัสดี, $_fullName'),
            Text(_roleText, style: Theme.of(context).textTheme.bodySmall),
          ],
        ),
        actions: [
          IconButton(
            tooltip: 'โปรไฟล์',
            onPressed: () => widget.onOpenTab(3),
            icon: const Icon(Icons.person_outline_rounded),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.lg,
            AppSpacing.md,
            AppSpacing.lg,
            AppSpacing.section,
          ),
          children: [
            _SosCard(onCall: _openRequestForm),
            const SizedBox(height: AppSpacing.md),
            Row(
              children: [
                Expanded(
                  child: _QuickAction(
                    icon: Icons.directions_car_rounded,
                    label: 'รถของฉัน',
                    onTap: _openMyVehicles,
                  ),
                ),
                const SizedBox(width: AppSpacing.sm),
                Expanded(
                  child: _QuickAction(
                    icon: Icons.receipt_long_rounded,
                    label: 'คำขอของฉัน',
                    onTap: _openMyRequests,
                  ),
                ),
                const SizedBox(width: AppSpacing.sm),
                Expanded(
                  child: _QuickAction(
                    icon: Icons.history_rounded,
                    label: 'ประวัติซ่อม',
                    onTap: _openHistoryTab,
                  ),
                ),
              ],
            ),
            if (_vehicles.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.xl),
              _SectionTitle(
                title: 'รถที่เลือกใช้งาน',
                subtitle: 'แตะเพื่อดูประวัติและแจ้งเตือนของรถคันนี้',
              ),
              const SizedBox(height: AppSpacing.sm),
              _VehicleSummaryCard(
                vehicle: _vehicles.first,
                reminder: _nextReminderFor(_vehicles.first.id),
                onTap: _openHistoryTab,
              ),
            ],
            if (_role == 'shopOwner') ...[
              const SizedBox(height: AppSpacing.xl),
              _SectionTitle(
                title: 'สำหรับเจ้าของอู่',
                subtitle: 'ดูงานที่ลูกค้าส่งเข้ามาและจัดการข้อมูลร้าน',
              ),
              const SizedBox(height: AppSpacing.sm),
              OutlinedButton.icon(
                onPressed: _openShopRequests,
                icon: const Icon(Icons.build_rounded, size: 18),
                label: const Text('งานสำหรับอู่ / รับงาน'),
              ),
              const SizedBox(height: AppSpacing.sm),
              OutlinedButton.icon(
                onPressed: _openMyShop,
                icon: const Icon(Icons.storefront_rounded, size: 18),
                label: const Text('ร้านของฉัน'),
              ),
            ],
            const SizedBox(height: AppSpacing.xl),
            _SectionTitle(
              title: 'วิเคราะห์อาการเบื้องต้น',
              subtitle: 'เลือกอาการที่ตรงกับรถคุณ แล้วดูสาเหตุที่เป็นไปได้',
            ),
            const SizedBox(height: AppSpacing.md),
            if (_symptoms.isEmpty)
              _isLoading
                  ? const LoadingView(message: 'กำลังโหลดข้อมูล')
                  : const EmptyView(message: 'ยังไม่มีข้อมูลอาการในระบบ')
            else
              Wrap(
                spacing: AppSpacing.sm,
                runSpacing: AppSpacing.sm,
                children: _symptoms
                    .map(
                      (symptom) => _SymptomCard(
                        symptom: symptom,
                        onTap: () => _openDiagnose(symptomId: symptom.id),
                      ),
                    )
                    .toList(),
              ),
            if (_symptoms.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.md),
              OutlinedButton.icon(
                onPressed: () => _openDiagnose(),
                icon: const Icon(Icons.troubleshoot_rounded, size: 18),
                label: const Text('เปิดหน้าวิเคราะห์อาการ'),
              ),
            ],
            const SizedBox(height: AppSpacing.sm),
            OutlinedButton.icon(
              onPressed: _openPriceEstimate,
              icon: const Icon(Icons.price_check_rounded, size: 18),
              label: const Text('ดูราคากลางงานซ่อม'),
            ),
            const SizedBox(height: AppSpacing.xl),
            Row(
              children: [
                Expanded(
                  child: _SectionTitle(
                    title: 'อู่แนะนำ',
                    subtitle: 'ร้านที่เปิดรับซ่อมตอนนี้',
                  ),
                ),
                TextButton(
                  onPressed: () => widget.onOpenTab(1),
                  child: const Text('ดูทั้งหมด'),
                ),
              ],
            ),
            const SizedBox(height: AppSpacing.sm),
            if (_errorMessage != null)
              ErrorView(message: _errorMessage!, onRetry: _load)
            else if (_isLoading && _shops.isEmpty)
              const Padding(
                padding: EdgeInsets.symmetric(vertical: AppSpacing.xl),
                child: LoadingView(message: 'กำลังโหลดข้อมูล'),
              )
            else if (_shops.isEmpty)
              const EmptyView(message: 'ยังไม่มีอู่ในระบบ')
            else
              ..._shops.map(
                (shop) => Padding(
                  padding: const EdgeInsets.only(bottom: AppSpacing.md),
                  child: ShopCard(
                    shop: shop,
                    onTap: () => _openShopDetail(shop),
                    onCall: () => _openShopDetail(shop),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// The emergency card at the top of the home screen.
class _SosCard extends StatelessWidget {
  const _SosCard({required this.onCall});

  final VoidCallback onCall;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Container(
      padding: const EdgeInsets.all(AppSpacing.lg),
      decoration: BoxDecoration(
        color: AppColors.primaryContainer,
        borderRadius: BorderRadius.circular(AppRadius.card),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              const Icon(Icons.emergency_share_rounded, size: 18, color: AppColors.onPrimaryContainer),
              const SizedBox(width: AppSpacing.xs + 2),
              Text(
                'บริการฉุกเฉิน 24 ชั่วโมง',
                style: textTheme.bodySmall?.copyWith(color: AppColors.onPrimaryContainer),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.sm),
          Text(
            'รถเสียกลางทาง?\nเรียกช่างทันที',
            style: textTheme.headlineMedium?.copyWith(color: Colors.white),
          ),
          const SizedBox(height: AppSpacing.sm),
          Text(
            'ส่งพิกัดให้ช่างรถยนต์และรถจักรยานยนต์ใกล้คุณ อู่ที่ว่างจะรับงานและแจ้งความคืบหน้าให้คุณ',
            style: textTheme.bodyMedium?.copyWith(color: AppColors.onPrimaryContainer),
          ),
          const SizedBox(height: AppSpacing.md),
          FilledButton.icon(
            onPressed: onCall,
            style: FilledButton.styleFrom(
              backgroundColor: AppColors.surface,
              foregroundColor: AppColors.accent,
            ),
            icon: const Icon(Icons.sos_rounded, size: 18),
            label: const Text('ส่งพิกัดเรียกช่างฉุกเฉิน'),
          ),
        ],
      ),
    );
  }
}

/// One short pill shortcut under the emergency card.
class _QuickAction extends StatelessWidget {
  const _QuickAction({
    required this.icon,
    required this.label,
    required this.onTap,
  });

  final IconData icon;
  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Material(
      color: AppColors.surface,
      shape: StadiumBorder(side: BorderSide(color: AppColors.divider)),
      child: InkWell(
        onTap: onTap,
        customBorder: const StadiumBorder(),
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm + 2, horizontal: AppSpacing.xs),
          child: Column(
            children: [
              Icon(icon, size: 20, color: AppColors.accent),
              const SizedBox(height: 2),
              Text(label, style: textTheme.bodySmall?.copyWith(color: AppColors.textPrimary)),
            ],
          ),
        ),
      ),
    );
  }
}

/// The vehicle the customer uses, with its next maintenance reminder.
class _VehicleSummaryCard extends StatelessWidget {
  const _VehicleSummaryCard({
    required this.vehicle,
    required this.reminder,
    required this.onTap,
  });

  final VehicleItem vehicle;
  final MaintenanceReminder? reminder;
  final VoidCallback onTap;

  bool get _isUrgent =>
      reminder != null && (reminder!.status == 'overdue' || reminder!.status == 'dueSoon');

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    final isMotorcycle = vehicle.vehicleType == 'motorcycle';

    return Material(
      color: AppColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.card),
        side: const BorderSide(color: AppColors.divider),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.card),
        child: Padding(
          padding: const EdgeInsets.all(AppSpacing.lg),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Container(
                    width: 44,
                    height: 44,
                    decoration: const BoxDecoration(
                      shape: BoxShape.circle,
                      color: AppColors.surfaceContainer,
                    ),
                    child: Icon(
                      isMotorcycle ? Icons.two_wheeler_rounded : Icons.directions_car_rounded,
                      color: AppColors.accent,
                      size: 22,
                    ),
                  ),
                  const SizedBox(width: AppSpacing.md),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(vehicle.title, style: textTheme.titleLarge),
                        Text(
                          vehicle.plateNumber.trim().isEmpty ? vehicle.vehicleTypeText : vehicle.plateNumber,
                          style: const TextStyle(
                            fontFamily: 'IBM Plex Mono',
                            fontSize: 12,
                            color: AppColors.textSecondary,
                          ),
                        ),
                      ],
                    ),
                  ),
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: AppSpacing.sm + 2, vertical: AppSpacing.xs),
                    decoration: BoxDecoration(
                      color: _isUrgent ? AppColors.errorContainer : AppColors.secondaryContainer,
                      borderRadius: BorderRadius.circular(AppRadius.pill),
                    ),
                    child: Text(
                      reminder?.statusText ?? 'พร้อมใช้งาน',
                      style: textTheme.bodySmall?.copyWith(
                        color: _isUrgent ? const Color(0xFF93000A) : AppColors.onSecondaryContainer,
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: AppSpacing.md),
              const Divider(height: 1, color: AppColors.divider),
              const SizedBox(height: AppSpacing.sm),
              Row(
                children: [
                  Expanded(child: Text('เลขไมล์ ${vehicle.mileageText}', style: textTheme.bodySmall)),
                  if (reminder?.dueAt != null)
                    Text(
                      'กำหนด ${reminder!.dueText.replaceFirst("กำหนด ", "")}',
                      style: textTheme.bodySmall?.copyWith(
                        color: _isUrgent ? AppColors.danger : AppColors.success,
                      ),
                    ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _SectionTitle extends StatelessWidget {
  const _SectionTitle({required this.title, required this.subtitle});

  final String title;
  final String subtitle;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, style: textTheme.titleMedium),
        const SizedBox(height: AppSpacing.xs),
        Text(subtitle, style: textTheme.bodySmall),
      ],
    );
  }
}

class _SymptomCard extends StatelessWidget {
  const _SymptomCard({required this.symptom, required this.onTap});

  final SymptomSummary symptom;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(AppRadius.md),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md, vertical: AppSpacing.sm),
        decoration: BoxDecoration(
          color: AppColors.surface,
          borderRadius: BorderRadius.circular(AppRadius.md),
          border: Border.all(color: AppColors.divider),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(symptom.title, style: textTheme.bodyMedium),
            const SizedBox(height: 2),
            Text(symptom.categoryText, style: textTheme.bodySmall),
          ],
        ),
      ),
    );
  }
}
