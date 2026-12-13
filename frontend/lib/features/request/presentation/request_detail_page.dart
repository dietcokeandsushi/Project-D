import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/realtime/service_request_socket.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/models/shop_review.dart';
import '../../../shared/widgets/rating_stars.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/service_request_repository.dart';
import 'request_status.dart';

/// Shows one request with its photos, quotes and status history.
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
  List<ServiceQuoteItem> _quotes = const [];
  ShopReview? _review;
  bool _isSavingReview = false;
  bool _isRefreshing = false;
  bool _isCancelling = false;
  bool _isUploading = false;
  String? _busyQuoteId;
  String? _error;
  DateTime? _lastCheckedAt;
  ServiceRequestSocket? _socket;

  @override
  void initState() {
    super.initState();
    _loadQuotes();
    _loadReview();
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
      final quotes = await widget.repository.fetchQuotes(_request.id);
      final review = await widget.repository.fetchReview(_request.id);
      if (!mounted) {
        return;
      }
      setState(() {
        _request = latest;
        _quotes = quotes;
        _review = review;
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

  /// Loads the quotes of this request.
  Future<void> _loadQuotes() async {
    try {
      final quotes = await widget.repository.fetchQuotes(_request.id);
      if (!mounted) {
        return;
      }
      setState(() => _quotes = quotes);
    } on ApiException {
      // The request itself already shows errors; keep the old list.
    }
  }

  /// Loads the review this customer wrote for the request, if any.
  Future<void> _loadReview() async {
    try {
      final review = await widget.repository.fetchReview(_request.id);
      if (!mounted) {
        return;
      }
      setState(() => _review = review);
    } on ApiException {
      // The page already shows request errors; skip the review part.
    }
  }

  Future<void> _writeReview() async {
    final draft = await showDialog<_ReviewDraft>(
      context: context,
      builder: (context) => const _ReviewDialog(),
    );
    if (draft == null || !mounted) {
      return;
    }

    setState(() => _isSavingReview = true);
    try {
      final review = await widget.repository.createReview(
        _request.id,
        rating: draft.rating,
        comment: draft.comment,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _review = review;
        _isSavingReview = false;
      });
      _showMessage('ขอบคุณสำหรับรีวิว');
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _isSavingReview = false);
      _showMessage(error.fieldError('rating') ?? error.message);
    }
  }

  Future<void> _pickAndUpload() async {
    final files = await FilePicker.pickFiles(type: FileType.image);
    if (files.isEmpty || !mounted) {
      return;
    }

    final file = files.first;
    final bytes = await file.xFile.readAsBytes();
    if (!mounted) {
      return;
    }
    if (bytes.isEmpty) {
      _showMessage('อ่านไฟล์รูปไม่ได้ กรุณาเลือกรูปใหม่');
      return;
    }

    setState(() => _isUploading = true);
    try {
      final updated = await widget.repository.uploadImage(
        _request.id,
        bytes: bytes,
        filename: file.name,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _request = updated;
        _isUploading = false;
      });
      _showMessage('แนบรูปแล้ว');
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _isUploading = false);
      _showMessage(error.message);
    }
  }

  Future<void> _decide(ServiceQuoteItem quote, {required bool approve}) async {
    setState(() => _busyQuoteId = quote.id);
    try {
      await widget.repository.decideQuote(_request.id, quote.id, approve: approve);
      final quotes = await widget.repository.fetchQuotes(_request.id);
      if (!mounted) {
        return;
      }
      setState(() {
        _quotes = quotes;
        _busyQuoteId = null;
      });
      _showMessage(approve ? 'อนุมัติใบเสนอราคาแล้ว' : 'ปฏิเสธใบเสนอราคาแล้ว');
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _busyQuoteId = null);
      _showMessage(error.message);
    }
  }

  void _showMessage(String message) {
    ScaffoldMessenger.of(context)
      ..clearSnackBars()
      ..showSnackBar(SnackBar(content: Text(message)));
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
                borderRadius: BorderRadius.circular(AppRadius.card),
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
            if (_error != null) ... [
              const SizedBox(height: AppSpacing.md),
              ErrorView(message: _error!, onRetry: _refresh),
            ],
            const SizedBox(height: AppSpacing.lg),
            Text('ความคืบหน้า', style: textTheme.titleMedium),
            const SizedBox(height: AppSpacing.md),
            _Timeline(events: _request.history),
            const SizedBox(height: AppSpacing.lg),
            Row(
              children: [
                Expanded(child: Text('รูปประกอบ', style: textTheme.titleMedium)),
                if (!_request.isFinished)
                  TextButton.icon(
                    onPressed: _isUploading ? null : _pickAndUpload,
                    icon: _isUploading
                        ? const SizedBox(
                            width: 14,
                            height: 14,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.add_a_photo_rounded, size: 18),
                    label: Text(
                      _isUploading ? 'กำลังแนบ' : 'แนบรูป (${_request.images.length}/5)',
                    ),
                  ),
              ],
            ),
            const SizedBox(height: AppSpacing.sm),
            if (_request.images.isEmpty)
              Text('ยังไม่มีรูปแนบ', style: textTheme.bodySmall)
            else
              Wrap(
                spacing: AppSpacing.sm,
                runSpacing: AppSpacing.sm,
                children: [
                  for (final image in _request.images)
                    ClipRRect(
                      borderRadius: BorderRadius.circular(12),
                      child: Image.network(
                        image.fullUrl,
                        width: 96,
                        height: 96,
                        fit: BoxFit.cover,
                        errorBuilder: (context, error, stackTrace) => Container(
                          width: 96,
                          height: 96,
                          color: AppColors.divider,
                          child: const Icon(Icons.broken_image_rounded),
                        ),
                      ),
                    ),
                ],
              ),
            const SizedBox(height: AppSpacing.lg),
            Text('ใบเสนอราคา', style: textTheme.titleMedium),
            const SizedBox(height: AppSpacing.sm),
            if (_quotes.isEmpty)
              Text('อู่ยังไม่ส่งใบเสนอราคา', style: textTheme.bodySmall)
            else
              for (final quote in _quotes) ...[
                _QuoteCard(
                  quote: quote,
                  isBusy: _busyQuoteId == quote.id,
                  onApprove: () => _decide(quote, approve: true),
                  onReject: () => _decide(quote, approve: false),
                ),
                const SizedBox(height: AppSpacing.sm),
              ],
            if (_request.status == 'completed') ...[
              const SizedBox(height: AppSpacing.lg),
              Text('รีวิวอู่', style: textTheme.titleMedium),
              const SizedBox(height: AppSpacing.sm),
              if (_review != null)
                Container(
                  padding: const EdgeInsets.all(AppSpacing.md),
                  decoration: BoxDecoration(
                    color: AppColors.surface,
                    borderRadius: BorderRadius.circular(AppRadius.card),
                    border: Border.all(color: AppColors.divider),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      RatingStars(rating: _review!.rating.toDouble(), size: 18),
                      const SizedBox(height: AppSpacing.xs),
                      Text(_review!.createdText, style: textTheme.bodySmall),
                      if (_review!.comment.isNotEmpty) ...[
                        const SizedBox(height: AppSpacing.xs),
                        Text(_review!.comment, style: textTheme.bodyMedium),
                      ],
                    ],
                  ),
                )
              else
                OutlinedButton.icon(
                  onPressed: _isSavingReview ? null : _writeReview,
                  icon: _isSavingReview
                      ? const SizedBox(
                          width: 16,
                          height: 16,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Icon(Icons.star_border_rounded, size: 18),
                  label: Text(_isSavingReview ? 'กำลังบันทึก' : 'ให้คะแนนอู่'),
                ),
            ],
            const SizedBox(height: AppSpacing.lg),
            Text('รายละเอียดคำขอ', style: textTheme.titleMedium),
            const SizedBox(height: AppSpacing.md),
            Container(
              padding: const EdgeInsets.all(AppSpacing.lg),
              decoration: BoxDecoration(
                color: AppColors.surface,
                borderRadius: BorderRadius.circular(AppRadius.card),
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

class _QuoteCard extends StatelessWidget {
  const _QuoteCard({
    required this.quote,
    required this.isBusy,
    required this.onApprove,
    required this.onReject,
  });

  final ServiceQuoteItem quote;
  final bool isBusy;
  final VoidCallback onApprove;
  final VoidCallback onReject;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Container(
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
                  quote.totalText,
                  style: textTheme.titleMedium?.copyWith(
                    color: quote.isPending ? AppColors.warning : requestStatusColor(
                      quote.status == 'accepted' ? 'completed' : 'cancelled',
                    ),
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              Text(quote.createdText, style: textTheme.bodySmall),
            ],
          ),
          const SizedBox(height: AppSpacing.xs),
          for (final line in quote.items)
            Row(
              children: [
                Expanded(child: Text(line.name, style: textTheme.bodyMedium)),
                Text(line.priceText, style: textTheme.bodySmall),
              ],
            ),
          if (quote.note.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.xs),
            Text('หมายเหตุ: ${quote.note}', style: textTheme.bodySmall),
          ],
          const SizedBox(height: AppSpacing.xs),
          Text(quote.statusText, style: textTheme.bodySmall),
          if (quote.isPending) ...[
            const SizedBox(height: AppSpacing.sm),
            Row(
              children: [
                Expanded(
                  child: FilledButton(
                    onPressed: isBusy ? null : onApprove,
                    child: Text(isBusy ? 'กำลังบันทึก' : 'อนุมัติ'),
                  ),
                ),
                const SizedBox(width: AppSpacing.sm),
                Expanded(
                  child: OutlinedButton(
                    onPressed: isBusy ? null : onReject,
                    child: const Text('ปฏิเสธ'),
                  ),
                ),
              ],
            ),
          ],
        ],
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

/// What the customer chose in the review dialog.
class _ReviewDraft {
  const _ReviewDraft({required this.rating, required this.comment});

  final int rating;
  final String comment;
}

/// Asks the customer for a star rating and a comment.
class _ReviewDialog extends StatefulWidget {
  const _ReviewDialog();

  @override
  State<_ReviewDialog> createState() => _ReviewDialogState();
}

class _ReviewDialogState extends State<_ReviewDialog> {
  final TextEditingController _comment = TextEditingController();
  int _rating = 5;

  @override
  void dispose() {
    _comment.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return AlertDialog(
      title: const Text('ให้คะแนนอู่'),
      content: SizedBox(
        width: 420,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('ให้ดาวสำหรับงานซ่อมนี้', style: textTheme.bodySmall),
              const SizedBox(height: AppSpacing.xs),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  for (var star = 1; star <= 5; star++)
                    IconButton(
                      tooltip: '$star ดาว',
                      onPressed: () => setState(() => _rating = star),
                      icon: Icon(
                        star <= _rating ? Icons.star_rounded : Icons.star_border_rounded,
                        color: star <= _rating ? AppColors.warning : AppColors.divider,
                      ),
                    ),
                ],
              ),
              Text('$_rating จาก 5 ดาว', style: textTheme.bodyMedium),
              const SizedBox(height: AppSpacing.sm),
              TextField(
                controller: _comment,
                maxLines: 3,
                maxLength: 500,
                decoration: const InputDecoration(
                  labelText: 'ความคิดเห็น (ไม่บังคับ)',
                  hintText: 'เช่น ช่างมาตรงเวลา งานเรียบร้อย',
                ),
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('ยกเลิก'),
        ),
        FilledButton(
          onPressed: () => Navigator.of(context).pop(
            _ReviewDraft(rating: _rating, comment: _comment.text),
          ),
          child: const Text('ส่งรีวิว'),
        ),
      ],
    );
  }
}
