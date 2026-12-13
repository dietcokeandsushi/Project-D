import '../../../core/api/api_client.dart';
import '../../../core/api/api_exception.dart';
import '../../../core/config/app_config.dart';
import '../../../core/realtime/service_request_socket.dart';
import '../../../core/storage/token_storage.dart';
import '../../../shared/formatters.dart';
import '../../../shared/models/shop_review.dart';

/// One status change in the history of a request.
class ServiceRequestEvent {
  const ServiceRequestEvent({
    required this.status,
    required this.note,
    required this.at,
  });

  factory ServiceRequestEvent.fromJson(Map<String, dynamic> json) {
    return ServiceRequestEvent(
      status: json['status']?.toString() ?? '',
      note: json['note']?.toString() ?? '',
      at: DateTime.tryParse(json['at']?.toString() ?? '') ?? DateTime.now(),
    );
  }

  final String status;
  final String note;
  final DateTime at;

  String get timeText => formatDateTime(at);
}

/// One photo attached to a request.
class ServiceRequestImage {
  const ServiceRequestImage({
    required this.id,
    required this.url,
    required this.uploadedBy,
    required this.at,
  });

  factory ServiceRequestImage.fromJson(Map<String, dynamic> json) {
    return ServiceRequestImage(
      id: json['id']?.toString() ?? '',
      url: json['url']?.toString() ?? '',
      uploadedBy: json['uploadedBy']?.toString() ?? '',
      at: DateTime.tryParse(json['at']?.toString() ?? '') ?? DateTime.now(),
    );
  }

  final String id;
  final String url;
  final String uploadedBy;
  final DateTime at;

  String get fullUrl => AppConfig.mediaUrl(url);
}

/// One line of a repair quote.
class QuoteLine {
  const QuoteLine({required this.name, required this.price});

  factory QuoteLine.fromJson(Map<String, dynamic> json) {
    return QuoteLine(
      name: json['name']?.toString() ?? '',
      price: (json['price'] as num?)?.toInt() ?? 0,
    );
  }

  final String name;
  final int price;

  String get priceText => '${formatBaht(price)} บาท';
}

/// The price a shop offers for one request.
class ServiceQuoteItem {
  const ServiceQuoteItem({
    required this.id,
    required this.status,
    required this.items,
    required this.total,
    required this.note,
    required this.createdAt,
  });

  factory ServiceQuoteItem.fromJson(Map<String, dynamic> json) {
    final items = json['items'];

    return ServiceQuoteItem(
      id: json['id']?.toString() ?? '',
      status: json['status']?.toString() ?? 'pending',
      items: items is List
          ? items
              .whereType<Map>()
              .map((item) => QuoteLine.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
      total: (json['total'] as num?)?.toInt() ?? 0,
      note: json['note']?.toString() ?? '',
      createdAt: DateTime.tryParse(json['createdAt']?.toString() ?? '') ?? DateTime.now(),
    );
  }

  final String id;
  final String status;
  final List<QuoteLine> items;
  final int total;
  final String note;
  final DateTime createdAt;

  bool get isPending => status == 'pending';

  String get statusText {
    switch (status) {
      case 'accepted':
        return 'ลูกค้าอนุมัติแล้ว';
      case 'rejected':
        return 'ลูกค้าปฏิเสธ';
    }
    return 'รอลูกค้าอนุมัติ';
  }

  String get totalText => '${formatBaht(total)} บาท';

  String get createdText => formatDateTime(createdAt);
}

/// A call for a mobile technician or a tow truck.
class ServiceRequestItem {
  const ServiceRequestItem({
    required this.id,
    required this.vehicleType,
    required this.status,
    required this.contactPhone,
    required this.province,
    required this.addressLine,
    required this.issueDescription,
    required this.cancelReason,
    required this.createdAt,
    required this.history,
    required this.images,
  });

  factory ServiceRequestItem.fromJson(Map<String, dynamic> json) {
    final history = json['history'];
    final images = json['images'];

    return ServiceRequestItem(
      id: json['id']?.toString() ?? '',
      vehicleType: json['vehicleType']?.toString() ?? 'car',
      status: json['status']?.toString() ?? 'pending',
      contactPhone: json['contactPhone']?.toString() ?? '',
      province: json['province']?.toString() ?? '',
      addressLine: json['addressLine']?.toString() ?? '',
      issueDescription: json['issueDescription']?.toString() ?? '',
      cancelReason: json['cancelReason']?.toString() ?? '',
      createdAt: DateTime.tryParse(json['createdAt']?.toString() ?? '') ?? DateTime.now(),
      history: history is List
          ? history
              .whereType<Map>()
              .map((item) => ServiceRequestEvent.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
      images: images is List
          ? images
              .whereType<Map>()
              .map((item) => ServiceRequestImage.fromJson(Map<String, dynamic>.from(item)))
              .toList()
          : const [],
    );
  }

  final String id;
  final String vehicleType;
  final String status;
  final String contactPhone;
  final String province;
  final String addressLine;
  final String issueDescription;
  final String cancelReason;
  final DateTime createdAt;
  final List<ServiceRequestEvent> history;
  final List<ServiceRequestImage> images;

  String get vehicleTypeText => vehicleType == 'motorcycle' ? 'จักรยานยนต์' : 'รถยนต์';

  String get addressText {
    final parts = [addressLine, province].where((part) => part.trim().isNotEmpty).toList();
    return parts.join(' ');
  }

  String get createdText => formatDateTime(createdAt);

  /// The customer may cancel until the technician arrives.
  bool get canCancel => status == 'pending' || status == 'accepted' || status == 'onTheWay';

  bool get isFinished => status == 'completed' || status == 'cancelled';
}

/// Calls the service request endpoints.
class ServiceRequestRepository {
  ServiceRequestRepository(this._apiClient, {TokenStorage? tokenStorage})
      : _tokenStorage = tokenStorage;

  final ApiClient _apiClient;
  final TokenStorage? _tokenStorage;

  /// Starts (or returns) the live connection for one screen.
  /// [onEvent] runs when a request the user may see changes.
  /// Call `socket.stop()` when the screen closes.
  ServiceRequestSocket liveSocket(
    void Function(ServiceRequestPush event) onEvent, {
    void Function()? onConnected,
  }) {
    final storage = _tokenStorage;
    if (storage == null) {
      throw StateError('ServiceRequestRepository needs TokenStorage for live updates');
    }
    return ServiceRequestSocket(
      tokenStorage: storage,
      onEvent: onEvent,
      onConnected: onConnected,
    );
  }

  Future<ServiceRequestItem> create({
    required String vehicleType,
    required String contactPhone,
    required String province,
    required String addressLine,
    required String issueDescription,
    String vehicleId = '',
    List<String> serviceCodes = const [],
  }) async {
    final body = await _apiClient.post('/service-requests', body: {
      'vehicleType': vehicleType,
      'contactPhone': contactPhone.trim(),
      'province': province.trim(),
      'addressLine': addressLine.trim(),
      'issueDescription': issueDescription.trim(),
      if (vehicleId.trim().isNotEmpty) 'vehicleId': vehicleId.trim(),
      if (serviceCodes.isNotEmpty) 'serviceCodes': serviceCodes,
    });
    return ServiceRequestItem.fromJson(body);
  }

  Future<List<ServiceRequestItem>> fetchMine() async {
    final body = await _apiClient.get('/service-requests/mine', query: {'pageSize': '20'});
    return _items(body);
  }

  /// Pending requests that no shop has taken yet.
  Future<List<ServiceRequestItem>> fetchAvailable({String province = ''}) async {
    final body = await _apiClient.get('/service-requests/available', query: {
      'pageSize': '20',
      if (province.trim().isNotEmpty) 'province': province.trim(),
    });
    return _items(body);
  }

  /// Jobs the shop of the logged-in owner has already taken.
  Future<List<ServiceRequestItem>> fetchShopJobs() async {
    final body = await _apiClient.get('/service-requests/shop-jobs', query: {'pageSize': '20'});
    return _items(body);
  }

  Future<ServiceRequestItem> fetchOne(String id) async {
    final body = await _apiClient.get('/service-requests/$id');
    return ServiceRequestItem.fromJson(body);
  }

  /// Takes a pending request for the shop of the logged-in owner.
  Future<ServiceRequestItem> accept(String id) async {
    final body = await _apiClient.post('/service-requests/$id/accept', body: const {});
    return ServiceRequestItem.fromJson(body);
  }

  /// Moves a request the shop owns to the next status.
  Future<ServiceRequestItem> changeStatus(String id, String status, {String note = ''}) async {
    final body = await _apiClient.put('/service-requests/$id/status', body: {
      'status': status,
      if (note.trim().isNotEmpty) 'note': note.trim(),
    });
    return ServiceRequestItem.fromJson(body);
  }

  List<ServiceRequestItem> _items(Map<String, dynamic> body) {
    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items
        .whereType<Map>()
        .map((item) => ServiceRequestItem.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }

  /// Quotes a shop made for one request.
  Future<List<ServiceQuoteItem>> fetchQuotes(String id) async {
    final body = await _apiClient.get('/service-requests/$id/quotes');
    final items = body['items'];
    if (items is! List) {
      return const [];
    }
    return items
        .whereType<Map>()
        .map((item) => ServiceQuoteItem.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }

  /// The shop of the logged-in owner offers a price for a job it took.
  Future<ServiceQuoteItem> createQuote(
    String id, {
    required List<QuoteLine> items,
    String note = '',
  }) async {
    final body = await _apiClient.post('/service-requests/$id/quotes', body: {
      'items': [
        for (final item in items) {'name': item.name, 'price': item.price},
      ],
      if (note.trim().isNotEmpty) 'note': note.trim(),
    });
    return ServiceQuoteItem.fromJson(body);
  }

  /// The customer approves or refuses one quote.
  Future<ServiceQuoteItem> decideQuote(
    String requestId,
    String quoteId, {
    required bool approve,
  }) async {
    final action = approve ? 'approve' : 'reject';
    final body = await _apiClient.post('/service-requests/$requestId/quotes/$quoteId/$action');
    return ServiceQuoteItem.fromJson(body);
  }

  /// The review of one request, or null when it has none.
  Future<ShopReview?> fetchReview(String id) async {
    try {
      final body = await _apiClient.get('/service-requests/$id/review');
      return ShopReview.fromJson(body);
    } on ApiException catch (error) {
      if (error.statusCode == 404) {
        return null;
      }
      rethrow;
    }
  }

  /// The customer rates the shop of a finished request. Works once per request.
  Future<ShopReview> createReview(
    String id, {
    required int rating,
    String comment = '',
  }) async {
    final body = await _apiClient.post('/service-requests/$id/review', body: {
      'rating': rating,
      if (comment.trim().isNotEmpty) 'comment': comment.trim(),
    });
    return ShopReview.fromJson(body);
  }

  /// Adds one photo to a request.
  Future<ServiceRequestItem> uploadImage(
    String id, {
    required List<int> bytes,
    required String filename,
  }) async {
    final body = await _apiClient.postFile(
      '/service-requests/$id/images',
      bytes: bytes,
      filename: filename,
    );
    return ServiceRequestItem.fromJson(body);
  }

  Future<ServiceRequestItem> cancel(String id, {String reason = ''}) async {
    final body = await _apiClient.post('/service-requests/$id/cancel', body: {
      if (reason.trim().isNotEmpty) 'reason': reason.trim(),
    });
    return ServiceRequestItem.fromJson(body);
  }
}
