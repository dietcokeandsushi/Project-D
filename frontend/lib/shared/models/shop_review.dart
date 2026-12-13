import '../formatters.dart';

/// The rating a customer gives after a finished repair job.
class ShopReview {
  const ShopReview({
    required this.id,
    required this.shopId,
    required this.requestId,
    required this.customerName,
    required this.rating,
    required this.comment,
    required this.createdAt,
  });

  factory ShopReview.fromJson(Map<String, dynamic> json) {
    return ShopReview(
      id: json['id']?.toString() ?? '',
      shopId: json['shopId']?.toString() ?? '',
      requestId: json['requestId']?.toString() ?? '',
      customerName: json['customerName']?.toString() ?? '',
      rating: (json['rating'] as num?)?.toInt() ?? 0,
      comment: json['comment']?.toString() ?? '',
      createdAt: DateTime.tryParse(json['createdAt']?.toString() ?? '') ?? DateTime.now(),
    );
  }

  final String id;
  final String shopId;
  final String requestId;
  final String customerName;
  final int rating;
  final String comment;
  final DateTime createdAt;

  /// Name shown on the shop page. The API may not know the full name.
  String get nameText => customerName.trim().isEmpty ? 'ลูกค้า' : customerName;

  String get createdText => formatDateTime(createdAt);
}
