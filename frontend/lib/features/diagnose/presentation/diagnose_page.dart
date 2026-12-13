import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../../home/data/home_repository.dart';
import '../data/diagnose_repository.dart';

/// Picks 1–5 symptoms, calls `POST /troubleshoot` and shows the result.
class DiagnosePage extends StatefulWidget {
  const DiagnosePage({
    super.key,
    required this.diagnoseRepository,
    this.initialSymptomId,
  });

  final DiagnoseRepository diagnoseRepository;
  final String? initialSymptomId;

  @override
  State<DiagnosePage> createState() => _DiagnosePageState();
}

class _DiagnosePageState extends State<DiagnosePage> {
  final Set<String> _selectedIds = {};

  List<SymptomOption> _symptoms = const [];
  String _vehicleType = 'car';
  bool _isLoadingSymptoms = true;
  bool _isSubmitting = false;
  String? _symptomsError;
  String? _submitError;
  DiagnoseResult? _result;

  @override
  void initState() {
    super.initState();
    _loadSymptoms();
  }

  Future<void> _loadSymptoms() async {
    setState(() {
      _isLoadingSymptoms = true;
      _symptomsError = null;
    });

    try {
      final symptoms = await widget.diagnoseRepository.fetchSymptoms(_vehicleType);
      if (!mounted) {
        return;
      }
      setState(() {
        _symptoms = symptoms;
        _isLoadingSymptoms = false;
        _selectedIds.removeWhere(
          (id) => !symptoms.any((symptom) => symptom.id == id),
        );
        final initialId = widget.initialSymptomId;
        if (initialId != null && symptoms.any((symptom) => symptom.id == initialId)) {
          _selectedIds.add(initialId);
        }
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isLoadingSymptoms = false;
        _symptomsError = error.message;
      });
    }
  }

  Future<void> _changeVehicleType(String vehicleType) async {
    if (vehicleType == _vehicleType) {
      return;
    }
    setState(() {
      _vehicleType = vehicleType;
      _selectedIds.clear();
      _submitError = null;
    });
    await _loadSymptoms();
  }

  void _toggleSymptom(SymptomOption symptom) {
    setState(() {
      _submitError = null;
      if (_selectedIds.contains(symptom.id)) {
        _selectedIds.remove(symptom.id);
        return;
      }
      if (_selectedIds.length >= DiagnoseRepository.maxSymptoms) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('เลือกอาการได้ไม่เกิน 5 อย่าง')),
        );
        return;
      }
      _selectedIds.add(symptom.id);
    });
  }

  Future<void> _analyze() async {
    if (_selectedIds.isEmpty || _isSubmitting) {
      return;
    }

    setState(() {
      _isSubmitting = true;
      _submitError = null;
    });

    try {
      final result = await widget.diagnoseRepository.diagnose(
        symptomIds: _selectedIds.toList(),
        vehicleType: _vehicleType,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _isSubmitting = false;
        _result = result;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isSubmitting = false;
        _submitError = error.fieldError('symptomIds') ?? error.message;
      });
    }
  }

  void _pickAgain() {
    setState(() {
      _result = null;
      _submitError = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('วิเคราะห์อาการ'),
        actions: [
          if (_result != null)
            TextButton(
              onPressed: _pickAgain,
              child: const Text('เลือกใหม่'),
            ),
          const SizedBox(width: AppSpacing.sm),
        ],
      ),
      body: _result == null ? _buildPicker() : _buildResult(_result!),
      bottomNavigationBar: _result == null ? _buildAnalyzeBar() : null,
    );
  }

  Widget _buildPicker() {
    return ListView(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.lg,
        AppSpacing.md,
        AppSpacing.lg,
        AppSpacing.xl,
      ),
      children: [
        Text(
          'เลือกอาการที่ตรงกับรถคุณ 1–5 อย่าง ระบบจะแสดงสาเหตุที่เป็นไปได้และอู่ที่รับซ่อม',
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
        const SizedBox(height: AppSpacing.lg),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text('เลือกอาการ', style: Theme.of(context).textTheme.titleMedium),
            Text(
              '${_selectedIds.length}/${DiagnoseRepository.maxSymptoms}',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
        const SizedBox(height: AppSpacing.md),
        _buildSymptomList(),
      ],
    );
  }

  Widget _buildSymptomList() {
    if (_isLoadingSymptoms) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: AppSpacing.xl),
        child: LoadingView(message: 'กำลังโหลดอาการ'),
      );
    }
    if (_symptomsError != null) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.lg),
        child: ErrorView(message: _symptomsError!, onRetry: _loadSymptoms),
      );
    }
    if (_symptoms.isEmpty) {
      return const EmptyView(message: 'ยังไม่มีข้อมูลอาการสำหรับรถประเภทนี้');
    }

    return Column(
      children: _symptoms
          .map(
            (symptom) => Padding(
              padding: const EdgeInsets.only(bottom: AppSpacing.sm),
              child: _SymptomTile(
                symptom: symptom,
                isSelected: _selectedIds.contains(symptom.id),
                onTap: () => _toggleSymptom(symptom),
              ),
            ),
          )
          .toList(),
    );
  }

  Widget _buildAnalyzeBar() {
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
            if (_submitError != null) ...[
              Text(
                _submitError!,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.bodySmall?.copyWith(
                      color: AppColors.danger,
                    ),
              ),
              const SizedBox(height: AppSpacing.sm),
            ],
            FilledButton(
              onPressed: _selectedIds.isEmpty || _isSubmitting ? null : _analyze,
              child: _isSubmitting
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2.2, color: Colors.white),
                    )
                  : Text(
                      _selectedIds.isEmpty
                          ? 'เลือกอาการก่อนวิเคราะห์'
                          : 'วิเคราะห์อาการ (${_selectedIds.length})',
                    ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildResult(DiagnoseResult result) {
    final textTheme = Theme.of(context).textTheme;

    return ListView(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.lg,
        AppSpacing.md,
        AppSpacing.lg,
        AppSpacing.xl,
      ),
      children: [
        Text('อาการที่เลือก', style: textTheme.titleMedium),
        const SizedBox(height: AppSpacing.sm),
        Wrap(
          spacing: AppSpacing.sm,
          runSpacing: AppSpacing.sm,
          children: result.symptoms
              .map(
                (symptom) => Chip(
                  label: Text(symptom.title, style: textTheme.bodySmall),
                  backgroundColor: AppColors.surface,
                  side: const BorderSide(color: AppColors.divider),
                ),
              )
              .toList(),
        ),
        const SizedBox(height: AppSpacing.xl),
        Text('สาเหตุที่เป็นไปได้', style: textTheme.titleMedium),
        const SizedBox(height: AppSpacing.xs),
        Text(
          'เรียงตามข้อมูลในระบบ ไม่ใช่ลำดับความน่าจะเป็น',
          style: textTheme.bodySmall,
        ),
        const SizedBox(height: AppSpacing.md),
        if (result.causes.isEmpty)
          const EmptyView(message: 'ยังไม่มีข้อมูลสาเหตุของอาการที่เลือก')
        else
          ...result.causes.map(
            (cause) => Padding(
              padding: const EdgeInsets.only(bottom: AppSpacing.md),
              child: _CauseCard(cause: cause),
            ),
          ),
        const SizedBox(height: AppSpacing.lg),
        Text('อู่ที่แนะนำ', style: textTheme.titleMedium),
        const SizedBox(height: AppSpacing.xs),
        Text('ร้านที่เปิดอยู่และรับงานตรงกับสาเหตุ', style: textTheme.bodySmall),
        const SizedBox(height: AppSpacing.md),
        if (result.shops.isEmpty)
          const EmptyView(message: 'ยังไม่พบอู่ที่แนะนำในระบบ')
        else
          ...result.shops.map(
            (shop) => Padding(
              padding: const EdgeInsets.only(bottom: AppSpacing.md),
              child: _ShopTile(shop: shop),
            ),
          ),
        if (result.disclaimer.isNotEmpty) ...[
          const SizedBox(height: AppSpacing.md),
          _DisclaimerCard(text: result.disclaimer),
        ],
      ],
    );
  }
}

class _SymptomTile extends StatelessWidget {
  const _SymptomTile({
    required this.symptom,
    required this.isSelected,
    required this.onTap,
  });

  final SymptomOption symptom;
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
                  Text(symptom.title, style: textTheme.bodyMedium),
                  if (symptom.description.isNotEmpty) ...[
                    const SizedBox(height: 2),
                    Text(symptom.description, style: textTheme.bodySmall),
                  ],
                  const SizedBox(height: AppSpacing.xs),
                  Text(symptom.categoryText, style: textTheme.bodySmall),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _CauseCard extends StatelessWidget {
  const _CauseCard({required this.cause});

  final DiagnoseCause cause;

  Color get _severityColor {
    switch (cause.severity) {
      case 'low':
        return AppColors.success;
      case 'medium':
        return AppColors.warning;
      default:
        return AppColors.danger;
    }
  }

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
          Text(cause.title, style: textTheme.titleMedium),
          const SizedBox(height: AppSpacing.xs),
          Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.sm,
              vertical: 2,
            ),
            decoration: BoxDecoration(
              color: _severityColor.withValues(alpha: 0.1),
              borderRadius: BorderRadius.circular(999),
            ),
            child: Text(
              cause.severityText,
              style: textTheme.bodySmall?.copyWith(
                color: _severityColor,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
          if (cause.description.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.sm),
            Text(cause.description, style: textTheme.bodySmall),
          ],
          if (cause.services.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.md),
            const Divider(height: 1),
            const SizedBox(height: AppSpacing.sm),
            ...cause.services.map(
              (service) => Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.xs),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(service.name, style: textTheme.bodyMedium),
                    ),
                    Text(service.priceText, style: textTheme.bodySmall),
                  ],
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _ShopTile extends StatelessWidget {
  const _ShopTile({required this.shop});

  final ShopSummary shop;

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
          Text(shop.name, style: textTheme.titleMedium),
          const SizedBox(height: AppSpacing.xs),
          Text(shop.areaText, style: textTheme.bodySmall),
          const SizedBox(height: AppSpacing.sm),
          Row(
            children: [
              Text(
                shop.isOpen ? 'เปิดอยู่' : 'ปิดอยู่',
                style: textTheme.bodySmall?.copyWith(
                  color: shop.isOpen ? AppColors.success : AppColors.textSecondary,
                ),
              ),
              const SizedBox(width: AppSpacing.md),
              Text(shop.queueText, style: textTheme.bodySmall),
              const SizedBox(width: AppSpacing.md),
              Text(shop.ratingText, style: textTheme.bodySmall),
            ],
          ),
          if (shop.phone.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.xs),
            Text('โทร ${shop.phone}', style: textTheme.bodySmall),
          ],
        ],
      ),
    );
  }
}

class _DisclaimerCard extends StatelessWidget {
  const _DisclaimerCard({required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Container(
      padding: const EdgeInsets.all(AppSpacing.md),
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
