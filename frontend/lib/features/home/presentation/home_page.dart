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
import '../../history/presentation/history_page.dart';
import '../../request/data/service_request_repository.dart';
import '../../request/presentation/my_requests_page.dart';
import '../../request/presentation/request_form_page.dart';
import '../../request/presentation/shop_requests_page.dart';
import '../../auth/presentation/profile_page.dart';
import '../../vehicle/data/vehicle_repository.dart';
import '../../vehicle/presentation/my_vehicles_page.dart';
import '../../shop/data/shop_repository.dart';
import '../../shop/presentation/my_shop_page.dart';
import '../../shop/presentation/shop_detail_page.dart';
import '../data/home_repository.dart';

/// Home screen: greeting, shop search, symptom entry and shop list.
class HomePage extends StatefulWidget {
  const HomePage({
    super.key,
    required this.homeRepository,
    required this.diagnoseRepository,
    required this.estimateRepository,
    required this.shopRepository,
    required this.serviceRequestRepository,
    required this.historyRepository,
    required this.vehicleRepository,
    required this.authRepository,
    required this.onLoggedOut,
  });

  final HomeRepository homeRepository;
  final DiagnoseRepository diagnoseRepository;
  final EstimateRepository estimateRepository;
  final ShopRepository shopRepository;
  final ServiceRequestRepository serviceRequestRepository;
  final HistoryRepository historyRepository;
  final VehicleRepository vehicleRepository;
  final AuthRepository authRepository;
  final Future<void> Function() onLoggedOut;

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  final TextEditingController _searchController = TextEditingController();

  List<ShopSummary> _shops = const [];
  List<SymptomSummary> _symptoms = const [];
  List<String> _provinces = const [];
  String _fullName = '';
  String _role = 'customer';
  List<VehicleItem> _vehicles = const [];
  List<MaintenanceReminder> _reminders = const [];
  String _appliedQuery = '';
  String? _province;
  String _queueStatus = '';
  String _openFilter = '';
  int _page = 1;
  int _totalShops = 0;
  bool _isLoading = true;
  bool _isLoadingMore = false;
  String? _errorMessage;
  /// Updated for every shop request, so a slow old answer cannot replace a new one.
  int _shopRequestId = 0;

  bool get _hasMore => _shops.length < _totalShops;
  bool get _hasFilter =>
      _appliedQuery.isNotEmpty ||
      _province != null ||
      _queueStatus.isNotEmpty ||
      _openFilter.isNotEmpty;

  bool? get _isOpenFilter {
    if (_openFilter == 'open') {
      return true;
    }
    if (_openFilter == 'closed') {
      return false;
    }
    return null;
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  /// Loads the profile, the symptom list and the first shop page.
  /// Pull-to-refresh and the retry button use this.
  Future<void> _load() async {
    try {
      final results = await Future.wait([
        widget.homeRepository.fetchSymptoms(),
        widget.authRepository.currentFullName(),
        widget.authRepository.currentRole(),
        _provinces.isEmpty
            ? widget.homeRepository.fetchProvinces()
            : Future<List<String>>.value(_provinces),
      ]);

      if (!mounted) {
        return;
      }
      setState(() {
        _symptoms = results[0] as List<SymptomSummary>;
        _fullName = results[1] as String;
        _role = results[2] as String;
        _provinces = results[3] as List<String>;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _errorMessage = error.message);
    }

    await _loadVehicleSummary();
    await _loadShops();
  }

  /// Loads the first vehicle and its next maintenance reminder.
  /// This block is optional: a failure keeps the rest of the home screen.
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
      // Keep the home screen even when this part fails.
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

  /// Loads only the shop list with the current filters.
  Future<void> _loadShops() async {
    final requestId = ++_shopRequestId;
    setState(() {
      _isLoading = true;
      _isLoadingMore = false;
      _errorMessage = null;
    });

    try {
      final shopPage = await widget.homeRepository.fetchShops(
        query: _appliedQuery,
        province: _province ?? '',
        isOpen: _isOpenFilter,
        queueStatus: _queueStatus,
        page: 1,
      );

      // A newer request already started: drop this answer.
      if (!mounted || requestId != _shopRequestId) {
        return;
      }
      setState(() {
        _shops = shopPage.items;
        _totalShops = shopPage.totalCount;
        _page = 1;
        _isLoading = false;
      });
    } on ApiException catch (error) {
      if (!mounted || requestId != _shopRequestId) {
        return;
      }
      setState(() {
        _isLoading = false;
        _errorMessage = error.message;
      });
    }
  }

  /// Loads the next page of shops and adds it to the current list.
  Future<void> _loadMore() async {
    if (_isLoadingMore || !_hasMore) {
      return;
    }
    final requestId = _shopRequestId;
    final nextPage = _page + 1;
    setState(() => _isLoadingMore = true);

    try {
      final next = await widget.homeRepository.fetchShops(
        query: _appliedQuery,
        province: _province ?? '',
        isOpen: _isOpenFilter,
        queueStatus: _queueStatus,
        page: nextPage,
      );
      if (!mounted || requestId != _shopRequestId) {
        return;
      }
      setState(() {
        _page = nextPage;
        _shops = [..._shops, ...next.items];
        _totalShops = next.totalCount;
        _isLoadingMore = false;
      });
    } on ApiException catch (error) {
      if (!mounted || requestId != _shopRequestId) {
        return;
      }
      setState(() => _isLoadingMore = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(error.message)),
      );
    }
  }

  Future<void> _search(String value) async {
    _appliedQuery = value.trim();
    await _loadShops();
  }

  Future<void> _setProvince(String? province) async {
    setState(() => _province = province == null || province.isEmpty ? null : province);
    await _loadShops();
  }

  Future<void> _setQueueStatus(String status) async {
    setState(() => _queueStatus = status);
    await _loadShops();
  }

  Future<void> _setOpenFilter(String value) async {
    setState(() => _openFilter = value);
    await _loadShops();
  }

  /// Clears the search text and all filters, then reloads the shop list.
  Future<void> _clearFilters() async {
    _searchController.clear();
    setState(() {
      _appliedQuery = '';
      _province = null;
      _queueStatus = '';
      _openFilter = '';
    });
    await _loadShops();
  }

  Future<void> _logout() async {
    await widget.authRepository.logout();
    await widget.onLoggedOut();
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

  Future<void> _openHistory() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => HistoryPage(
          repository: widget.historyRepository,
          requestRepository: widget.serviceRequestRepository,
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

  Future<void> _openProfile() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ProfilePage(
          authRepository: widget.authRepository,
          onLoggedOut: widget.onLoggedOut,
        ),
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
            tooltip: 'โปรไฟล์ของฉัน',
            onPressed: _openProfile,
            icon: const Icon(Icons.person_rounded, size: 20),
          ),
          IconButton(
            tooltip: 'ออกจากระบบ',
            onPressed: _logout,
            icon: const Icon(Icons.logout_rounded, size: 20),
          ),
          const SizedBox(width: AppSpacing.sm),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.lg,
            AppSpacing.md,
            AppSpacing.lg,
            AppSpacing.xl,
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
                    onTap: _openHistory,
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
                onTap: _openHistory,
              ),
            ],
            if (_role == 'shopOwner') ...[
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
            const SizedBox(height: AppSpacing.lg),
            TextField(
              controller: _searchController,
              textInputAction: TextInputAction.search,
              onSubmitted: _search,
              decoration: InputDecoration(
                hintText: 'ค้นหาอู่ซ่อม เช่น สมชาย',
                prefixIcon: const Icon(Icons.search_rounded, size: 20),
                suffixIcon: _searchController.text.isEmpty
                    ? null
                    : IconButton(
                        onPressed: () {
                          _searchController.clear();
                          _search('');
                        },
                        icon: const Icon(Icons.close_rounded, size: 18),
                      ),
              ),
            ),
            const SizedBox(height: AppSpacing.md),
            _buildFilters(),
            const SizedBox(height: AppSpacing.lg),
            _SectionTitle(
              title: 'วิเคราะห์อาการเบื้องต้น',
              subtitle: 'เลือกอาการที่ตรงกับรถคุณ แล้วดูสาเหตุที่เป็นไปได้',
            ),
            const SizedBox(height: AppSpacing.md),
            if (_symptoms.isEmpty)
              const EmptyView(message: 'ยังไม่มีข้อมูลอาการในระบบ')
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
            _SectionTitle(
              title: 'อู่ซ่อมใกล้คุณ',
              subtitle: _appliedQuery.isEmpty
                  ? 'ร้านที่เปิดรับซ่อมตอนนี้'
                  : 'ผลค้นหา "$_appliedQuery"',
            ),
            const SizedBox(height: AppSpacing.md),
            _buildShopSection(),
          ],
        ),
      ),
    );
  }

  Widget _buildFilters() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Expanded(
              child: PopupMenuButton<String>(
                tooltip: 'กรองตามจังหวัด',
                onSelected: _setProvince,
                itemBuilder: (_) => [
                  const PopupMenuItem(value: '', child: Text('ทุกจังหวัด')),
                  ..._provinces.map(
                    (province) => PopupMenuItem(value: province, child: Text(province)),
                  ),
                ],
                child: _FilterPill(
                  label: _province ?? 'ทุกจังหวัด',
                  active: _province != null,
                  icon: Icons.place_outlined,
                ),
              ),
            ),
            const SizedBox(width: AppSpacing.sm),
            Expanded(
              child: PopupMenuButton<String>(
                tooltip: 'กรองตามสถานะคิว',
                onSelected: _setQueueStatus,
                itemBuilder: (_) => const [
                  PopupMenuItem(value: '', child: Text('ทุกสถานะคิว')),
                  PopupMenuItem(value: 'available', child: Text('รับคิวได้')),
                  PopupMenuItem(value: 'busy', child: Text('คิวแน่น')),
                  PopupMenuItem(value: 'full', child: Text('คิวเต็ม')),
                ],
                child: _FilterPill(
                  label: _queueLabel,
                  active: _queueStatus.isNotEmpty,
                  icon: Icons.people_outline_rounded,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: AppSpacing.sm),
        PopupMenuButton<String>(
          tooltip: 'กรองตามสถานะร้าน',
          onSelected: _setOpenFilter,
          itemBuilder: (_) => const [
            PopupMenuItem(value: '', child: Text('เปิดและปิด')),
            PopupMenuItem(value: 'open', child: Text('เปิดอยู่เท่านั้น')),
            PopupMenuItem(value: 'closed', child: Text('ปิดอยู่เท่านั้น')),
          ],
          child: _FilterPill(
            label: _openStatusLabel,
            active: _openFilter.isNotEmpty,
            icon: Icons.schedule_rounded,
          ),
        ),
        if (_hasFilter)
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              onPressed: _clearFilters,
              icon: const Icon(Icons.filter_alt_off_rounded, size: 18),
              label: const Text('ล้างตัวกรองทั้งหมด'),
            ),
          ),
      ],
    );
  }

  String get _openStatusLabel {
    switch (_openFilter) {
      case 'open':
        return 'เปิดอยู่เท่านั้น';
      case 'closed':
        return 'ปิดอยู่เท่านั้น';
      default:
        return 'เปิดและปิด';
    }
  }

  String get _queueLabel {
    switch (_queueStatus) {
      case 'available':
        return 'รับคิวได้';
      case 'busy':
        return 'คิวแน่น';
      case 'full':
        return 'คิวเต็ม';
      default:
        return 'ทุกสถานะคิว';
    }
  }

  Widget _buildShopSection() {
    if (_isLoading) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: AppSpacing.xl),
        child: LoadingView(message: 'กำลังโหลดข้อมูล'),
      );
    }
    if (_errorMessage != null) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.lg),
        child: ErrorView(message: _errorMessage!, onRetry: _load),
      );
    }
    if (_shops.isEmpty) {
      return EmptyView(
        message: _hasFilter
            ? 'ไม่พบอู่ที่ตรงกับตัวกรอง ลองล้างตัวกรองหรือเปลี่ยนคำค้นหา'
            : 'ยังไม่มีอู่ในระบบ',
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ..._shops.map(
          (shop) => Padding(
            padding: const EdgeInsets.only(bottom: AppSpacing.md),
            child: _ShopCard(
              shop: shop,
              onTap: () => _openShopDetail(shop),
              onCall: () => _openShopDetail(shop),
            ),
          ),
        ),
        Text(
          'แสดง ${_shops.length} จาก $_totalShops แห่ง',
          textAlign: TextAlign.center,
          style: Theme.of(context).textTheme.bodySmall,
        ),
        if (_hasMore) ...[
          const SizedBox(height: AppSpacing.md),
          OutlinedButton.icon(
            onPressed: _isLoadingMore ? null : _loadMore,
            icon: _isLoadingMore
                ? const SizedBox(
                    width: 16,
                    height: 16,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.expand_more_rounded, size: 18),
            label: Text(_isLoadingMore ? 'กำลังโหลด' : 'โหลดเพิ่ม'),
          ),
        ],
      ],
    );
  }
}

/// Bordered pill that shows the current filter value and opens a menu.
class _FilterPill extends StatelessWidget {
  const _FilterPill({required this.label, required this.active, required this.icon});

  final String label;
  final bool active;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    final color = active ? AppColors.accent : AppColors.textSecondary;

    return Container(
      height: 44,
      padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md),
      decoration: BoxDecoration(
        color: active ? AppColors.accentSoft : AppColors.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: active ? AppColors.accent : AppColors.divider),
      ),
      child: Row(
        children: [
          Icon(icon, size: 18, color: color),
          const SizedBox(width: AppSpacing.sm),
          Expanded(
            child: Text(
              label,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: Theme.of(context).textTheme.bodySmall?.copyWith(color: color),
            ),
          ),
          Icon(Icons.expand_more_rounded, size: 18, color: color),
        ],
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
      borderRadius: BorderRadius.circular(12),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md, vertical: AppSpacing.sm),
        decoration: BoxDecoration(
          color: AppColors.surface,
          borderRadius: BorderRadius.circular(12),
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

class _ShopCard extends StatelessWidget {
  const _ShopCard({required this.shop, required this.onTap, required this.onCall});

  final ShopSummary shop;
  final VoidCallback onTap;
  final VoidCallback onCall;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(AppRadius.card),
      child: Container(
        padding: const EdgeInsets.all(AppSpacing.md),
        decoration: BoxDecoration(
          color: AppColors.surface,
          borderRadius: BorderRadius.circular(AppRadius.card),
          border: Border.all(color: AppColors.divider),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(shop.name, style: textTheme.titleMedium),
                      const SizedBox(height: AppSpacing.xs),
                      Text(shop.areaText, style: textTheme.bodySmall),
                    ],
                  ),
                ),
                IconButton(
                  onPressed: onCall,
                  icon: const Icon(Icons.call_outlined, size: 20),
                ),
              ],
            ),
            if (shop.description.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.sm),
              Text(
                shop.description,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: textTheme.bodySmall,
              ),
            ],
            const SizedBox(height: AppSpacing.sm),
            Row(
              children: [
                Text(shop.isOpen ? 'เปิดอยู่' : 'ปิดอยู่',
                    style: textTheme.bodySmall?.copyWith(
                      color: shop.isOpen ? AppColors.success : AppColors.textSecondary,
                    )),
                const SizedBox(width: AppSpacing.md),
                Text(shop.queueText,
                    style: textTheme.bodySmall?.copyWith(
                      color: shop.queueStatus == 'available' ? AppColors.textSecondary : AppColors.warning,
                    )),
                const SizedBox(width: AppSpacing.md),
                Text(shop.ratingText, style: textTheme.bodySmall),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
