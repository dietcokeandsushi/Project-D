import '../../../core/api/api_client.dart';
import '../../../core/realtime/service_request_socket.dart';
import '../../../core/storage/token_storage.dart';
import '../../../shared/formatters.dart';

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
  });

  factory ServiceRequestItem.fromJson(Map<String, dynamic> json) {
    final history = json['history'];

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
  }) async {
    final body = await _apiClient.post('/service-requests', body: {
      'vehicleType': vehicleType,
      'contactPhone': contactPhone.trim(),
      'province': province.trim(),
      'addressLine': addressLine.trim(),
      'issueDescription': issueDescription.trim(),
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

  Future<ServiceRequestItem> cancel(String id, {String reason = ''}) async {
    final body = await _apiClient.post('/service-requests/$id/cancel', body: {
      if (reason.trim().isNotEmpty) 'reason': reason.trim(),
    });
    return ServiceRequestItem.fromJson(body);
  }
}
