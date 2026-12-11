/// Error from the API, built from an RFC 7807 ProblemDetails body.
class ApiException implements Exception {
  ApiException({
    required this.statusCode,
    required this.message,
    this.fields = const {},
    this.correlationId,
  });

  /// Use this when the device cannot reach the server.
  factory ApiException.network(String message) {
    return ApiException(statusCode: 0, message: message);
  }

  factory ApiException.fromProblem(int statusCode, Map<String, dynamic> body) {
    final fields = <String, List<String>>{};
    final rawErrors = body['errors'];

    if (rawErrors is Map) {
      rawErrors.forEach((key, value) {
        if (value is List) {
          fields[key.toString()] = value.map((item) => item.toString()).toList();
        }
      });
    }

    final detail = body['detail']?.toString();
    final title = body['title']?.toString();

    return ApiException(
      statusCode: statusCode,
      message: detail ?? title ?? 'เกิดข้อผิดพลาด กรุณาลองใหม่',
      fields: fields,
      correlationId: body['correlationId']?.toString(),
    );
  }

  final int statusCode;
  final String message;
  final Map<String, List<String>> fields;
  final String? correlationId;

  bool get isUnauthorized => statusCode == 401;

  /// First message for one field, or null.
  String? fieldError(String fieldName) {
    final messages = fields[fieldName];
    if (messages == null || messages.isEmpty) {
      return null;
    }
    return messages.first;
  }

  @override
  String toString() => message;
}
