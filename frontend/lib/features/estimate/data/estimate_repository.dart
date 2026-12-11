import '../../../core/api/api_client.dart';
import '../../../shared/formatters.dart';

/// One repair service with its price range in baht.
class ServiceItem {
  const ServiceItem({
    required this.id,
    required this.code,
    required this.name,
    required this.description,
    required this.category,
    required this.priceMin,
    required this.priceMax,
    required this.durationMinutes,
  });

  factory ServiceItem.fromJson(Map<String, dynamic> json) {
    return ServiceItem(
      id: json['id']?.toString() ?? '',
      code: json['code']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      description: json['description']?.toString() ?? '',
      category: json['category']?.toString() ?? '',
      priceMin: (json['priceMin'] as num?)?.toInt() ?? 0,
      priceMax: (json['priceMax'] as num?)?.toInt() ?? 0,
      durationMinutes: (json['durationMinutes'] as num?)?.toInt() ?? 0,
    );
  }

  final String id;
  final String code;
  final String name;
  final String description;
  final String category;
  final int priceMin;
  final int priceMax;
  final int durationMinutes;

  String get priceText => '${formatBaht(priceMin)}–${formatBaht(priceMax)} บาท';

  String get durationText => '$durationMinutes นาที';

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

/// One priced item in the estimate answer.
class EstimateLine {
  const EstimateLine({
    required this.code,
    required this.name,
    required this.priceMin,
    required this.priceMax,
    required this.durationMinutes,
  });

  factory EstimateLine.fromJson(Map<String, dynamic> json) {
    return EstimateLine(
      code: json['code']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      priceMin: (json['priceMin'] as num?)?.toInt() ?? 0,
      priceMax: (json['priceMax'] as num?)?.toInt() ?? 0,
      durationMinutes: (json['durationMinutes'] as num?)?.toInt() ?? 0,
    );
  }

  final String code;
  final String name;
  final int priceMin;
  final int priceMax;
  final int durationMinutes;

  String get priceText => '${formatBaht(priceMin)}–${formatBaht(priceMax)} บาท';
}

/// Answer of `POST /price-estimate`.
class EstimateResult {
  const EstimateResult({
    required this.items,
    required this.totalMin,
    required this.totalMax,
    required this.disclaimer,
  });

  factory EstimateResult.fromJson(Map<String, dynamic> json) {
    final rawItems = json['items'];
    return EstimateResult(
      items: rawItems is List
          ? rawItems
              .whereType<Map>()
              .map((item) => EstimateLine.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
      totalMin: (json['totalMin'] as num?)?.toInt() ?? 0,
      totalMax: (json['totalMax'] as num?)?.toInt() ?? 0,
      disclaimer: json['disclaimer']?.toString() ?? '',
    );
  }

  final List<EstimateLine> items;
  final int totalMin;
  final int totalMax;
  final String disclaimer;

  String get totalText => '${formatBaht(totalMin)}–${formatBaht(totalMax)} บาท';
}

/// Calls the service list and the price estimate endpoints.
class EstimateRepository {
  EstimateRepository(this._apiClient);

  final ApiClient _apiClient;

  static const int maxServices = 15;

  Future<List<ServiceItem>> fetchServices(String vehicleType) async {
    final body = await _apiClient.get('/services', query: {
      'vehicleType': vehicleType,
      'pageSize': '50',
    });

    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items
        .whereType<Map>()
        .map((item) => ServiceItem.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }

  Future<EstimateResult> estimate({
    required String vehicleType,
    required List<String> serviceCodes,
  }) async {
    final body = await _apiClient.post('/price-estimate', body: {
      'vehicleType': vehicleType,
      'serviceCodes': serviceCodes,
    });
    return EstimateResult.fromJson(body);
  }
}
