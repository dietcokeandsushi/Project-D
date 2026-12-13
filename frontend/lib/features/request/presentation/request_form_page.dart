import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../estimate/data/estimate_repository.dart';
import '../../vehicle/data/vehicle_repository.dart';
import '../data/service_request_repository.dart';
import 'request_detail_page.dart';

/// Form that creates a call for a mobile technician or a tow truck.
class RequestFormPage extends StatefulWidget {
  const RequestFormPage({
    super.key,
    required this.repository,
    required this.vehicleRepository,
    required this.estimateRepository,
  });

  final ServiceRequestRepository repository;
  final VehicleRepository vehicleRepository;
  final EstimateRepository estimateRepository;

  @override
  State<RequestFormPage> createState() => _RequestFormPageState();
}

class _RequestFormPageState extends State<RequestFormPage> {
  final TextEditingController _phoneController = TextEditingController();
  final TextEditingController _provinceController = TextEditingController();
  final TextEditingController _addressController = TextEditingController();
  final TextEditingController _issueController = TextEditingController();

  String _vehicleType = 'car';
  List<VehicleItem> _vehicles = const [];
  String? _selectedVehicleId;
  List<ServiceItem> _services = const [];
  final Set<String> _selectedCodes = {};
  bool _isSending = false;
  String? _formError;
  String? _issueError;
  String? _addressError;
  String? _provinceError;
  String? _vehicleError;

  @override
  void initState() {
    super.initState();
    _loadVehicles();
    _loadServices();
  }

  /// Loads the vehicles of the customer for the optional picker.
  Future<void> _loadVehicles() async {
    try {
      final vehicles = await widget.vehicleRepository.fetchMine();
      if (!mounted) {
        return;
      }
      setState(() => _vehicles = vehicles);
    } on ApiException {
      // The request still works without a vehicle.
    }
  }

  /// Loads the service catalog for the current vehicle type.
  Future<void> _loadServices() async {
    try {
      final services = await widget.estimateRepository.fetchServices(_vehicleType);
      if (!mounted) {
        return;
      }
      setState(() {
        _services = services;
        // Keep only codes that the new list still offers.
        final offered = services.map((service) => service.code).toSet();
        _selectedCodes.retainWhere(offered.contains);
      });
    } on ApiException {
      // The request still works without services.
    }
  }

  /// Finds one vehicle of the list, or null.
  VehicleItem? _vehicleById(String? id) {
    if (id == null) {
      return null;
    }
    for (final vehicle in _vehicles) {
      if (vehicle.id == id) {
        return vehicle;
      }
    }
    return null;
  }

  void _selectVehicle(String? vehicleId) {
    final vehicle = _vehicleById(vehicleId);
    setState(() {
      _selectedVehicleId = vehicleId;
      _vehicleError = null;
      if (vehicle != null && vehicle.vehicleType != _vehicleType) {
        _vehicleType = vehicle.vehicleType;
        _selectedCodes.clear();
        _services = const [];
      }
    });
    if (vehicle != null) {
      _loadServices();
    }
  }

  void _changeVehicleType(String vehicleType) {
    if (vehicleType == _vehicleType) {
      return;
    }
    setState(() {
      _vehicleType = vehicleType;
      _selectedCodes.clear();
      _services = const [];
      // A chosen vehicle of the other type cannot stay selected.
      final selected = _vehicleById(_selectedVehicleId);
      if (selected != null && selected.vehicleType != vehicleType) {
        _selectedVehicleId = null;
      }
    });
    _loadServices();
  }

  void _toggleCode(String code) {
    setState(() {
      if (_selectedCodes.contains(code)) {
        _selectedCodes.remove(code);
        return;
      }
      if (_selectedCodes.length >= EstimateRepository.maxServices) {
        _formError = 'เลือกบริการได้ไม่เกิน ${EstimateRepository.maxServices} รายการ';
        return;
      }
      _formError = null;
      _selectedCodes.add(code);
    });
  }

  @override
  void dispose() {
    _phoneController.dispose();
    _provinceController.dispose();
    _addressController.dispose();
    _issueController.dispose();
    super.dispose();
  }

  void _clearErrors() {
    if (_formError == null &&
        _issueError == null &&
        _addressError == null &&
        _provinceError == null &&
        _vehicleError == null) {
      return;
    }
    setState(() {
      _formError = null;
      _issueError = null;
      _addressError = null;
      _provinceError = null;
      _vehicleError = null;
    });
  }

  Future<void> _submit() async {
    if (_isSending) {
      return;
    }
    setState(() {
      _isSending = true;
      _formError = null;
      _issueError = null;
      _addressError = null;
      _provinceError = null;
      _vehicleError = null;
    });

    try {
      final created = await widget.repository.create(
        vehicleType: _vehicleType,
        contactPhone: _phoneController.text,
        province: _provinceController.text,
        addressLine: _addressController.text,
        issueDescription: _issueController.text,
        vehicleId: _selectedVehicleId ?? '',
        serviceCodes: _selectedCodes.toList(),
      );
      if (!mounted) {
        return;
      }
      Navigator.of(context).pushReplacement(
        MaterialPageRoute<void>(
          builder: (_) => RequestDetailPage(repository: widget.repository, request: created),
        ),
      );
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      final issueError = error.fieldError('issueDescription');
      final addressError = error.fieldError('addressLine');
      final provinceError = error.fieldError('province');
      final vehicleError = error.fieldError('vehicleId');
      final otherError = error.fieldError('vehicleType') ??
          error.fieldError('contactPhone') ??
          error.fieldError('serviceCodes');
      final hasFieldError = issueError != null ||
          addressError != null ||
          provinceError != null ||
          vehicleError != null;

      setState(() {
        _isSending = false;
        _issueError = issueError;
        _addressError = addressError;
        _provinceError = provinceError;
        _vehicleError = vehicleError;
        _formError = otherError ?? (hasFieldError ? null : error.message);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Scaffold(
      appBar: AppBar(title: const Text('เรียกรถสไลด์ / ช่างนอกสถานที่')),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.lg,
          AppSpacing.md,
          AppSpacing.lg,
          AppSpacing.xl,
        ),
        children: [
          Text(
            'บอกอาการและสถานที่ให้ช่างไปหา อู่ที่ว่างจะรับงานและแจ้งความคืบหน้าให้คุณ',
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
            onSelectionChanged: (values) => _changeVehicleType(values.first),
          ),
          if (_vehicles.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.lg),
            Text('รถของฉัน (ไม่บังคับ)', style: textTheme.bodySmall),
            const SizedBox(height: AppSpacing.sm),
            DropdownButtonFormField<String?>(
              initialValue: _selectedVehicleId,
              isExpanded: true,
              decoration: const InputDecoration(
                hintText: 'ไม่ระบุรถ',
              ),
              items: [
                const DropdownMenuItem<String?>(value: null, child: Text('ไม่ระบุรถ')),
                for (final vehicle in _vehicles)
                  DropdownMenuItem<String?>(
                    value: vehicle.id,
                    child: Text(
                      vehicle.plateNumber.trim().isEmpty
                          ? vehicle.title
                          : '${vehicle.title} · ${vehicle.plateNumber}',
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
              ],
              onChanged: _isSending ? null : _selectVehicle,
            ),
            if (_vehicleError != null) ...[
              const SizedBox(height: AppSpacing.xs),
              Text(
                _vehicleError!,
                style: textTheme.bodySmall?.copyWith(color: AppColors.danger),
              ),
            ],
          ],
          if (_services.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.lg),
            Text('บริการที่ต้องการ (ไม่บังคับ)', style: textTheme.bodySmall),
            const SizedBox(height: AppSpacing.sm),
            Wrap(
              spacing: AppSpacing.sm,
              runSpacing: AppSpacing.sm,
              children: [
                for (final service in _services)
                  FilterChip(
                    label: Text(service.name, style: textTheme.bodySmall),
                    selected: _selectedCodes.contains(service.code),
                    onSelected: _isSending ? null : (_) => _toggleCode(service.code),
                  ),
              ],
            ),
          ],
          const SizedBox(height: AppSpacing.lg),
          TextField(
            controller: _issueController,
            maxLines: 3,
            minLines: 2,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'อาการหรือสิ่งที่ต้องการให้ช่วย',
              hintText: 'เช่น รถสตาร์ทไม่ติด ยางแบนกลางทาง',
              errorText: _issueError,
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            controller: _addressController,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'สถานที่ให้ช่างไปหา',
              hintText: 'เช่น ปากซอยลาดพร้าว 88',
              errorText: _addressError,
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            controller: _provinceController,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'จังหวัด',
              hintText: 'เช่น กรุงเทพมหานคร',
              errorText: _provinceError,
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            controller: _phoneController,
            keyboardType: TextInputType.phone,
            onChanged: (_) => _clearErrors(),
            decoration: const InputDecoration(
              labelText: 'เบอร์โทรติดต่อ (ไม่บังคับ)',
              hintText: '08xxxxxxxx',
            ),
          ),
          if (_formError != null) ...[
            const SizedBox(height: AppSpacing.md),
            Text(_formError!, style: textTheme.bodySmall?.copyWith(color: AppColors.danger)),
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
                : const Icon(Icons.send_rounded, size: 18),
            label: Text(_isSending ? 'กำลังส่งคำขอ' : 'ส่งคำขอ'),
          ),
        ],
      ),
    );
  }
}
