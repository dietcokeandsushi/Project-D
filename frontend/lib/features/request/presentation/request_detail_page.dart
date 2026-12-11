import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/realtime/service_request_socket.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/service_request_repository.dart';
import 'request_status.dart';

/// Shows one request with its status history as a timeline.
class RequestDetailPage extends StatefulWidget {
  const RequestDetailPage({
    super.key,
    required this.repository,
    required this.request,
  });

  final ServiceRequestRepository repository;
  final ServiceRequestItem request;

  @override
  State<RequestDetailPage> createState() => _RequestDetailPageState();
}

class _RequestDetailPageState extends State<RequestDetailPage> {
  late ServiceRequestItem _request = widget.request;
  bool _isRefreshing = false;
  bool _isCancelling = false;
  String? _error;
  DateTime? _lastCheckedAt;
  ServiceRequestSocket? _socket;

  @override
  void initState() {
    super.initState();
    _socket = widget.repository.liveSocket(
      (event) {
        if (!mounted || !event.isRequestChanged) {
          return;
        }
        if (event.requestId == _request.id) {
          _refresh(silent: true);
        }
      },
      onConnected: () {
        if (mounted) {
          _refresh(silent: true);
        }
      },
    )..start();
  }

  @override
  void dispose() {
    _socket?.stop();
    super.dispose();
  }

  /// Reloads quietly when a live change arrives or a manual refresh runs.
  /// A failure keeps the data on screen.
  Future<void> _refresh({bool silent = false}) async {
    if (!silent) {
      setState(() {
        _isRefreshing = true;
        _error = null;
      });
    }
    try {
      final latest = await widget.repository.fetchOne(_request.id);
      if (!mounted) {
        return;
      }
      setState(() {
        _request = latest;
        _isRefreshing = false;
        _error = null;
        _lastCheckedAt = DateTime.now();
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isRefreshing = false;
        if (!silent) {
          _error = error.message;
        }
      });
    }
  }

  Future<void> _cancel() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('ยกเลิกคำขอ'),
        content: const Text('ต้องการยกเลิกคำขอนี้ใช่ไหม'),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('ไม่ยกเลิก'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('ยืนยันยกเลิก'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) {
      return;
    }

    setState(() {
      _isCancelling = true;
      _error = null;
    });
    try {
      final updated = await widget.repository.cancel(_request.id);
      if (!mounted) {
        return;
      }
      setState(() {
        _request = updated;
        _isCancelling = false;
        _lastCheckedAt = DateTime.now();
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isCancelling = false;
        _error = error.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Scaffold(
      appBar: AppBar(
        title: const Text('สถานะคำขอ'),
        actions: [
          IconButton(
            tooltip: 'อัปเดตสถานะ',
            onPressed: _isRefreshing ? null : _refresh,
            icon: _isRefreshing
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.refresh_rounded, size: 20),
          ),
          const SizedBox(width: AppSpacing.sm),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _refresh,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.lg,
            AppSpacing.md,
            AppSpacing.lg,
            AppSpacing.xl,
          ),
          children: [
            AutoRefreshHint(lastCheckedAt: _lastCheckedAt),
            const SizedBox(height: AppSpacing.md),
            Container(
              padding: const EdgeInsets.all(AppSpacing.lg),
              decoration: BoxDecoration(
                color: AppColors.surface,
                borderRadius: BorderRadius.circular(16),
                border: Border.all(color: AppColors.divider),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('สถานะปัจจุบัน', style: textTheme.bodySmall),
                  const SizedBox(height: AppSpacing.xs),
                  Text(
                    requestStatusText(_request.status),
                    style: textTheme.titleLarge?.copyWith(
                      color: requestStatusColor(_request.status),
                    ),
                  ),
                  const SizedBox(height: AppSpacing.sm),
                  Text(
                    '${_request.vehicleTypeText} · แจ้งเมื่อ ${_request.createdText}',
                    style: textTheme.bodySmall,
                  ),
                ],
              ),
            ),
            if (_error != null) ...[
              const SizedBox(height: AppSpacing.md),
              ErrorView(message: _error!, onRetry: _refresh),
            ],
            const SizedBox(height: AppSpacing.lg),
            Text('ความคืบหน้า', style: textTheme.titleMedium),
            const SizedBox(height: AppSpacing.md),
            _Timeline(events: _request.history),
            const SizedBox(height: AppSpacing.lg),
            Text('รายละเอียดคำขอ', style: textTheme.titleMedium),
            const SizedBox(height: AppSpacing.md),
            Container(
              padding: const EdgeInsets.all(AppSpacing.lg),
              decoration: BoxDecoration(
                color: AppColors.surface,
                borderRadius: BorderRadius.circular(16),
                border: Border.all(color: AppColors.divider),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  _InfoRow(label: 'สถานที่', value: _request.addressText),
                  _InfoRow(label: 'อาการ', value: _request.issueDescription),
                  if (_request.contactPhone.isNotEmpty)
                    _InfoRow(label: 'เบอร์ติดต่อ', value: _request.contactPhone),
                  if (_request.cancelReason.isNotEmpty)
                    _InfoRow(label: 'เหตุผลที่ยกเลิก', value: _request.cancelReason),
                ],
              ),
            ),
            if (_request.canCancel) ...[
              const SizedBox(height: AppSpacing.lg),
              OutlinedButton.icon(
                onPressed: _isCancelling ? null : _cancel,
                icon: _isCancelling
                    ? const SizedBox(
                        width: 16,
                        height: 16,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Icon(Icons.close_rounded, size: 18),
                label: Text(_isCancelling ? 'กำลังยกเลิก' : 'ยกเลิกคำขอ'),
              ),
            ],
            if (_request.isFinished) ...[
              const SizedBox(height: AppSpacing.md),
              Text(
                'คำขอนี้ปิดแล้ว หากต้องการความช่วยเหลือใหม่ กรุณาสร้างคำขอใหม่',
                style: textTheme.bodySmall,
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _Timeline extends StatelessWidget {
  const _Timeline({required this.events});

  final List<ServiceRequestEvent> events;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    if (events.isEmpty) {
      return const EmptyView(message: 'ยังไม่มีความคืบหน้า');
    }

    return Column(
      children: [
        for (var index = 0; index < events.length; index++)
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Column(
                children: [
                  Container(
                    width: 12,
                    height: 12,
                    margin: const EdgeInsets.only(top: 4),
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: index == events.length - 1 ? AppColors.accent : AppColors.divider,
                    ),
                  ),
                  if (index != events.length - 1)
                    Container(
                      width: 2,
                      height: 44,
                      color: AppColors.divider,
                    ),
                ],
              ),
              const SizedBox(width: AppSpacing.md),
              Expanded(
                child: Padding(
                  padding: const EdgeInsets.only(bottom: AppSpacing.md),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        requestStatusText(events[index].status),
                        style: textTheme.bodyMedium?.copyWith(
                          fontWeight: index == events.length - 1 ? FontWeight.w600 : FontWeight.w400,
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(events[index].timeText, style: textTheme.bodySmall),
                      if (events[index].note.isNotEmpty) ...[
                        const SizedBox(height: 2),
                        Text(events[index].note, style: textTheme.bodySmall),
                      ],
                    ],
                  ),
                ),
              ),
            ],
          ),
      ],
    );
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.sm),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: textTheme.bodySmall),
          const SizedBox(height: 2),
          Text(value.isEmpty ? '-' : value, style: textTheme.bodyMedium),
        ],
      ),
    );
  }
}
