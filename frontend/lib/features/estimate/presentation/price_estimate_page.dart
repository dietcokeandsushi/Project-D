import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/estimate_repository.dart';

/// Lists repair services, lets the user pick many, then shows the price range.
class PriceEstimatePage extends StatefulWidget {
  const PriceEstimatePage({super.key, required this.estimateRepository});

  final EstimateRepository estimateRepository;

  @override
  State<PriceEstimatePage> createState() => _PriceEstimatePageState();
}

class _PriceEstimatePageState extends State<PriceEstimatePage> {
  final ScrollController _scrollController = ScrollController();
  final Set<String> _selectedCodes = {};

  List<ServiceItem> _services = const [];
  String _vehicleType = 'car';
  bool _isLoadingServices = true;
  bool _isCalculating = false;
  String? _servicesError;
  String? _estimateError;
  EstimateResult? _result;

  @override
  void initState() {
    super.initState();
    _loadServices();
  }

  @override
  void dispose() {
    _scrollController.dispose();
    super.dispose();
  }

  Future<void> _loadServices() async {
    setState(() {
      _isLoadingServices = true;
      _servicesError = null;
    });

    try {
      final services = await widget.estimateRepository.fetchServices(_vehicleType);
      if (!mounted) {
        return;
      }
      setState(() {
        _services = services;
        _isLoadingServices = false;
        _selectedCodes.removeWhere(
          (code) => !services.any((service) => service.code == code),
        );
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isLoadingServices = false;
        _servicesError = error.message;
      });
    }
  }

  Future<void> _changeVehicleType(String vehicleType) async {
    if (vehicleType == _vehicleType) {
      return;
    }
    setState(() {
      _vehicleType = vehicleType;
      _selectedCodes.clear();
      _result = null;
      _estimateError = null;
    });
    await _loadServices();
  }

  void _toggleService(ServiceItem service) {
    setState(() {
      _estimateError = null;
      if (_selectedCodes.contains(service.code)) {
        _selectedCodes.remove(service.code);
        _result = null;
        return;
      }
      if (_selectedCodes.length >= EstimateRepository.maxServices) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('เลือกบริการได้ไม่เกิน 15 รายการ')),
        );
        return;
      }
      _selectedCodes.add(service.code);
      _result = null;
    });
  }

  Future<void> _calculate() async {
    if (_selectedCodes.isEmpty || _isCalculating) {
      return;
    }

    setState(() {
      _isCalculating = true;
      _estimateError = null;
    });

    try {
      final result = await widget.estimateRepository.estimate(
        vehicleType: _vehicleType,
        serviceCodes: _selectedCodes.toList(),
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _isCalculating = false;
        _result = result;
      });
      await _scrollToTop();
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isCalculating = false;
        _estimateError = error.fieldError('serviceCodes') ?? error.message;
      });
    }
  }

  Future<void> _scrollToTop() async {
    if (!_scrollController.hasClients) {
      return;
    }
    await _scrollController.animateTo(
      0,
      duration: const Duration(milliseconds: 250),
      curve: Curves.easeOut,
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('ราคากลางงานซ่อม')),
      body: ListView(
        controller: _scrollController,
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.lg,
          AppSpacing.md,
          AppSpacing.lg,
          AppSpacing.xl,
        ),
        children: [
          Text(
            'เลือกงานซ่อมที่ต้องการ ระบบจะรวมช่วงราคาต่ำสุด–สูงสุดให้',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: AppSpacing.md),
          SegmentedButton<String>(
            segments: const [
              ButtonSegment(
                value: 'car',
                label: Text('รถยนต์'),
                icon: Icon(Icons.directions_car_rounded, size: 18),
              ),
              ButtonSegment(
                value: 'motorcycle',
                label: Text('จักรยานยนต์'),
                icon: Icon(Icons.two_wheeler_rounded, size: 18),
              ),
            ],
            selected: {_vehicleType},
            onSelectionChanged: (selection) => _changeVehicleType(selection.first),
          ),
          if (_result != null) ...[
            const SizedBox(height: AppSpacing.lg),
            _EstimateSummaryCard(result: _result!),
          ],
          const SizedBox(height: AppSpacing.lg),
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text('รายการบริการ', style: Theme.of(context).textTheme.titleMedium),
              Text(
                'เลือกแล้ว ${_selectedCodes.length}/${EstimateRepository.maxServices}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.md),
          _buildServiceList(),
        ],
      ),
      bottomNavigationBar: _buildCalculateBar(),
    );
  }

  Widget _buildServiceList() {
    if (_isLoadingServices) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: AppSpacing.xl),
        child: LoadingView(message: 'กำลังโหลดราคากลาง'),
      );
    }
    if (_servicesError != null) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.lg),
        child: ErrorView(message: _servicesError!, onRetry: _loadServices),
      );
    }
    if (_services.isEmpty) {
      return const EmptyView(message: 'ยังไม่มีข้อมูลราคากลางสำหรับรถประเภทนี้');
    }

    return Column(
      children: _services
          .map(
            (service) => Padding(
              padding: const EdgeInsets.only(bottom: AppSpacing.sm),
              child: _ServiceTile(
                service: service,
                isSelected: _selectedCodes.contains(service.code),
                onTap: () => _toggleService(service),
              ),
            ),
          )
          .toList(),
    );
  }

  Widget _buildCalculateBar() {
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.lg,
          AppSpacing.sm,
          AppSpacing.lg,
          AppSpacing.md,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (_estimateError != null) ...[
              Text(
                _estimateError!,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.bodySmall?.copyWith(
                      color: AppColors.danger,
                    ),
              ),
              const SizedBox(height: AppSpacing.sm),
            ],
            if (_result != null) ...[
              Text(
                'ราคารวมโดยประมาณ ${_result!.totalText}',
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      fontWeight: FontWeight.w600,
                    ),
              ),
              const SizedBox(height: AppSpacing.sm),
            ],
            FilledButton(
              onPressed: _selectedCodes.isEmpty || _isCalculating ? null : _calculate,
              child: _isCalculating
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2.2, color: Colors.white),
                    )
                  : Text(
                      _selectedCodes.isEmpty
                          ? 'เลือกบริการก่อนคำนวณ'
                          : 'คำนวณราคา (${_selectedCodes.length})',
                    ),
            ),
          ],
        ),
      ),
    );
  }
}

class _ServiceTile extends StatelessWidget {
  const _ServiceTile({
    required this.service,
    required this.isSelected,
    required this.onTap,
  });

  final ServiceItem service;
  final bool isSelected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(12),
      child: Container(
        padding: const EdgeInsets.all(AppSpacing.md),
        decoration: BoxDecoration(
          color: isSelected ? AppColors.accent.withValues(alpha: 0.06) : AppColors.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: isSelected ? AppColors.accent : AppColors.divider,
          ),
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(
              isSelected
                  ? Icons.check_box_rounded
                  : Icons.check_box_outline_blank_rounded,
              size: 22,
              color: isSelected ? AppColors.accent : AppColors.textSecondary,
            ),
            const SizedBox(width: AppSpacing.sm),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(service.name, style: textTheme.bodyMedium),
                  if (service.description.isNotEmpty) ...[
                    const SizedBox(height: 2),
                    Text(service.description, style: textTheme.bodySmall),
                  ],
                  const SizedBox(height: AppSpacing.xs),
                  Text(
                    '${service.categoryText} · ${service.durationText}',
                    style: textTheme.bodySmall,
                  ),
                ],
              ),
            ),
            const SizedBox(width: AppSpacing.sm),
            Text(service.priceText, style: textTheme.bodySmall),
          ],
        ),
      ),
    );
  }
}

class _EstimateSummaryCard extends StatelessWidget {
  const _EstimateSummaryCard({required this.result});

  final EstimateResult result;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Container(
      padding: const EdgeInsets.all(AppSpacing.md),
      decoration: BoxDecoration(
        color: AppColors.surface,
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(color: AppColors.divider),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('ราคารวมโดยประมาณ', style: textTheme.bodySmall),
          const SizedBox(height: AppSpacing.xs),
          Text(
            result.totalText,
            style: textTheme.headlineMedium?.copyWith(color: AppColors.accent),
          ),
          const SizedBox(height: AppSpacing.md),
          const Divider(height: 1),
          const SizedBox(height: AppSpacing.sm),
          ...result.items.map(
            (item) => Padding(
              padding: const EdgeInsets.only(bottom: AppSpacing.xs),
              child: Row(
                children: [
                  Expanded(child: Text(item.name, style: textTheme.bodyMedium)),
                  Text(item.priceText, style: textTheme.bodySmall),
                ],
              ),
            ),
          ),
          if (result.disclaimer.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.sm),
            _DisclaimerNote(text: result.disclaimer),
          ],
        ],
      ),
    );
  }
}

class _DisclaimerNote extends StatelessWidget {
  const _DisclaimerNote({required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Container(
      padding: const EdgeInsets.all(AppSpacing.sm),
      decoration: BoxDecoration(
        color: AppColors.warning.withValues(alpha: 0.06),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: AppColors.warning.withValues(alpha: 0.3)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Icon(Icons.info_outline_rounded, size: 18, color: AppColors.warning),
          const SizedBox(width: AppSpacing.sm),
          Expanded(
            child: Text(
              text,
              style: textTheme.bodySmall?.copyWith(color: AppColors.warning),
            ),
          ),
        ],
      ),
    );
  }
}
