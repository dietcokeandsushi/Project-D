import '../../../core/api/api_client.dart';

/// Shop row shown on the home screen.
class ShopSummary {
  const ShopSummary({
    required this.id,
    required this.name,
    required this.description,
    required this.province,
    required this.district,
    required this.phone,
    required this.queueStatus,
    required this.isOpen,
    required this.ratingAverage,
    required this.ratingCount,
  });

  factory ShopSummary.fromJson(Map<String, dynamic> json) {
    return ShopSummary(
      id: json['id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      description: json['description']?.toString() ?? '',
      province: json['province']?.toString() ?? '',
      district: json['district']?.toString() ?? '',
      phone: json['phone']?.toString() ?? '',
      queueStatus: json['queueStatus']?.toString() ?? 'available',
      isOpen: json['isOpen'] == true,
      ratingAverage: (json['ratingAverage'] as num?)?.toDouble() ?? 0,
      ratingCount: (json['ratingCount'] as num?)?.toInt() ?? 0,
    );
  }

  final String id;
  final String name;
  final String description;
  final String province;
  final String district;
  final String phone;
  final String queueStatus;
  final bool isOpen;
  final double ratingAverage;
  final int ratingCount;

  String get areaText {
    final parts = [district, province].where((part) => part.trim().isNotEmpty).toList();
    return parts.join(', ');
  }

  String get queueText {
    switch (queueStatus) {
      case 'busy':
        return 'คิวแน่น';
      case 'full':
        return 'คิวเต็ม';
      default:
        return 'รับคิวได้';
    }
  }

  String get ratingText {
    if (ratingCount == 0) {
      return 'ยังไม่มีรีวิว';
    }
    return '${ratingAverage.toStringAsFixed(1)} ($ratingCount รีวิว)';
  }
}

/// Symptom row shown on the home screen.
class SymptomSummary {
  const SymptomSummary({
    required this.id,
    required this.code,
    required this.title,
    required this.category,
  });

  factory SymptomSummary.fromJson(Map<String, dynamic> json) {
    return SymptomSummary(
      id: json['id']?.toString() ?? '',
      code: json['code']?.toString() ?? '',
      title: json['title']?.toString() ?? '',
      category: json['category']?.toString() ?? '',
    );
  }

  final String id;
  final String code;
  final String title;
  final String category;

  String get categoryText {
    switch (category) {
      case 'engine':
        return 'เครื่องยนต์';
      case 'electrical':
        return 'ระบบไฟ';
      case 'brakes':
        return 'เบรก';
      case 'tires':
        return 'ยางและล้อ';
      case 'cooling':
        return 'ระบบระบายความร้อน';
      case 'suspension':
        return 'ช่วงล่าง';
      case 'aircon':
        return 'ระบบแอร์';
      case 'transmission':
        return 'ระบบส่งกำลัง';
      case 'battery':
        return 'แบตเตอรี่';
      case 'body':
        return 'ตัวถังและสี';
      case 'inspection':
        return 'ตรวจสภาพรถ';
      case 'emergency':
        return 'บริการฉุกเฉิน';
      default:
        return 'อื่น ๆ';
    }
  }
}

/// One page of the shop list.
class ShopPage {
  const ShopPage({required this.items, required this.totalCount});

  final List<ShopSummary> items;
  final int totalCount;
}

/// Reads the public home data from the API.
class HomeRepository {
  HomeRepository(this._apiClient);

  final ApiClient _apiClient;

  static const int pageSize = 10;

  Future<ShopPage> fetchShops({
    String query = '',
    String province = '',
    bool? isOpen,
    String queueStatus = '',
    int page = 1,
    int pageSize = HomeRepository.pageSize,
  }) async {
    final trimmed = query.trim();
    final body = await _apiClient.get('/shops', query: {
      'page': '$page',
      'pageSize': '$pageSize',
      if (trimmed.isNotEmpty) 'q': trimmed,
      if (province.trim().isNotEmpty) 'province': province.trim(),
      if (isOpen != null) 'isOpen': isOpen ? 'true' : 'false',
      if (queueStatus.trim().isNotEmpty) 'queueStatus': queueStatus.trim(),
    });

    final items = body['items'];
    if (items is! List) {
      return const ShopPage(items: [], totalCount: 0);
    }
    return ShopPage(
      items: items
          .whereType<Map>()
          .map((item) => ShopSummary.fromJson(Map<String, dynamic>.from(item)))
          .toList(),
      totalCount: (body['totalCount'] as num?)?.toInt() ?? 0,
    );
  }

  /// Returns the provinces that have shops, for the filter menu.
  Future<List<String>> fetchProvinces() async {
    final body = await _apiClient.get('/shops/provinces');
    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items.whereType<String>().toList();
  }

  Future<List<SymptomSummary>> fetchSymptoms() async {
    final body = await _apiClient.get('/symptoms', query: {'pageSize': '8'});

    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items
        .whereType<Map>()
        .map((item) => SymptomSummary.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }
}
