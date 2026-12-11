import '../../../core/api/api_client.dart';
import '../../../shared/formatters.dart';
import '../../home/data/home_repository.dart';

/// One symptom the user can pick for the analysis.
class SymptomOption {
  const SymptomOption({
    required this.id,
    required this.code,
    required this.title,
    required this.description,
    required this.category,
  });

  factory SymptomOption.fromJson(Map<String, dynamic> json) {
    return SymptomOption(
      id: json['id']?.toString() ?? '',
      code: json['code']?.toString() ?? '',
      title: json['title']?.toString() ?? '',
      description: json['description']?.toString() ?? '',
      category: json['category']?.toString() ?? '',
    );
  }

  final String id;
  final String code;
  final String title;
  final String description;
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

/// One repair service needed by a cause, with its price range in baht.
class CauseService {
  const CauseService({
    required this.code,
    required this.name,
    required this.priceMin,
    required this.priceMax,
  });

  factory CauseService.fromJson(Map<String, dynamic> json) {
    return CauseService(
      code: json['code']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      priceMin: (json['priceMin'] as num?)?.toInt() ?? 0,
      priceMax: (json['priceMax'] as num?)?.toInt() ?? 0,
    );
  }

  final String code;
  final String name;
  final int priceMin;
  final int priceMax;

  String get priceText => '${formatBaht(priceMin)}–${formatBaht(priceMax)} บาท';
}

/// One possible cause of the selected symptoms.
class DiagnoseCause {
  const DiagnoseCause({
    required this.id,
    required this.title,
    required this.description,
    required this.severity,
    required this.services,
  });

  factory DiagnoseCause.fromJson(Map<String, dynamic> json) {
    final rawServices = json['services'];
    final services = rawServices is List
        ? rawServices
            .whereType<Map>()
            .map((item) => CauseService.fromJson(Map<String, dynamic>.from(item)))
            .toList()
        : <CauseService>[];

    return DiagnoseCause(
      id: json['id']?.toString() ?? '',
      title: json['title']?.toString() ?? '',
      description: json['description']?.toString() ?? '',
      severity: json['severity']?.toString() ?? 'unknown',
      services: services,
    );
  }

  final String id;
  final String title;
  final String description;
  final String severity;
  final List<CauseService> services;

  String get severityText {
    switch (severity) {
      case 'low':
        return 'ความรุนแรงต่ำ';
      case 'medium':
        return 'ความรุนแรงปานกลาง';
      case 'high':
        return 'ความรุนแรงสูง';
      case 'critical':
        return 'ความรุนแรงวิกฤต';
      default:
        return 'ไม่ระบุความรุนแรง';
    }
  }
}

/// Answer of `POST /troubleshoot`.
class DiagnoseResult {
  const DiagnoseResult({
    required this.symptoms,
    required this.causes,
    required this.shops,
    required this.disclaimer,
  });

  factory DiagnoseResult.fromJson(Map<String, dynamic> json) {
    final rawSymptoms = json['symptoms'];
    final rawCauses = json['causes'];
    final rawShops = json['shops'];

    return DiagnoseResult(
      symptoms: rawSymptoms is List
          ? rawSymptoms
              .whereType<Map>()
              .map((item) => SymptomOption.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
      causes: rawCauses is List
          ? rawCauses
              .whereType<Map>()
              .map((item) => DiagnoseCause.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
      shops: rawShops is List
          ? rawShops
              .whereType<Map>()
              .map((item) => ShopSummary.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
      disclaimer: json['disclaimer']?.toString() ?? '',
    );
  }

  final List<SymptomOption> symptoms;
  final List<DiagnoseCause> causes;
  final List<ShopSummary> shops;
  final String disclaimer;
}

/// Calls the symptom list and the analysis endpoints.
class DiagnoseRepository {
  DiagnoseRepository(this._apiClient);

  final ApiClient _apiClient;

  static const int maxSymptoms = 5;

  Future<List<SymptomOption>> fetchSymptoms(String vehicleType) async {
    final body = await _apiClient.get('/symptoms', query: {
      'vehicleType': vehicleType,
      'pageSize': '50',
    });

    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items
        .whereType<Map>()
        .map((item) => SymptomOption.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }

  Future<DiagnoseResult> diagnose({
    required List<String> symptomIds,
    required String vehicleType,
  }) async {
    final body = await _apiClient.post('/troubleshoot', body: {
      'symptomIds': symptomIds,
      'vehicleType': vehicleType,
    });
    return DiagnoseResult.fromJson(body);
  }
}
