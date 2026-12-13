import '../../../core/api/api_client.dart';
import '../../../shared/formatters.dart';

/// One finished job in the repair history of the customer.
class RepairHistoryItem {
  const RepairHistoryItem({
    required this.requestId,
    required this.vehicleId,
    required this.vehicleType,
    required this.shopId,
    required this.shopName,
    required this.province,
    required this.issueDescription,
    required this.serviceCodes,
    required this.completedAt,
    required this.total,
    required this.hasTotal,
    required this.rating,
    required this.reviewComment,
  });

  factory RepairHistoryItem.fromJson(Map<String, dynamic> json) {
    final codes = json['serviceCodes'];
    return RepairHistoryItem(
      requestId: json['requestId']?.toString() ?? '',
      vehicleId: json['vehicleId']?.toString() ?? '',
      vehicleType: json['vehicleType']?.toString() ?? 'car',
      shopId: json['shopId']?.toString() ?? '',
      shopName: json['shopName']?.toString() ?? '',
      province: json['province']?.toString() ?? '',
      issueDescription: json['issueDescription']?.toString() ?? '',
      serviceCodes: codes is List ? codes.map((item) => item.toString()).toList() : const [],
      completedAt: DateTime.tryParse(json['completedAt']?.toString() ?? '') ?? DateTime.now(),
      total: (json['total'] as num?)?.toInt() ?? 0,
      hasTotal: json['hasTotal'] == true,
      rating: (json['rating'] as num?)?.toInt() ?? 0,
      reviewComment: json['reviewComment']?.toString() ?? '',
    );
  }

  final String requestId;
  final String vehicleId;
  final String vehicleType;
  final String shopId;
  final String shopName;
  final String province;
  final String issueDescription;
  final List<String> serviceCodes;
  final DateTime completedAt;
  final int total;
  final bool hasTotal;
  final int rating;
  final String reviewComment;

  String get vehicleTypeText => vehicleType == 'motorcycle' ? 'จักรยานยนต์' : 'รถยนต์';

  String get completedText => formatDateTime(completedAt);

  String get shopNameText => shopName.trim().isEmpty ? 'ไม่ทราบชื่ออู่' : shopName;

  String get totalText => hasTotal ? '${formatBaht(total)} บาท' : 'ไม่มีการคิดค่าซ่อม';
}

/// One upcoming maintenance job of a vehicle.
class MaintenanceReminder {
  const MaintenanceReminder({
    required this.vehicleId,
    required this.vehicleLabel,
    required this.code,
    required this.title,
    required this.lastDoneAt,
    required this.dueAt,
    required this.status,
    required this.daysLeft,
  });

  factory MaintenanceReminder.fromJson(Map<String, dynamic> json) {
    return MaintenanceReminder(
      vehicleId: json['vehicleId']?.toString() ?? '',
      vehicleLabel: json['vehicleLabel']?.toString() ?? '',
      code: json['code']?.toString() ?? '',
      title: json['title']?.toString() ?? '',
      lastDoneAt: DateTime.tryParse(json['lastDoneAt']?.toString() ?? ''),
      dueAt: DateTime.tryParse(json['dueAt']?.toString() ?? ''),
      status: json['status']?.toString() ?? 'upcoming',
      daysLeft: (json['daysLeft'] as num?)?.toInt() ?? 0,
    );
  }

  final String vehicleId;
  final String vehicleLabel;
  final String code;
  final String title;
  final DateTime? lastDoneAt;
  final DateTime? dueAt;

  /// [status] is `overdue`, `dueSoon`, `upcoming` or `noHistory`.
  final String status;
  final int daysLeft;

  String get statusText {
    switch (status) {
      case 'overdue':
        return 'เลยกำหนด ${daysLeft.abs()} วัน';
      case 'dueSoon':
        return 'อีก $daysLeft วันถึงกำหนด';
      case 'noHistory':
        return 'ยังไม่มีประวัติซ่อม';
    }
    return 'อีก $daysLeft วันถึงกำหนด';
  }

  String get dueText => dueAt == null ? '' : 'กำหนด ${formatDateTime(dueAt!)}';
}

/// One page of repair history.
class RepairHistoryPage {
  const RepairHistoryPage({required this.items, required this.totalCount});

  final List<RepairHistoryItem> items;
  final int totalCount;

  bool get hasMore => items.length < totalCount;
}

/// Reads the repair history and the maintenance reminders.
class HistoryRepository {
  HistoryRepository(this._apiClient);

  final ApiClient _apiClient;

  Future<RepairHistoryPage> fetchHistory({
    String vehicleId = '',
    int page = 1,
    int pageSize = 10,
  }) async {
    final body = await _apiClient.get('/repair-history', query: {
      'page': '$page',
      'pageSize': '$pageSize',
      if (vehicleId.trim().isNotEmpty) 'vehicleId': vehicleId.trim(),
    });
    final items = body['items'];
    return RepairHistoryPage(
      items: items is List
          ? items
              .whereType<Map>()
              .map((item) => RepairHistoryItem.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
      totalCount: (body['totalCount'] as num?)?.toInt() ?? 0,
    );
  }

  Future<List<MaintenanceReminder>> fetchReminders() async {
    final body = await _apiClient.get('/maintenance-reminders');
    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items
        .whereType<Map>()
        .map((item) => MaintenanceReminder.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }
}
