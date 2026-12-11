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

/// Reads one shop from the API.
class ShopRepository {
  ShopRepository(this._apiClient);

  final ApiClient _apiClient;

  Future<ShopDetail> fetchShop(String id) async {
    final body = await _apiClient.get('/shops/$id');
    return ShopDetail.fromJson(body);
  }
}
