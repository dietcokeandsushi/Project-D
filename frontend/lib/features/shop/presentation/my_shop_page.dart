import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/shop_repository.dart';

/// Shows and edits the shop of the logged-in owner on the real API.
class MyShopPage extends StatefulWidget {
  const MyShopPage({super.key, required this.shopRepository});

  final ShopRepository shopRepository;

  @override
  State<MyShopPage> createState() => _MyShopPageState();
}

class _MyShopPageState extends State<MyShopPage> {
  ShopDetail? _shop;
  bool _isLoading = true;
  bool _hasNoShop = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _error = null;
      _hasNoShop = false;
    });
    try {
      final shop = await widget.shopRepository.fetchMine();
      if (!mounted) {
        return;
      }
      setState(() {
        _shop = shop;
        _isLoading = false;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isLoading = false;
        if (error.statusCode == 404) {
          _hasNoShop = true;
        } else {
          _error = error.message;
        }
      });
    }
  }

  Future<void> _openForm({ShopDetail? shop}) async {
    final changed = await Navigator.of(context).push<bool>(
      MaterialPageRoute<bool>(
        builder: (_) => MyShopFormPage(
          shopRepository: widget.shopRepository,
          shop: shop,
        ),
      ),
    );
    if (changed == true && mounted) {
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('ร้านของฉัน')),
      body: _buildBody(),
    );
  }

  Widget _buildBody() {
    if (_isLoading) {
      return const LoadingView(message: 'กำลังโหลดข้อมูลร้าน');
    }
    if (_error != null) {
      return ErrorView(message: _error!, onRetry: _load);
    }
    if (_hasNoShop || _shop == null) {
      return ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: [
          const SizedBox(height: 80),
          const EmptyView(message: 'ยังไม่มีร้านในบัญชีของคุณ'),
          const SizedBox(height: AppSpacing.md),
          OutlinedButton.icon(
            onPressed: () => _openForm(),
            icon: const Icon(Icons.storefront_rounded, size: 18),
            label: const Text('สร้างร้านของฉัน'),
          ),
        ],
      );
    }

    final shop = _shop!;
    final textTheme = Theme.of(context).textTheme;

    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.lg,
          AppSpacing.md,
          AppSpacing.lg,
          AppSpacing.xl,
        ),
        children: [
          Container(
            padding: const EdgeInsets.all(AppSpacing.lg),
            decoration: BoxDecoration(
              color: AppColors.surface,
              borderRadius: BorderRadius.circular(AppRadius.card),
              border: Border.all(color: AppColors.divider),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(child: Text(shop.name, style: textTheme.titleLarge)),
                    if (shop.isVerified)
                      const Icon(Icons.verified_rounded, size: 18, color: AppColors.accent),
                  ],
                ),
                const SizedBox(height: AppSpacing.xs),
                Text(
                  shop.addressText.isEmpty ? 'ยังไม่ได้ระบุที่อยู่' : shop.addressText,
                  style: textTheme.bodySmall,
                ),
                const SizedBox(height: AppSpacing.sm),
                Row(
                  children: [
                    Text(
                      shop.isOpen ? 'เปิดอยู่' : 'ปิดอยู่',
                      style: textTheme.bodySmall?.copyWith(
                        color: shop.isOpen ? AppColors.success : AppColors.textSecondary,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const SizedBox(width: AppSpacing.md),
                    Text(
                      shop.queueText,
                      style: textTheme.bodySmall?.copyWith(
                        color: shop.queueStatus == 'available'
                            ? AppColors.textSecondary
                            : AppColors.warning,
                      ),
                    ),
                    const SizedBox(width: AppSpacing.md),
                    Text(shop.ratingText, style: textTheme.bodySmall),
                  ],
                ),
                if (shop.description.isNotEmpty) ...[
                  const SizedBox(height: AppSpacing.md),
                  Text(shop.description, style: textTheme.bodyMedium),
                ],
                const SizedBox(height: AppSpacing.md),
                Row(
                  children: [
                    const Icon(Icons.call_outlined, size: 18, color: AppColors.textSecondary),
                    const SizedBox(width: AppSpacing.sm),
                    Text(
                      shop.phone.isEmpty ? 'ยังไม่ได้ระบุเบอร์โทร' : shop.phone,
                      style: textTheme.bodyMedium,
                    ),
                  ],
                ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          Text('บริการที่รับ', style: textTheme.titleMedium),
          const SizedBox(height: AppSpacing.sm),
          if (shop.services.isEmpty)
            const EmptyView(message: 'ยังไม่ได้ระบุบริการของร้าน')
          else
            Wrap(
              spacing: AppSpacing.sm,
              runSpacing: AppSpacing.sm,
              children: shop.services
                  .map(
                    (service) => Chip(
                      label: Text(service, style: textTheme.bodySmall),
                      backgroundColor: AppColors.surface,
                      side: const BorderSide(color: AppColors.divider),
                    ),
                  )
                  .toList(),
            ),
          const SizedBox(height: AppSpacing.xl),
          FilledButton.icon(
            onPressed: () => _openForm(shop: shop),
            icon: const Icon(Icons.edit_rounded, size: 18),
            label: const Text('แก้ไขข้อมูลร้าน'),
          ),
        ],
      ),
    );
  }
}

/// Add or edit the shop of the logged-in owner.
class MyShopFormPage extends StatefulWidget {
  const MyShopFormPage({
    super.key,
    required this.shopRepository,
    this.shop,
  });

  final ShopRepository shopRepository;

  /// Null when creating a new shop.
  final ShopDetail? shop;

  @override
  State<MyShopFormPage> createState() => _MyShopFormPageState();
}

class _MyShopFormPageState extends State<MyShopFormPage> {
  final TextEditingController _nameController = TextEditingController();
  final TextEditingController _descriptionController = TextEditingController();
  final TextEditingController _phoneController = TextEditingController();
  final TextEditingController _addressLineController = TextEditingController();
  final TextEditingController _subDistrictController = TextEditingController();
  final TextEditingController _districtController = TextEditingController();
  final TextEditingController _provinceController = TextEditingController();
  final TextEditingController _servicesController = TextEditingController();

  bool _isOpen = true;
  String _queueStatus = 'available';
  bool _isSending = false;
  String? _formError;
  String? _localError;
  final Map<String, String?> _fieldErrors = {};

  bool get _isEdit => widget.shop != null;

  @override
  void initState() {
    super.initState();
    final shop = widget.shop;
    if (shop != null) {
      _nameController.text = shop.name;
      _descriptionController.text = shop.description;
      _phoneController.text = shop.phone;
      _addressLineController.text = shop.addressLine;
      _subDistrictController.text = shop.subDistrict;
      _districtController.text = shop.district;
      _provinceController.text = shop.province;
      _servicesController.text = shop.services.join(', ');
      _isOpen = shop.isOpen;
      _queueStatus = shop.queueStatus;
    }
  }

  @override
  void dispose() {
    _nameController.dispose();
    _descriptionController.dispose();
    _phoneController.dispose();
    _addressLineController.dispose();
    _subDistrictController.dispose();
    _districtController.dispose();
    _provinceController.dispose();
    _servicesController.dispose();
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

  List<String> _parseServices(String text) {
    return text
        .split(RegExp(r'[,\n]'))
        .map((s) => s.trim())
        .where((s) => s.isNotEmpty)
        .toList();
  }

  Future<void> _submit() async {
    if (_isSending) {
      return;
    }
    final name = _nameController.text.trim();
    final phone = _phoneController.text.trim();
    final province = _provinceController.text.trim();

    if (name.isEmpty || phone.isEmpty || province.isEmpty) {
      setState(() => _localError = 'กรุณากรอกชื่อร้าน เบอร์โทร และจังหวัดให้ครบ');
      return;
    }

    setState(() {
      _isSending = true;
      _formError = null;
      _localError = null;
      _fieldErrors.clear();
    });

    try {
      final services = _parseServices(_servicesController.text);
      if (_isEdit) {
        await widget.shopRepository.updateMine(
          name: name,
          description: _descriptionController.text,
          phone: phone,
          addressLine: _addressLineController.text,
          subDistrict: _subDistrictController.text,
          district: _districtController.text,
          province: province,
          services: services,
          isOpen: _isOpen,
          queueStatus: _queueStatus,
        );
      } else {
        await widget.shopRepository.createMine(
          name: name,
          description: _descriptionController.text,
          phone: phone,
          addressLine: _addressLineController.text,
          subDistrict: _subDistrictController.text,
          district: _districtController.text,
          province: province,
          services: services,
          isOpen: _isOpen,
          queueStatus: _queueStatus,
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
      const knownFields = [
        'name',
        'description',
        'phone',
        'addressLine',
        'subDistrict',
        'district',
        'province',
        'queueStatus',
        'location',
      ];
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
      appBar: AppBar(title: Text(_isEdit ? 'แก้ไขข้อมูลร้าน' : 'สร้างร้านของฉัน')),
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
                ? 'แก้ไขข้อมูลร้านที่ลูกค้าเห็น'
                : 'กรอกข้อมูลร้านของคุณ ลูกค้าจะเห็นร้านนี้ในรายการอู่',
            style: textTheme.bodySmall,
          ),
          const SizedBox(height: AppSpacing.lg),
          TextField(
            key: const ValueKey('shop_name'),
            controller: _nameController,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'ชื่อร้าน',
              hintText: 'เช่น อู่ช่างสมชาย การาจ',
              errorText: _fieldErrors['name'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            key: const ValueKey('shop_description'),
            controller: _descriptionController,
            onChanged: (_) => _clearErrors(),
            minLines: 3,
            maxLines: 5,
            decoration: InputDecoration(
              labelText: 'รายละเอียดร้าน (ไม่บังคับ)',
              hintText: 'เล่าเรื่องร้านสั้น ๆ เช่น รับซ่อมเครื่องยนต์และช่วงล่าง',
              alignLabelWithHint: true,
              errorText: _fieldErrors['description'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            key: const ValueKey('shop_phone'),
            controller: _phoneController,
            keyboardType: TextInputType.phone,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'เบอร์โทรศัพท์ร้าน',
              hintText: 'เช่น 021234567',
              errorText: _fieldErrors['phone'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          Text('ที่อยู่ร้าน', style: textTheme.titleMedium),
          const SizedBox(height: AppSpacing.md),
          TextField(
            key: const ValueKey('shop_address_line'),
            controller: _addressLineController,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'ที่อยู่ / ถนน (ไม่บังคับ)',
              hintText: 'เช่น 88/9 ถนนลาดพร้าว',
              errorText: _fieldErrors['addressLine'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.md),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: TextField(
                  key: const ValueKey('shop_sub_district'),
                  controller: _subDistrictController,
                  onChanged: (_) => _clearErrors(),
                  decoration: InputDecoration(
                    labelText: 'ตำบล',
                    errorText: _fieldErrors['subDistrict'],
                    errorMaxLines: 2,
                  ),
                ),
              ),
              const SizedBox(width: AppSpacing.md),
              Expanded(
                child: TextField(
                  key: const ValueKey('shop_district'),
                  controller: _districtController,
                  onChanged: (_) => _clearErrors(),
                  decoration: InputDecoration(
                    labelText: 'อำเภอ/เขต',
                    errorText: _fieldErrors['district'],
                    errorMaxLines: 2,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.md),
          TextField(
            key: const ValueKey('shop_province'),
            controller: _provinceController,
            onChanged: (_) => _clearErrors(),
            decoration: InputDecoration(
              labelText: 'จังหวัด',
              hintText: 'เช่น กรุงเทพมหานคร',
              errorText: _fieldErrors['province'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          TextField(
            key: const ValueKey('shop_services'),
            controller: _servicesController,
            onChanged: (_) => _clearErrors(),
            minLines: 2,
            maxLines: 4,
            decoration: InputDecoration(
              labelText: 'บริการที่รับ (คั่นด้วยเครื่องหมายจุลภาค)',
              hintText: 'เช่น เปลี่ยนถ่ายน้ำมันเครื่อง, ซ่อมเครื่องยนต์',
              alignLabelWithHint: true,
              errorText: _fieldErrors['services'],
              errorMaxLines: 2,
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          SwitchListTile(
            key: const ValueKey('shop_is_open'),
            value: _isOpen,
            onChanged: (value) => setState(() => _isOpen = value),
            title: const Text('เปิดร้านอยู่ตอนนี้'),
            subtitle: const Text('ปิดสวิตช์นี้เมื่อร้านปิด ลูกค้าจะเห็นว่าร้านปิดอยู่'),
          ),
          const SizedBox(height: AppSpacing.md),
          Text('สถานะคิว', style: textTheme.bodySmall),
          const SizedBox(height: AppSpacing.sm),
          SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: 'available', label: Text('รับคิวได้')),
              ButtonSegment(value: 'busy', label: Text('คิวแน่น')),
              ButtonSegment(value: 'full', label: Text('คิวเต็ม')),
            ],
            selected: {_queueStatus},
            onSelectionChanged: (values) {
              setState(() => _queueStatus = values.first);
            },
          ),
          if (_fieldErrors['queueStatus'] != null) ...[
            const SizedBox(height: AppSpacing.xs),
            Text(
              _fieldErrors['queueStatus']!,
              style: textTheme.bodySmall?.copyWith(color: AppColors.danger),
            ),
          ],
          if (_fieldErrors['location'] != null) ...[
            const SizedBox(height: AppSpacing.xs),
            Text(
              _fieldErrors['location']!,
              style: textTheme.bodySmall?.copyWith(color: AppColors.danger),
            ),
          ],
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
            label: Text(_isSending ? 'กำลังบันทึก' : (_isEdit ? 'บันทึกการแก้ไข' : 'สร้างร้าน')),
          ),
        ],
      ),
    );
  }
}
