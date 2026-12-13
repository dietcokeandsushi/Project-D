import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/models/shop_review.dart';
import '../../../shared/widgets/rating_stars.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/shop_repository.dart';

/// Shows one shop with its services, queue status and a call button.
class ShopDetailPage extends StatefulWidget {
  const ShopDetailPage({
    super.key,
    required this.shopRepository,
    required this.shopId,
    required this.shopName,
  });

  final ShopRepository shopRepository;
  final String shopId;
  final String shopName;

  @override
  State<ShopDetailPage> createState() => _ShopDetailPageState();
}

class _ShopDetailPageState extends State<ShopDetailPage> {
  ShopDetail? _shop;
  bool _isLoading = true;
  String? _errorMessage;
  List<ShopReview> _reviews = const [];
  int _reviewTotal = 0;
  int _reviewPage = 1;
  bool _isLoadingMoreReviews = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    try {
      final shop = await widget.shopRepository.fetchShop(widget.shopId);
      // A review list that fails must not hide the shop itself.
      var reviews = const <ShopReview>[];
      var reviewTotal = 0;
      try {
        final page = await widget.shopRepository.fetchReviews(widget.shopId, pageSize: 10);
        reviews = page.items;
        reviewTotal = page.totalCount;
      } on ApiException {
        reviews = const [];
      }
      if (!mounted) {
        return;
      }
      setState(() {
        _shop = shop;
        _reviews = reviews;
        _reviewTotal = reviewTotal;
        _reviewPage = 1;
        _isLoading = false;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() {
        _isLoading = false;
        _errorMessage = error.message;
      });
    }
  }

  Future<void> _loadMoreReviews() async {
    setState(() => _isLoadingMoreReviews = true);
    try {
      final page = await widget.shopRepository.fetchReviews(
        widget.shopId,
        page: _reviewPage + 1,
        pageSize: 10,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _reviews = [..._reviews, ...page.items];
        _reviewTotal = page.totalCount;
        _reviewPage += 1;
        _isLoadingMoreReviews = false;
      });
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      setState(() => _isLoadingMoreReviews = false);
      ScaffoldMessenger.of(context)
        ..clearSnackBars()
        ..showSnackBar(SnackBar(content: Text(error.message)));
    }
  }

  Future<void> _call(String phone) async {
    final digits = phone.replaceAll(RegExp(r'\D'), '');
    if (digits.isEmpty) {
      return;
    }

    final uri = Uri.parse('tel:$digits');
    var launched = false;
    try {
      launched = await launchUrl(uri, mode: LaunchMode.externalApplication);
    } catch (_) {
      launched = false;
    }
    if (launched || !mounted) {
      return;
    }

    await Clipboard.setData(ClipboardData(text: phone));
    if (!mounted) {
      return;
    }
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text('เครื่องนี้โทรไม่ได้ คัดลอกเบอร์ $phone แล้ว')),
    );
  }

  @override
  Widget build(BuildContext context) {
    final shop = _shop;

    return Scaffold(
      appBar: AppBar(
        title: Text(shop?.name ?? widget.shopName),
      ),
      body: _buildBody(shop),
      bottomNavigationBar: shop == null || !shop.isOpen
          ? null
          : SafeArea(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(
                  AppSpacing.lg,
                  AppSpacing.sm,
                  AppSpacing.lg,
                  AppSpacing.md,
                ),
                child: FilledButton.icon(
                  onPressed: shop.phone.isEmpty ? null : () => _call(shop.phone),
                  icon: const Icon(Icons.call_rounded, size: 18),
                  label: Text(
                    shop.phone.isEmpty ? 'ร้านไม่มีเบอร์โทร' : 'โทรหาร้าน',
                  ),
                ),
              ),
            ),
    );
  }

  Widget _buildBody(ShopDetail? shop) {
    if (_isLoading) {
      return const LoadingView(message: 'กำลังโหลดข้อมูลอู่');
    }
    if (_errorMessage != null) {
      return ErrorView(message: _errorMessage!, onRetry: _load);
    }
    if (shop == null) {
      return const EmptyView(message: 'ไม่พบข้อมูลอู่');
    }

    final textTheme = Theme.of(context).textTheme;

    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.lg,
          AppSpacing.md,
          AppSpacing.lg,
          AppSpacing.xl,
        ),
        children: [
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
                Row(
                  children: [
                    Expanded(child: Text(shop.name, style: textTheme.titleLarge)),
                    if (shop.isVerified)
                      const Icon(Icons.verified_rounded, size: 18, color: AppColors.accent),
                  ],
                ),
                const SizedBox(height: AppSpacing.xs),
                Text(shop.areaText, style: textTheme.bodySmall),
                const SizedBox(height: AppSpacing.sm),
                Row(
                  children: [
                    Text(
                      shop.isOpen ? 'เปิดอยู่' : 'ปิดอยู่',
                      style: textTheme.bodySmall?.copyWith(
                        color: shop.isOpen ? AppColors.success : AppColors.textSecondary,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const SizedBox(width: AppSpacing.md),
                    Text(
                      shop.queueText,
                      style: textTheme.bodySmall?.copyWith(
                        color: shop.queueStatus == 'available'
                            ? AppColors.textSecondary
                            : AppColors.warning,
                      ),
                    ),
                    const SizedBox(width: AppSpacing.md),
                    Text(shop.ratingText, style: textTheme.bodySmall),
                  ],
                ),
                if (shop.description.isNotEmpty) ...[
                  const SizedBox(height: AppSpacing.md),
                  Text(shop.description, style: textTheme.bodyMedium),
                ],
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          Text('บริการที่รับ', style: textTheme.titleMedium),
          const SizedBox(height: AppSpacing.sm),
          if (shop.services.isEmpty)
            const EmptyView(message: 'ยังไม่ได้ระบุบริการของร้าน')
          else
            Wrap(
              spacing: AppSpacing.sm,
              runSpacing: AppSpacing.sm,
              children: shop.services
                  .map(
                    (service) => Chip(
                      label: Text(service, style: textTheme.bodySmall),
                      backgroundColor: AppColors.surface,
                      side: const BorderSide(color: AppColors.divider),
                    ),
                  )
                  .toList(),
            ),
          const SizedBox(height: AppSpacing.lg),
          Text('ที่อยู่และติดต่อ', style: textTheme.titleMedium),
          const SizedBox(height: AppSpacing.sm),
          Container(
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
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Icon(Icons.place_outlined, size: 18, color: AppColors.textSecondary),
                    const SizedBox(width: AppSpacing.sm),
                    Expanded(
                      child: Text(
                        shop.addressText.isEmpty ? 'ยังไม่ได้ระบุที่อยู่' : shop.addressText,
                        style: textTheme.bodyMedium,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: AppSpacing.sm),
                Row(
                  children: [
                    const Icon(Icons.call_outlined, size: 18, color: AppColors.textSecondary),
                    const SizedBox(width: AppSpacing.sm),
                    Text(
                      shop.phone.isEmpty ? 'ยังไม่ได้ระบุเบอร์โทร' : shop.phone,
                      style: textTheme.bodyMedium,
                    ),
                  ],
                ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.lg),
          Row(
            children: [
              Expanded(child: Text('รีวิวจากลูกค้า', style: textTheme.titleMedium)),
              // The shop shows its summary rating; this list counts the
              // reviews that customers wrote in the app.
              Text('ในแอป $_reviewTotal รีวิว', style: textTheme.bodySmall),
            ],
          ),
          const SizedBox(height: AppSpacing.sm),
          if (_reviews.isEmpty)
            Text('ยังไม่มีรีวิวที่เขียนผ่านแอป', style: textTheme.bodySmall)
          else ...[
            for (final review in _reviews) ...[
              _ReviewCard(review: review),
              const SizedBox(height: AppSpacing.sm),
            ],
            if (_reviews.length < _reviewTotal)
              TextButton.icon(
                onPressed: _isLoadingMoreReviews ? null : _loadMoreReviews,
                icon: _isLoadingMoreReviews
                    ? const SizedBox(
                        width: 14,
                        height: 14,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Icon(Icons.expand_more_rounded, size: 18),
                label: Text(
                  _isLoadingMoreReviews
                      ? 'กำลังโหลด'
                      : 'ดูรีวิวเพิ่ม (${_reviews.length}/$_reviewTotal)',
                ),
              ),
          ],
          if (!shop.isOpen) ...[
            const SizedBox(height: AppSpacing.lg),
            const EmptyView(message: 'ร้านปิดอยู่ จึงยังโทรไม่ได้'),
          ],
        ],
      ),
    );
  }
}

/// One review on the shop page.
class _ReviewCard extends StatelessWidget {
  const _ReviewCard({required this.review});

  final ShopReview review;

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
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              RatingStars(rating: review.rating.toDouble(), size: 14),
              const SizedBox(width: AppSpacing.sm),
              Expanded(child: Text(review.nameText, style: textTheme.bodyMedium)),
              Text(review.createdText, style: textTheme.bodySmall),
            ],
          ),
          if (review.comment.isNotEmpty) ...[
            const SizedBox(height: AppSpacing.xs),
            Text(review.comment, style: textTheme.bodyMedium),
          ],
        ],
      ),
    );
  }
}
