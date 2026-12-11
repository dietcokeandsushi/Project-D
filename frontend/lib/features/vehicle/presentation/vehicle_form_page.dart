import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../data/vehicle_repository.dart';

/// Add or edit one vehicle of the logged-in user.
class VehicleFormPage extends StatefulWidget {
  const VehicleFormPage({super.key, required this.repository, this.vehicle});

  final VehicleRepository repository;

  /// Null when creating a new vehicle.
  final VehicleItem? vehicle;

  @override
  State<VehicleFormPage> createState() => _VehicleFormPageState();
}

class _VehicleFormPageState extends State<VehicleFormPage> {
  final TextEditingController _brandController = TextEditingController();
  final TextEditingController _modelController = TextEditingController();
  final TextEditingController _yearController = TextEditingController();
  final TextEditingController _plateController = TextEditingController();
  final TextEditingController _mileageController = TextEditingController();

  String _vehicleType = 'car';
  bool _isSending = false;
  String? _formError;
  String? _localError;
  final Map<String, String?> _fieldErrors = {};

  bool get _isEdit => widget.vehicle != null;

  @override
  void initState() {
    super.initState();
    final vehicle = widget.vehicle;
    if (vehicle != null) {
      _vehicleType = vehicle.vehicleType;
      _brandController.text = vehicle.brand;
      _modelController.text = vehicle.model;
      _yearController.text = vehicle.year > 0 ? vehicle.year.toString() : '';
      _plateController.text = vehicle.plateNumber;
      _mileageController.text = vehicle.currentMileage > 0 ? vehicle.currentMileage.toString() : '';
    }
  }

  @override
  void dispose() {
    _brandController.dispose();
    _modelController.dispose();
    _yearController.dispose();
    _plateController.dispose();
    _mileageController.dispose();
    super.dispose();
  }

  void _clearErrors() {
    if (_formError == null && _localError == null && _fieldErrors.values.every((e) => e == null)) {
      return;
    }
    setState(() {
      _formError = null;
      _localError = null;
      _fieldErrors.clear();
    });
  }

  Future<void> _submit() async {
    if (_isSending) {
      return;
    }
    final brand = _brandController.text.trim();
    final model = _modelController.text.trim();
    final year = int.tryParse(_yearController.text.trim());
    final mileageText = _mileageController.text.trim().replaceAll(',', '');
    final mileage = mileageText.isEmpty ? 0 : int.tryParse(mileageText);

    if (brand.isEmpty || model.isEmpty || year == null || mileage == null) {
      setState(() => _localError = 'กรุณากรอกยี่ห้อ รุ่น ปีรถ และเลขไมล์ให้ถูกต้อง');
      return;
    }

    setState(() {
      _isSending = true;
      _formError = null;
      _localError = null;
      _fieldErrors.clear();
    });

    try {
      final existing = widget.vehicle;
      if (existing == null) {
        await widget.repository.create(
          vehicleType: _vehicleType,
          brand: brand,
          model: model,
          year: year,
          plateNumber: _plateController.text,
          currentMileage: mileage,
        );
      } else {
        await widget.repository.update(
          existing.id,
          vehicleType: _vehicleType,
          brand: brand,
          model: model,
          year: year,
          plateNumber: _plateController.text,
          currentMileage: mileage,
        );
      }
      if (!mounted) {
        return;
      }
      Navigator.of(context).pop(true);
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      const knownFields = ['vehicleType', 'brand', 'model', 'year', 'plateNumber', 'currentMileage'];
      final mapped = <String, String?>{};
      String? other;
      for (final field in knownFields) {
        final message = error.fieldError(field);
        if (message != null) {
          mapped[field] = message;
        }
      }
      if (mapped.isEmpty) {
        other = error.message;
      }
      setState(() {
        _isSending = false;
        _fieldErrors
          ..clear()
          ..addAll(mapped);
        _formError = other;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Scaffold(
      appBar: AppBar(title: Text(_isEdit ? 'แก้ไขรถ' : 'เพิ่มรถ')),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.lg,
          AppSpacing.md,
          AppSpacing.lg,
          AppSpacing.xl,
        ),
        children: [
          Text(
            _isEdit
                ? 'แก้ไขข้อมูลรถของฉัน'
                : 'บันทึกรถของคุณไว้ใช้กับคำขอเรียกรถสไลด์และวิเคราะห์อาการ',
            style: textTheme.bodySmall,
          ),
          const SizedBox(height: AppSpacing.lg),
          Text('ประเภทรถ', style: textTheme.bodySmall),
          const SizedBox(height: AppSpacing.sm),
          SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: 'car', label: Text('รถยนต์'), icon: Icon(Icons.directions_car_rounded, size: 18)),
              ButtonSegment(
                value: 'motorcycle',
                label: Text('จักรยานยนต์'),
                icon: Icon(Icons.two_wheeler_rounded, size: 18),
              ),
            ],
            selected: {_vehicleType},
            onSelectionChanged: (values) {
              setState(() => _vehicleType = values.first);
            },
          ),
          if (_fieldErrors['vehicleType'] != null) ...[
            const SizedBox(height: AppSpacing.xs),
            Text(
              _fieldErrors['vehicleType']!,
              style: textTheme.bodySmall?.copyWith(color: AppColors.danger),
            ),
          ],
          const SizedBox(height: AppSpacing.lg),
          TextField(
            controller: _brandController,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'ยี่ห้อรถ',
              hintText: 'เช่น Toyota, Honda',
              errorText: _fieldErrors['brand'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            controller: _modelController,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'รุ่นรถ',
              hintText: 'เช่น Hilux Revo, Wave 110i',
              errorText: _fieldErrors['model'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: TextField(
                  controller: _yearController,
                  keyboardType: TextInputType.number,
                  onChanged: (_) => _clearErrors(),
                  decoration: InputDecoration(
                    labelText: 'ปีรถ (ค.ศ.)',
                    hintText: 'เช่น 2020',
                    errorText: _fieldErrors['year'],
                    errorMaxLines: 2,
                  ),
                ),
              ),
              const SizedBox(width: AppSpacing.md),
              Expanded(
                child: TextField(
                  controller: _plateController,
                  onChanged: (_) => _clearErrors(),
                  decoration: InputDecoration(
                    labelText: 'ทะเบียน (ไม่บังคับ)',
                    hintText: 'เช่น กท-1234',
                    errorText: _fieldErrors['plateNumber'],
                    errorMaxLines: 2,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            controller: _mileageController,
            keyboardType: TextInputType.number,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'เลขไมล์ปัจจุบัน (กม.)',
              hintText: 'เช่น 45000',
              errorText: _fieldErrors['currentMileage'],
              errorMaxLines: 2,
            ),
          ),
          if (_localError != null || _formError != null) ...[
            const SizedBox(height: AppSpacing.md),
            Text(
              _localError ?? _formError!,
              style: textTheme.bodySmall?.copyWith(color: AppColors.danger),
            ),
          ],
          const SizedBox(height: AppSpacing.xl),
          FilledButton.icon(
            onPressed: _isSending ? null : _submit,
            icon: _isSending
                ? const SizedBox(
                    width: 16,
                    height: 16,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.save_rounded, size: 18),
            label: Text(_isSending ? 'กำลังบันทึก' : (_isEdit ? 'บันทึกการแก้ไข' : 'เพิ่มรถ')),
          ),
        ],
      ),
    );
  }
}
