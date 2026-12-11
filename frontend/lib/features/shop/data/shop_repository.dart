import '../../../core/api/api_client.dart';

/// Full shop details shown on the shop detail screen.
class ShopDetail {
  const ShopDetail({
    required this.id,
    required this.name,
    required this.description,
    required this.phone,
    required this.addressLine,
    required this.subDistrict,
    required this.district,
    required this.province,
    required this.services,
    required this.isOpen,
    required this.queueStatus,
    required this.ratingAverage,
    required this.ratingCount,
    required this.isVerified,
  });

  factory ShopDetail.fromJson(Map<String, dynamic> json) {
    final rawServices = json['services'];
    return ShopDetail(
      id: json['id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      description: json['description']?.toString() ?? '',
      phone: json['phone']?.toString() ?? '',
      addressLine: json['addressLine']?.toString() ?? '',
      subDistrict: json['subDistrict']?.toString() ?? '',
      district: json['district']?.toString() ?? '',
      province: json['province']?.toString() ?? '',
      services: rawServices is List
          ? rawServices.map((item) => item.toString()).toList()
          : const [],
      isOpen: json['isOpen'] == true,
      queueStatus: json['queueStatus']?.toString() ?? 'available',
      ratingAverage: (json['ratingAverage'] as num?)?.toDouble() ?? 0,
      ratingCount: (json['ratingCount'] as num?)?.toInt() ?? 0,
      isVerified: json['isVerified'] == true,
    );
  }

  final String id;
  final String name;
  final String description;
  final String phone;
  final String addressLine;
  final String subDistrict;
  final String district;
  final String province;
  final List<String> services;
  final bool isOpen;
  final String queueStatus;
  final double ratingAverage;
  final int ratingCount;
  final bool isVerified;

  String get areaText {
    final parts = [subDistrict, district, province]
        .where((part) => part.trim().isNotEmpty)
        .toList();
    return parts.join(', ');
  }

  String get addressText {
    final parts = [addressLine, areaText]
        .where((part) => part.trim().isNotEmpty)
        .toList();
    return parts.join(' ');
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

/// Reads and changes the shop of the logged-in owner.
class ShopRepository {
  ShopRepository(this._apiClient);

  final ApiClient _apiClient;

  Future<ShopDetail> fetchShop(String id) async {
    final body = await _apiClient.get('/shops/$id');
    return ShopDetail.fromJson(body);
  }

  /// Returns the first shop of the logged-in owner. Throws ApiException 404 when none exists.
  Future<ShopDetail> fetchMine() async {
    final body = await _apiClient.get('/shops/mine');
    return ShopDetail.fromJson(body);
  }

  Future<ShopDetail> createMine({
    required String name,
    required String description,
    required String phone,
    required String addressLine,
    required String subDistrict,
    required String district,
    required String province,
    required List<String> services,
    required bool isOpen,
    required String queueStatus,
  }) async {
    final body = await _apiClient.post('/shops', body: shopBody(
      name: name,
      description: description,
      phone: phone,
      addressLine: addressLine,
      subDistrict: subDistrict,
      district: district,
      province: province,
      services: services,
      isOpen: isOpen,
      queueStatus: queueStatus,
    ));
    return ShopDetail.fromJson(body);
  }

  Future<ShopDetail> updateMine({
    required String name,
    required String description,
    required String phone,
    required String addressLine,
    required String subDistrict,
    required String district,
    required String province,
    required List<String> services,
    required bool isOpen,
    required String queueStatus,
  }) async {
    final body = await _apiClient.put('/shops/mine', body: shopBody(
      name: name,
      description: description,
      phone: phone,
      addressLine: addressLine,
      subDistrict: subDistrict,
      district: district,
      province: province,
      services: services,
      isOpen: isOpen,
      queueStatus: queueStatus,
    ));
    return ShopDetail.fromJson(body);
  }

  static Map<String, dynamic> shopBody({
    required String name,
    required String description,
    required String phone,
    required String addressLine,
    required String subDistrict,
    required String district,
    required String province,
    required List<String> services,
    required bool isOpen,
    required String queueStatus,
  }) {
    return {
      'name': name.trim(),
      'description': description.trim(),
      'phone': phone.trim(),
      'addressLine': addressLine.trim(),
      'subDistrict': subDistrict.trim(),
      'district': district.trim(),
      'province': province.trim(),
      'services': services.map((s) => s.trim()).where((s) => s.isNotEmpty).toList(),
      'isOpen': isOpen,
      'queueStatus': queueStatus,
    };
  }
}
