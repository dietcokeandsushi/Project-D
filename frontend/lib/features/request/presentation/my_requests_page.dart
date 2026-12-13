import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/realtime/service_request_socket.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/state_views.dart';
import '../../estimate/data/estimate_repository.dart';
import '../../vehicle/data/vehicle_repository.dart';
import '../data/service_request_repository.dart';
import 'request_detail_page.dart';
import 'request_form_page.dart';
import 'request_status.dart';

/// Lists the requests of the logged-in customer.
class MyRequestsPage extends StatefulWidget {
  const MyRequestsPage({
    super.key,
    required this.repository,
    required this.vehicleRepository,
    required this.estimateRepository,
  });

  final ServiceRequestRepository repository;
  final VehicleRepository vehicleRepository;
  final EstimateRepository estimateRepository;

  @override
  State<MyRequestsPage> createState() => _MyRequestsPageState();
}

class _MyRequestsPageState extends State<MyRequestsPage> {
  List<ServiceRequestItem> _requests = const [];
  bool _isLoading = true;
  String? _error;
  DateTime? _lastCheckedAt;
  ServiceRequestSocket? _socket;

  @override
  void initState() {
    super.initState();
    _load();
    _socket = widget.repository.liveSocket(
      (event) {
        if (!mounted || !event.isRequestChanged) {
          return;
        }
        _load(silent: true);
      },
      onConnected: () {
        if (mounted) {
          _load(silent: true);
        }
      },
    )..start();
  }

  @override
  void dispose() {
    _socket?.stop();
    super.dispose();
  }

  /// Loads the requests. A silent load keeps the data on screen while it
  /// refreshes, and a failure keeps the old data too.
  Future<void> _load({bool silent = false}) async {
    if (!silent) {
      setState(() {
        _isLoading = true;
        _error = null;
      });
    }
    try {
      final requests = await widget.repository.fetchMine();
      if (!mounted) {
        return;
      }
      setState(() {
        _requests = requests;
        _isLoading = false;
        _error = null;
        _lastCheckedAt = DateTime.now();
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isLoading = false;
        if (!silent) {
          _error = error.message;
        }
      });
    }
  }

  /// Opens a page, then reloads the list because the request may have changed.
  Future<void> _open(Widget page) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => page));
    if (mounted) {
      await _load();
    }
  }

  Future<void> _openForm() => _open(
        RequestFormPage(
          repository: widget.repository,
          vehicleRepository: widget.vehicleRepository,
          estimateRepository: widget.estimateRepository,
        ),
      );

  Future<void> _openDetail(ServiceRequestItem request) =>
      _open(RequestDetailPage(repository: widget.repository, request: request));

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('คำขอของฉัน')),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: _openForm,
        icon: const Icon(Icons.add_rounded),
        label: const Text('สร้างคำขอ'),
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: _buildBody(),
      ),
    );
  }

  Widget _buildBody() {
    if (_isLoading) {
      return ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: const [
          SizedBox(height: 120),
          LoadingView(message: 'กำลังโหลดคำขอ'),
        ],
      );
    }
    if (_error != null) {
      return ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: [
          const SizedBox(height: 80),
          ErrorView(message: _error!, onRetry: _load),
        ],
      );
    }
    if (_requests.isEmpty) {
      return ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: [
          const SizedBox(height: 80),
          const EmptyView(message: 'ยังไม่มีคำขอเรียกรถสไลด์'),
          const SizedBox(height: AppSpacing.md),
          OutlinedButton.icon(
            onPressed: _openForm,
            icon: const Icon(Icons.add_rounded, size: 18),
            label: const Text('สร้างคำขอแรก'),
          ),
        ],
      );
    }

    return ListView.separated(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.lg,
        AppSpacing.md,
        AppSpacing.lg,
        AppSpacing.xl * 3,
      ),
      itemCount: _requests.length + 1,
      separatorBuilder: (_, _) => const SizedBox(height: AppSpacing.md),
      itemBuilder: (context, index) {
        if (index == 0) {
          return AutoRefreshHint(lastCheckedAt: _lastCheckedAt);
        }
        final request = _requests[index - 1];
        return _RequestCard(request: request, onTap: () => _openDetail(request));
      },
    );
  }
}

class _RequestCard extends StatelessWidget {
  const _RequestCard({required this.request, required this.onTap});

  final ServiceRequestItem request;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(AppRadius.card),
      child: Container(
        padding: const EdgeInsets.all(AppSpacing.md),
        decoration: BoxDecoration(
          color: AppColors.surface,
          borderRadius: BorderRadius.circular(AppRadius.card),
          border: Border.all(color: AppColors.divider),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    requestStatusText(request.status),
                    style: textTheme.bodyMedium?.copyWith(
                      color: requestStatusColor(request.status),
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                Text(request.createdText, style: textTheme.bodySmall),
              ],
            ),
            const SizedBox(height: AppSpacing.sm),
            Text(request.issueDescription, style: textTheme.bodyMedium, maxLines: 2, overflow: TextOverflow.ellipsis),
            const SizedBox(height: AppSpacing.xs),
            Text('${request.vehicleTypeText} · ${request.addressText}', style: textTheme.bodySmall),
          ],
        ),
      ),
    );
  }
}
