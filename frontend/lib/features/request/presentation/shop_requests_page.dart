import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/realtime/service_request_socket.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/formatters.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/service_request_repository.dart';
import 'request_status.dart';

/// The next statuses a shop may set, per current status.
const Map<String, List<String>> _nextStatuses = {
  'accepted': ['onTheWay', 'arrived', 'completed', 'pending'],
  'onTheWay': ['arrived', 'pending'],
  'arrived': ['completed'],
};

/// Button label for one status change.
const Map<String, String> _actionLabels = {
  'onTheWay': 'ออกเดินทาง',
  'arrived': 'ถึงที่แล้ว',
  'completed': 'ปิดงาน',
  'pending': 'ปล่อยงานคืนระบบ',
};

/// Note saved in the history for one status change.
const Map<String, String> _actionNotes = {
  'onTheWay': 'ช่างออกเดินทางแล้ว',
  'arrived': 'ช่างถึงที่แล้ว',
  'completed': 'ซ่อมเสร็จแล้ว',
  'pending': 'อู่ปล่อยงานคืนระบบ',
};

/// Shop screen: takes pending requests and moves them along the workflow.
class ShopRequestsPage extends StatefulWidget {
  const ShopRequestsPage({super.key, required this.repository});

  final ServiceRequestRepository repository;

  @override
  State<ShopRequestsPage> createState() => _ShopRequestsPageState();
}

class _ShopRequestsPageState extends State<ShopRequestsPage> {
  List<ServiceRequestItem> _available = const [];
  /// Jobs this shop has taken, loaded from the API.
  List<ServiceRequestItem> _jobs = const [];
  bool _isLoading = true;
  String? _error;
  String? _busyId;
  DateTime? _lastCheckedAt;
  ServiceRequestSocket? _socket;
  bool _socketPaused = false;

  @override
  void initState() {
    super.initState();
    _load();
    _socket = widget.repository.liveSocket(
      (event) {
        if (!mounted || !event.isRequestChanged || _socketPaused) {
          return;
        }
        _load(silent: true);
      },
      onConnected: () {
        if (mounted && !_socketPaused) {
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

  /// Loads both lists. A silent load keeps the lists on screen while it
  /// refreshes, and a failure keeps the old data too.
  Future<void> _load({bool silent = false}) async {
    if (!silent) {
      setState(() {
        _isLoading = true;
        _error = null;
      });
    }
    try {
      final results = await Future.wait([
        widget.repository.fetchAvailable(),
        widget.repository.fetchShopJobs(),
      ]);
      if (!mounted) {
        return;
      }
      setState(() {
        _available = results[0];
        _jobs = results[1];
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

  Future<void> _accept(ServiceRequestItem request) async {
    setState(() => _busyId = request.id);
    try {
      final accepted = await widget.repository.accept(request.id);
      if (!mounted) {
        return;
      }
      setState(() {
        _available = _available.where((item) => item.id != accepted.id).toList();
        _busyId = null;
      });
      _showMessage('รับงานแล้ว กดที่งานเพื่อเปลี่ยนสถานะ');
      await _load();
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _busyId = null);
      _showMessage(error.message);
    }
  }

  Future<void> _changeStatus(ServiceRequestItem request, String next) async {
    setState(() => _busyId = request.id);
    try {
      final updated = await widget.repository.changeStatus(
        request.id,
        next,
        note: _actionNotes[next] ?? '',
      );
      if (!mounted) {
        return;
      }
      setState(() => _busyId = null);
      _showMessage('อัปเดตสถานะเป็น "${requestStatusText(updated.status)}" แล้ว');
      await _load();
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _busyId = null);
      _showMessage(error.message);
    }
  }

  void _showMessage(String message) {
    ScaffoldMessenger.of(context)
      ..clearSnackBars()
      ..showSnackBar(SnackBar(content: Text(message)));
  }

  /// Lets the shop send the repair price to the customer.
  Future<void> _sendQuote(ServiceRequestItem request) async {
    final draft = await showDialog<_QuoteDraft>(
      context: context,
      builder: (context) => const _QuoteDialog(),
    );
    if (draft == null || !mounted) {
      return;
    }

    setState(() => _busyId = request.id);
    try {
      final quote = await widget.repository.createQuote(
        request.id,
        items: draft.items,
        note: draft.note,
      );
      if (!mounted) {
        return;
      }
      setState(() => _busyId = null);
      _showMessage('ส่งใบเสนอราคา ${quote.totalText} แล้ว รอลูกค้าอนุมัติ');
      await _load();
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _busyId = null);
      _showMessage(error.message);
    }
  }

  Future<void> _showActions(ServiceRequestItem request) async {
    final nextStatuses = _nextStatuses[request.status];
    if (nextStatuses == null) {
      return;
    }
    // Pause live updates while the sheet is open, so the status the shop
    // picked cannot change under the sheet at the same moment.
    _socketPaused = true;
    _socket?.pause();

    final picked = await showModalBottomSheet<String>(
      context: context,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Padding(
              padding: const EdgeInsets.all(AppSpacing.lg),
              child: Text(
                'เปลี่ยนสถานะ ${requestStatusText(request.status)}',
                style: Theme.of(context).textTheme.titleMedium,
              ),
            ),
            if (request.status != 'pending')
              ListTile(
                leading: const Icon(Icons.request_quote_rounded, size: 20),
                title: const Text('ส่งใบเสนอราคา'),
                subtitle: const Text('แจ้งรายการซ่อมและราคาให้ลูกค้าอนุมัติ'),
                onTap: () => Navigator.of(context).pop('quote'),
              ),
            for (final status in nextStatuses)
              ListTile(
                leading: Icon(Icons.arrow_forward_rounded, size: 20),
                title: Text(_actionLabels[status] ?? status),
                subtitle: Text(requestStatusText(status)),
                onTap: () => Navigator.of(context).pop(status),
              ),
          ],
        ),
      ),
    );

    if (!mounted) {
      return;
    }
    _socketPaused = false;
    _socket?.resume();
    if (picked == null) {
      return;
    }
    if (picked == 'quote') {
      await _sendQuote(request);
      return;
    }
    await _changeStatus(request, picked);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('งานสำหรับอู่'),
        actions: [
          IconButton(
            tooltip: 'โหลดคำขอใหม่',
            onPressed: _isLoading ? null : _load,
            icon: const Icon(Icons.refresh_rounded, size: 20),
          ),
          const SizedBox(width: AppSpacing.sm),
        ],
      ),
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
            if (_error != null) ...[
              ErrorView(message: _error!, onRetry: _load),
              const SizedBox(height: AppSpacing.lg),
            ] else if (_isLoading) ...[
              const SizedBox(height: 80),
              const LoadingView(message: 'กำลังโหลดคำขอรอรับงาน'),
            ] else ...[
              AutoRefreshHint(lastCheckedAt: _lastCheckedAt),
              const SizedBox(height: AppSpacing.md),
              Text(
                'งานที่อู่รับแล้ว (${_jobs.length})',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: AppSpacing.sm),
              if (_jobs.isEmpty)
                Text(
                  'ยังไม่มีงานในมือ กด "รับงาน" จากรายการด้านล่าง',
                  style: Theme.of(context).textTheme.bodySmall,
                )
              else
                for (final job in _jobs) ...[
                  _JobCard(request: job, onTap: () => _showActions(job)),
                  const SizedBox(height: AppSpacing.sm),
                ],
              const SizedBox(height: AppSpacing.lg),
              Text(
                'รอรับงาน (${_available.length})',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: AppSpacing.sm),
              if (_available.isEmpty)
                const EmptyView(message: 'ยังไม่มีคำขอใหม่ในระบบ')
              else
                for (final request in _available) ...[
                  _JobCard(
                    request: request,
                    action: FilledButton(
                      onPressed: _busyId == null ? () => _accept(request) : null,
                      child: Text(_busyId == request.id ? 'กำลังรับงาน' : 'รับงาน'),
                    ),
                  ),
                  const SizedBox(height: AppSpacing.sm),
                ],
            ],
          ],
        ),
      ),
    );
  }
}

class _JobCard extends StatelessWidget {
  const _JobCard({required this.request, this.action, this.onTap});

  final ServiceRequestItem request;
  final Widget? action;
  final VoidCallback? onTap;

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
            Text(
              request.issueDescription,
              style: textTheme.bodyMedium,
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
            ),
            const SizedBox(height: AppSpacing.xs),
            Text('${request.vehicleTypeText} · ${request.addressText}', style: textTheme.bodySmall),
            if (request.contactPhone.isNotEmpty)
              Text('โทร ${request.contactPhone}', style: textTheme.bodySmall),
            if (action != null) ...[
              const SizedBox(height: AppSpacing.sm),
              Align(alignment: Alignment.centerRight, child: action),
            ],
          ],
        ),
      ),
    );
  }
}

/// What the shop typed in the quote dialog.
class _QuoteDraft {
  const _QuoteDraft({required this.items, required this.note});

  final List<QuoteLine> items;
  final String note;
}

/// One editable line of the quote dialog.
class _QuoteRow {
  final name = TextEditingController();
  final price = TextEditingController();

  void dispose() {
    name.dispose();
    price.dispose();
  }
}

/// Asks the shop for the repair lines and the price.
class _QuoteDialog extends StatefulWidget {
  const _QuoteDialog();

  @override
  State<_QuoteDialog> createState() => _QuoteDialogState();
}

class _QuoteDialogState extends State<_QuoteDialog> {
  final List<_QuoteRow> _rows = [_QuoteRow()];
  final TextEditingController _note = TextEditingController();
  String? _error;

  @override
  void dispose() {
    for (final row in _rows) {
      row.dispose();
    }
    _note.dispose();
    super.dispose();
  }

  int get _total {
    var sum = 0;
    for (final row in _rows) {
      sum += int.tryParse(row.price.text.trim()) ?? 0;
    }
    return sum;
  }

  void _submit() {
    final items = <QuoteLine>[];
    for (final row in _rows) {
      final name = row.name.text.trim();
      final price = int.tryParse(row.price.text.trim()) ?? -1;
      if (name.isEmpty) {
        setState(() => _error = 'กรุณากรอกชื่อรายการซ่อมให้ครบ');
        return;
      }
      if (price < 0) {
        setState(() => _error = 'ราคาต้องเป็นตัวเลขและไม่ติดลบ');
        return;
      }
      items.add(QuoteLine(name: name, price: price));
    }
    if (_total <= 0) {
      setState(() => _error = 'ยอดรวมต้องมากกว่า 0 บาท');
      return;
    }
    Navigator.of(context).pop(_QuoteDraft(items: items, note: _note.text));
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return AlertDialog(
      title: const Text('ส่งใบเสนอราคา'),
      content: SizedBox(
        width: 420,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (var index = 0; index < _rows.length; index++) ...[
                Row(
                  children: [
                    Expanded(
                      flex: 3,
                      child: TextField(
                        controller: _rows[index].name,
                        decoration: const InputDecoration(labelText: 'รายการซ่อม'),
                      ),
                    ),
                    const SizedBox(width: AppSpacing.sm),
                    Expanded(
                      flex: 2,
                      child: TextField(
                        controller: _rows[index].price,
                        keyboardType: TextInputType.number,
                        decoration: const InputDecoration(labelText: 'ราคา', hintText: 'เช่น 1500'),
                        onChanged: (_) => setState(() {}),
                      ),
                    ),
                    IconButton(
                      tooltip: 'ลบบรรทัด',
                      onPressed: _rows.length == 1
                          ? null
                          : () {
                              setState(() {
                                _rows.removeAt(index).dispose();
                              });
                            },
                      icon: const Icon(Icons.remove_circle_outline, size: 20),
                    ),
                  ],
                ),
                const SizedBox(height: AppSpacing.sm),
              ],
              if (_rows.length < 10)
                TextButton.icon(
                  onPressed: () => setState(() => _rows.add(_QuoteRow())),
                  icon: const Icon(Icons.add_rounded, size: 18),
                  label: const Text('เพิ่มรายการ'),
                ),
              const SizedBox(height: AppSpacing.sm),
              Text('รวม ${formatBaht(_total)} บาท', style: textTheme.titleMedium),
              const SizedBox(height: AppSpacing.sm),
              TextField(
                controller: _note,
                maxLines: 2,
                decoration: const InputDecoration(labelText: 'หมายเหตุ (ไม่บังคับ)'),
              ),
              if (_error != null) ...[
                const SizedBox(height: AppSpacing.sm),
                Text(_error!, style: textTheme.bodySmall?.copyWith(color: AppColors.danger)),
              ],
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
          onPressed: _submit,
          child: const Text('ส่งใบเสนอราคา'),
        ),
      ],
    );
  }
}
