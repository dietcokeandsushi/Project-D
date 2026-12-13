import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/vehicle_repository.dart';
import 'vehicle_form_page.dart';

/// Lists the vehicles of the logged-in user; add, edit and delete work on the real API.
class MyVehiclesPage extends StatefulWidget {
  const MyVehiclesPage({super.key, required this.repository});

  final VehicleRepository repository;

  @override
  State<MyVehiclesPage> createState() => _MyVehiclesPageState();
}

class _MyVehiclesPageState extends State<MyVehiclesPage> {
  List<VehicleItem> _vehicles = const [];
  bool _isLoading = true;
  String? _error;
  String? _deletingId;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _error = null;
    });
    try {
      final vehicles = await widget.repository.fetchMine();
      if (!mounted) {
        return;
      }
      setState(() {
        _vehicles = vehicles;
        _isLoading = false;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isLoading = false;
        _error = error.message;
      });
    }
  }

  Future<void> _openForm({VehicleItem? vehicle}) async {
    final changed = await Navigator.of(context).push<bool>(
      MaterialPageRoute<bool>(
        builder: (_) => VehicleFormPage(repository: widget.repository, vehicle: vehicle),
      ),
    );
    if (changed == true && mounted) {
      await _load();
    }
  }

  Future<void> _confirmDelete(VehicleItem vehicle) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('ลบรถคันนี้?'),
        content: Text('ลบ ${vehicle.title} ออกจากรายการรถของฉัน จะถอดออกถาวร'),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('ยกเลิก'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('ลบรถ'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) {
      return;
    }

    setState(() => _deletingId = vehicle.id);
    try {
      await widget.repository.delete(vehicle.id);
      if (!mounted) {
        return;
      }
      setState(() {
        _vehicles = _vehicles.where((item) => item.id != vehicle.id).toList();
        _deletingId = null;
      });
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('ลบรถเรียบร้อย')),
      );
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _deletingId = null);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(error.message)),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('รถของฉัน')),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: () => _openForm(),
        icon: const Icon(Icons.add_rounded),
        label: const Text('เพิ่มรถ'),
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: _buildBody(),
      ),
    );
  }

  Widget _buildBody() {
    if (_isLoading) {
      return ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: const [
          SizedBox(height: 120),
          LoadingView(message: 'กำลังโหลดรถของคุณ'),
        ],
      );
    }
    if (_error != null) {
      return ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: [
          const SizedBox(height: 80),
          ErrorView(message: _error!, onRetry: _load),
        ],
      );
    }
    if (_vehicles.isEmpty) {
      return ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: [
          const SizedBox(height: 80),
          const EmptyView(message: 'ยังไม่มีรถในบัญชีของคุณ'),
          const SizedBox(height: AppSpacing.md),
          OutlinedButton.icon(
            onPressed: () => _openForm(),
            icon: const Icon(Icons.add_rounded, size: 18),
            label: const Text('เพิ่มรถคันแรก'),
          ),
        ],
      );
    }

    return ListView.separated(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.lg,
        AppSpacing.md,
        AppSpacing.lg,
        AppSpacing.xl * 3,
      ),
      itemCount: _vehicles.length,
      separatorBuilder: (_, _) => const SizedBox(height: AppSpacing.md),
      itemBuilder: (context, index) {
        final vehicle = _vehicles[index];
        return _VehicleCard(
          vehicle: vehicle,
          isDeleting: _deletingId == vehicle.id,
          onEdit: () => _openForm(vehicle: vehicle),
          onDelete: () => _confirmDelete(vehicle),
        );
      },
    );
  }
}

class _VehicleCard extends StatelessWidget {
  const _VehicleCard({
    required this.vehicle,
    required this.isDeleting,
    required this.onEdit,
    required this.onDelete,
  });

  final VehicleItem vehicle;
  final bool isDeleting;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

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
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Icon(
                vehicle.vehicleType == 'motorcycle'
                    ? Icons.two_wheeler_rounded
                    : Icons.directions_car_rounded,
                size: 28,
                color: AppColors.accent,
              ),
              const SizedBox(width: AppSpacing.md),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(vehicle.title, style: textTheme.titleMedium),
                    const SizedBox(height: AppSpacing.xs),
                    Text(vehicle.subtitle, style: textTheme.bodySmall),
                    const SizedBox(height: AppSpacing.xs),
                    Text('เลขไมล์ ${vehicle.mileageText}', style: textTheme.bodySmall),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.sm),
          Row(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              TextButton.icon(
                onPressed: isDeleting ? null : onEdit,
                icon: const Icon(Icons.edit_rounded, size: 18),
                label: const Text('แก้ไข'),
              ),
              TextButton.icon(
                onPressed: isDeleting ? null : onDelete,
                icon: isDeleting
                    ? const SizedBox(
                        width: 16,
                        height: 16,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Icon(Icons.delete_outline_rounded, size: 18),
                label: Text(isDeleting ? 'กำลังลบ' : 'ลบ'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
