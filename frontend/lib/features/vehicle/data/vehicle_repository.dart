import '../../../core/api/api_client.dart';
import '../../../shared/formatters.dart';

/// One vehicle of the logged-in user.
class VehicleItem {
  const VehicleItem({
    required this.id,
    required this.vehicleType,
    required this.brand,
    required this.model,
    required this.year,
    required this.plateNumber,
    required this.currentMileage,
  });

  factory VehicleItem.fromJson(Map<String, dynamic> json) {
    return VehicleItem(
      id: json['id']?.toString() ?? '',
      vehicleType: json['vehicleType']?.toString() ?? 'car',
      brand: json['brand']?.toString() ?? '',
      model: json['model']?.toString() ?? '',
      year: (json['year'] as num?)?.toInt() ?? 0,
      plateNumber: json['plateNumber']?.toString() ?? '',
      currentMileage: (json['currentMileage'] as num?)?.toInt() ?? 0,
    );
  }

  final String id;
  final String vehicleType;
  final String brand;
  final String model;
  final int year;
  final String plateNumber;
  final int currentMileage;

  String get vehicleTypeText => vehicleType == 'motorcycle' ? 'จักรยานยนต์' : 'รถยนต์';

  String get title {
    final parts = [brand, model].where((part) => part.trim().isNotEmpty).toList();
    return parts.isEmpty ? vehicleTypeText : parts.join(' ');
  }

  /// Mileage with thousand separators, e.g. "12,345 กม.".
  String get mileageText => '${formatBaht(currentMileage)} กม.';

  /// Small summary line shown under the title.
  String get subtitle {
    final parts = <String>[
      vehicleTypeText,
      if (year > 0) year.toString(),
      if (plateNumber.trim().isNotEmpty) plateNumber.trim(),
    ];
    return parts.join(' · ');
  }
}

/// Calls the vehicle endpoints of the logged-in user.
class VehicleRepository {
  VehicleRepository(this._apiClient);

  final ApiClient _apiClient;

  Future<List<VehicleItem>> fetchMine() async {
    final body = await _apiClient.get('/vehicles', query: {'pageSize': '50'});
    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items
        .whereType<Map>()
        .map((item) => VehicleItem.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }

  Future<VehicleItem> create({
    required String vehicleType,
    required String brand,
    required String model,
    required int year,
    required String plateNumber,
    required int currentMileage,
  }) async {
    final body = await _apiClient.post('/vehicles', body: {
      'vehicleType': vehicleType,
      'brand': brand.trim(),
      'model': model.trim(),
      'year': year,
      'plateNumber': plateNumber.trim(),
      'currentMileage': currentMileage,
    });
    return VehicleItem.fromJson(body);
  }

  Future<VehicleItem> update(String id, {
    required String vehicleType,
    required String brand,
    required String model,
    required int year,
    required String plateNumber,
    required int currentMileage,
  }) async {
    final body = await _apiClient.put('/vehicles/$id', body: {
      'vehicleType': vehicleType,
      'brand': brand.trim(),
      'model': model.trim(),
      'year': year,
      'plateNumber': plateNumber.trim(),
      'currentMileage': currentMileage,
    });
    return VehicleItem.fromJson(body);
  }

  Future<void> delete(String id) async {
    await _apiClient.delete('/vehicles/$id');
  }
}
