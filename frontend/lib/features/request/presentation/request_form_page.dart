import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../data/service_request_repository.dart';
import 'request_detail_page.dart';

/// Form that creates a call for a mobile technician or a tow truck.
class RequestFormPage extends StatefulWidget {
  const RequestFormPage({super.key, required this.repository});

  final ServiceRequestRepository repository;

  @override
  State<RequestFormPage> createState() => _RequestFormPageState();
}

class _RequestFormPageState extends State<RequestFormPage> {
  final TextEditingController _phoneController = TextEditingController();
  final TextEditingController _provinceController = TextEditingController();
  final TextEditingController _addressController = TextEditingController();
  final TextEditingController _issueController = TextEditingController();

  String _vehicleType = 'car';
  bool _isSending = false;
  String? _formError;
  String? _issueError;
  String? _addressError;
  String? _provinceError;

  @override
  void dispose() {
    _phoneController.dispose();
    _provinceController.dispose();
    _addressController.dispose();
    _issueController.dispose();
    super.dispose();
  }

  void _clearErrors() {
    if (_formError == null && _issueError == null && _addressError == null && _provinceError == null) {
      return;
    }
    setState(() {
      _formError = null;
      _issueError = null;
      _addressError = null;
      _provinceError = null;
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
    });

    try {
      final created = await widget.repository.create(
        vehicleType: _vehicleType,
        contactPhone: _phoneController.text,
        province: _provinceController.text,
        addressLine: _addressController.text,
        issueDescription: _issueController.text,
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
      final otherError = error.fieldError('vehicleType') ??
          error.fieldError('contactPhone') ??
          error.fieldError('serviceCodes');
      final hasFieldError = issueError != null || addressError != null || provinceError != null;

      setState(() {
        _isSending = false;
        _issueError = issueError;
        _addressError = addressError;
        _provinceError = provinceError;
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
            onSelectionChanged: (values) {
              setState(() => _vehicleType = values.first);
            },
          ),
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
