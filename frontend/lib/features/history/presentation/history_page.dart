import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/widgets/rating_stars.dart';
import '../../../shared/widgets/state_views.dart';
import '../../request/data/service_request_repository.dart';
import '../../request/presentation/request_detail_page.dart';
import '../data/history_repository.dart';

/// Shows the maintenance reminders and the finished jobs of the customer.
class HistoryPage extends StatefulWidget {
  const HistoryPage({
    super.key,
    required this.repository,
    required this.requestRepository,
  });

  final HistoryRepository repository;
  final ServiceRequestRepository requestRepository;

  @override
  State<HistoryPage> createState() => _HistoryPageState();
}

class _HistoryPageState extends State<HistoryPage> {
  List<MaintenanceReminder> _reminders = const [];
  List<RepairHistoryItem> _items = const [];
  int _total = 0;
  int _page = 1;
  bool _isLoading = true;
  bool _isLoadingMore = false;
  String? _openingRequestId;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _error = null;
    });

    try {
      final reminders = await widget.repository.fetchReminders();
      final history = await widget.repository.fetchHistory(pageSize: 10);
      if (!mounted) {
        return;
      }
      setState(() {
        _reminders = reminders;
        _items = history.items;
        _total = history.totalCount;
        _page = 1;
        _isLoading = false;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isLoading = false;
        _error = error.message;
      });
    }
  }

  Future<void> _loadMore() async {
    setState(() => _isLoadingMore = true);
    try {
      final page = await widget.repository.fetchHistory(page: _page + 1, pageSize: 10);
      if (!mounted) {
        return;
      }
      setState(() {
        _items = [..._items, ...page.items];
        _total = page.totalCount;
        _page += 1;
        _isLoadingMore = false;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _isLoadingMore = false);
      _showMessage(error.message);
    }
  }

  Future<void> _openItem(RepairHistoryItem item) async {
    setState(() => _openingRequestId = item.requestId);
    try {
      final request = await widget.requestRepository.fetchOne(item.requestId);
      if (!mounted) {
        return;
      }
      setState(() => _openingRequestId = null);
      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => RequestDetailPage(
            repository: widget.requestRepository,
            request: request,
          ),
        ),
      );
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _openingRequestId = null);
      _showMessage(error.message);
    }
  }

  void _showMessage(String message) {
    ScaffoldMessenger.of(context)
      ..clearSnackBars()
      ..showSnackBar(SnackBar(content: Text(message)));
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Scaffold(
      appBar: AppBar(title: const Text('ประวัติการซ่อม')),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.lg,
            AppSpacing.md,
            AppSpacing.lg,
            AppSpacing.xl,
          ),
          children: [
            if (_isLoading)
              const Padding(
                padding: EdgeInsets.only(top: AppSpacing.xl),
                child: LoadingView(message: 'กำลังโหลดประวัติการซ่อม'),
              )
            else if (_error != null)
              ErrorView(message: _error!, onRetry: _load)
            else ...[
              Text('แจ้งเตือนบำรุงรักษา', style: textTheme.titleMedium),
              const SizedBox(height: AppSpacing.sm),
              if (_reminders.isEmpty)
                Text('เพิ่มรถใน "รถของฉัน" เพื่อรับการแจ้งเตือน', style: textTheme.bodySmall)
              else
                for (final reminder in _reminders) ...[
                  _ReminderCard(reminder: reminder),
                  const SizedBox(height: AppSpacing.sm),
                ],
              const SizedBox(height: AppSpacing.lg),
              Text('ประวัติการซ่อม', style: textTheme.titleMedium),
              const SizedBox(height: AppSpacing.sm),
              if (_items.isEmpty)
                const EmptyView(message: 'ยังไม่มีงานซ่อมที่เสร็จแล้ว')
              else ...[
                for (final item in _items) ...[
                  _HistoryCard(
                    item: item,
                    isBusy: _openingRequestId == item.requestId,
                    onTap: () => _openItem(item),
                  ),
                  const SizedBox(height: AppSpacing.sm),
                ],
                if (_items.length < _total)
                  TextButton.icon(
                    onPressed: _isLoadingMore ? null : _loadMore,
                    icon: _isLoadingMore
                        ? const SizedBox(
                            width: 14,
                            height: 14,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.expand_more_rounded, size: 18),
                    label: Text(
                      _isLoadingMore ? 'กำลังโหลด' : 'ดูเพิ่ม (${_items.length}/$_total)',
                    ),
                  ),
              ],
            ],
          ],
        ),
      ),
    );
  }
}

/// One maintenance reminder with a color that shows how urgent it is.
class _ReminderCard extends StatelessWidget {
  const _ReminderCard({required this.reminder});

  final MaintenanceReminder reminder;

  Color get _statusColor {
    switch (reminder.status) {
      case 'overdue':
        return AppColors.danger;
      case 'dueSoon':
        return AppColors.warning;
      case 'noHistory':
        return AppColors.textSecondary;
    }
    return AppColors.accent;
  }

  IconData get _icon {
    switch (reminder.status) {
      case 'overdue':
        return Icons.error_outline_rounded;
      case 'dueSoon':
        return Icons.notifications_active_outlined;
      case 'noHistory':
        return Icons.info_outline_rounded;
    }
    return Icons.event_available_rounded;
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Container(
      padding: const EdgeInsets.all(AppSpacing.md),
      decoration: BoxDecoration(
        color: AppColors.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: AppColors.divider),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(_icon, size: 20, color: _statusColor),
          const SizedBox(width: AppSpacing.sm),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(reminder.title, style: textTheme.bodyMedium),
                const SizedBox(height: 2),
                Text(reminder.vehicleLabel, style: textTheme.bodySmall),
                const SizedBox(height: 2),
                Text(
                  reminder.statusText,
                  style: textTheme.bodySmall?.copyWith(
                    color: _statusColor,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (reminder.dueText.isNotEmpty)
                  Text(reminder.dueText, style: textTheme.bodySmall),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// One finished job. Tapping it opens the request with its quotes and review.
class _HistoryCard extends StatelessWidget {
  const _HistoryCard({
    required this.item,
    required this.isBusy,
    required this.onTap,
  });

  final RepairHistoryItem item;
  final bool isBusy;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return InkWell(
      onTap: isBusy ? null : onTap,
      borderRadius: BorderRadius.circular(12),
      child: Container(
        padding: const EdgeInsets.all(AppSpacing.md),
        decoration: BoxDecoration(
          color: AppColors.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: AppColors.divider),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    item.shopNameText,
                    style: textTheme.bodyMedium?.copyWith(fontWeight: FontWeight.w600),
                  ),
                ),
                if (isBusy)
                  const SizedBox(
                    width: 14,
                    height: 14,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                else
                  Text(item.completedText, style: textTheme.bodySmall),
              ],
            ),
            const SizedBox(height: 2),
            Text(
              '${item.vehicleTypeText} · ${item.issueDescription}',
              style: textTheme.bodySmall,
            ),
            const SizedBox(height: AppSpacing.xs),
            Row(
              children: [
                if (item.rating > 0) ...[
                  RatingStars(rating: item.rating.toDouble(), size: 14),
                  const SizedBox(width: AppSpacing.sm),
                ],
                Expanded(
                  child: Text(
                    item.totalText,
                    style: textTheme.bodyMedium?.copyWith(color: AppColors.accent),
                  ),
                ),
              ],
            ),
            if (item.reviewComment.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.xs),
              Text('“${item.reviewComment}”', style: textTheme.bodySmall),
            ],
          ],
        ),
      ),
    );
  }
}
