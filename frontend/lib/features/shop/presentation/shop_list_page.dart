import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../../shop/data/shop_repository.dart';
import '../../shop/presentation/shop_card.dart';
import '../../shop/presentation/shop_detail_page.dart';
import '../../home/data/home_repository.dart';

/// The shop tab: search, filters and the paged shop list.
class ShopListPage extends StatefulWidget {
  const ShopListPage({
    super.key,
    required this.homeRepository,
    required this.shopRepository,
  });

  final HomeRepository homeRepository;
  final ShopRepository shopRepository;

  @override
  State<ShopListPage> createState() => _ShopListPageState();
}

class _ShopListPageState extends State<ShopListPage> {
  final TextEditingController _searchController = TextEditingController();

  List<ShopSummary> _shops = const [];
  List<String> _provinces = const [];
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

  Future<void> _load() async {
    try {
      final provinces = _provinces.isEmpty
          ? await widget.homeRepository.fetchProvinces()
          : _provinces;
      if (!mounted) {
        return;
      }
      setState(() => _provinces = provinces);
    } on ApiException {
      // The list still works without the province options.
    }

    await _loadShops();
  }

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

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('ค้นหาอู่ซ่อม')),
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
            if (_isLoading)
              const Padding(
                padding: EdgeInsets.symmetric(vertical: AppSpacing.xl),
                child: LoadingView(message: 'กำลังโหลดข้อมูล'),
              )
            else if (_errorMessage != null)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.lg),
                child: ErrorView(message: _errorMessage!, onRetry: _load),
              )
            else if (_shops.isEmpty)
              EmptyView(
                message: _hasFilter
                    ? 'ไม่พบอู่ที่ตรงกับตัวกรอง ลองล้างตัวกรองหรือเปลี่ยนคำค้นหา'
                    : 'ยังไม่มีอู่ในระบบ',
              )
            else ...[
              Text(
                'พบ $_totalShops อู่',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const SizedBox(height: AppSpacing.sm),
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
        borderRadius: BorderRadius.circular(AppRadius.md),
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
