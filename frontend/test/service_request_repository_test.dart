// ignore_for_file: library_private_types_in_public_api

import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vehicle_assist/core/api/api_client.dart';
import 'package:vehicle_assist/core/api/api_exception.dart';
import 'package:vehicle_assist/core/storage/token_storage.dart';
import 'package:vehicle_assist/features/request/data/service_request_repository.dart';

class _Recorded {
  _Recorded(this.method, this.url, this.body);

  final String method;
  final Uri url;
  final String body;
}

class Harness {
  Harness(this.repo, this.calls);

  final ServiceRequestRepository repo;
  final List<_Recorded> calls;
}

Harness build(http.Response Function(http.Request request) handler) {
  TestWidgetsFlutterBinding.ensureInitialized();
  final memory = <String, String>{
    'accessToken': 'tok',
    'expiresAt': DateTime.now().toUtc().add(const Duration(hours: 1)).toIso8601String(),
  };
  TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger.setMockMethodCallHandler(
    const MethodChannel('plugins.it_nomads.com/flutter_secure_storage'),
    (call) async {
      final args = (call.arguments as Map?)?.cast<String, dynamic>() ?? {};
      switch (call.method) {
        case 'read':
          return memory[args['key']];
        case 'write':
          memory[args['key'] as String] = args['value']?.toString() ?? '';
          return null;
        case 'delete':
          memory.remove(args['key']);
          return null;
        case 'deleteAll':
          memory.clear();
          return null;
        case 'containsKey':
          return memory.containsKey(args['key']);
        case 'readAll':
          return memory;
        default:
          return null;
      }
    },
  );

  final calls = <_Recorded>[];
  final client = ApiClient(
    tokenStorage: TokenStorage(),
    httpClient: MockClient((request) async {
      calls.add(_Recorded(request.method, request.url, request.body));
      return handler(request);
    }),
  );
  return Harness(ServiceRequestRepository(client), calls);
}

http.Response jsonResponse(Map<String, dynamic> body, int status) {
  return http.Response(
    utf8.decode(utf8.encode(jsonEncode(body))),
    status,
    headers: {'content-type': 'application/json; charset=utf-8'},
  );
}

void main() {
  group('fetchShopJobs', () {
    test('calls GET shop-jobs and parses the paged items', () async {
      final h = build((request) {
        return jsonResponse({
          'items': [
            {'id': 'r1', 'status': 'accepted', 'vehicleType': 'car'},
            {'id': 'r2', 'status': 'onTheWay', 'vehicleType': 'motorcycle'},
          ],
          'page': 1,
          'pageSize': 20,
          'totalCount': 2,
        }, 200);
      });

      final jobs = await h.repo.fetchShopJobs();

      expect(h.calls, hasLength(1));
      expect(h.calls.single.method, 'GET');
      expect(h.calls.single.url.path, endsWith('/service-requests/shop-jobs'));
      expect(h.calls.single.url.queryParameters['pageSize'], '20');
      expect(jobs, hasLength(2));
      expect(jobs.first.id, 'r1');
      expect(jobs.first.status, 'accepted');
      expect(jobs.last.vehicleTypeText, 'จักรยานยนต์');
    });
  });

  group('accept', () {
    test('sends POST with empty body to the accept endpoint', () async {
      final h = build((request) {
        return jsonResponse({'id': 'r1', 'status': 'accepted'}, 200);
      });

      final item = await h.repo.accept('r1');

      expect(h.calls.single.method, 'POST');
      expect(h.calls.single.url.path, endsWith('/service-requests/r1/accept'));
      expect(h.calls.single.body, '{}');
      expect(item.status, 'accepted');
    });

    test('a lost race surfaces as an ApiException with the status field', () async {
      final h = build((request) {
        return jsonResponse({
          'type': 'about:blank',
          'title': 'งานนี้มีอู่รับไปแล้ว',
          'status': 422,
          'errors': {
            'status': ['งานนี้มีอู่รับไปแล้ว'],
          },
        }, 422);
      });

      await expectLater(
        h.repo.accept('r1'),
        throwsA(
          isA<ApiException>()
              .having((e) => e.statusCode, 'statusCode', 422)
              .having((e) => e.fields['status'], 'fields', contains('งานนี้มีอู่รับไปแล้ว')),
        ),
      );
    });
  });

  group('create', () {
    test('sends the chosen vehicle and service codes', () async {
      final h = build((request) {
        return jsonResponse({'id': 'r1', 'status': 'pending'}, 201);
      });

      await h.repo.create(
        vehicleType: 'car',
        contactPhone: '0812345678',
        province: 'กรุงเทพมหานคร',
        addressLine: 'ถนนพระราม 9',
        issueDescription: 'เบรกมีเสียง',
        vehicleId: 'v1',
        serviceCodes: ['BRAKE_PAD_REPLACE'],
      );

      final body = jsonDecode(h.calls.single.body) as Map<String, dynamic>;
      expect(h.calls.single.method, 'POST');
      expect(h.calls.single.url.path, endsWith('/service-requests'));
      expect(body['vehicleId'], 'v1');
      expect(body['serviceCodes'], ['BRAKE_PAD_REPLACE']);
    });

    test('leaves the optional fields out when they are empty', () async {
      final h = build((request) {
        return jsonResponse({'id': 'r1', 'status': 'pending'}, 201);
      });

      await h.repo.create(
        vehicleType: 'motorcycle',
        contactPhone: '',
        province: 'เชียงใหม่',
        addressLine: 'ถนนนิมมาน',
        issueDescription: 'ยางแบน',
      );

      final body = jsonDecode(h.calls.single.body) as Map<String, dynamic>;
      expect(body.containsKey('vehicleId'), isFalse);
      expect(body.containsKey('serviceCodes'), isFalse);
    });
  });

}
