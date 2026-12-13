import 'package:flutter/material.dart';

import '../../../core/theme/app_theme.dart';
import '../../home/data/home_repository.dart';

/// Compact shop row used by the home preview and the shop list page.
class ShopCard extends StatelessWidget {
  const ShopCard({
    super.key,
    required this.shop,
    required this.onTap,
    required this.onCall,
  });

  final ShopSummary shop;
  final VoidCallback onTap;
  final VoidCallback onCall;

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
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(shop.name, style: textTheme.titleMedium),
                      const SizedBox(height: AppSpacing.xs),
                      Text(shop.areaText, style: textTheme.bodySmall),
                    ],
                  ),
                ),
                IconButton(
                  onPressed: onCall,
                  icon: const Icon(Icons.call_outlined, size: 20),
                ),
              ],
            ),
            if (shop.description.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.sm),
              Text(
                shop.description,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: textTheme.bodySmall,
              ),
            ],
            const SizedBox(height: AppSpacing.sm),
            Row(
              children: [
                Text(
                  shop.isOpen ? 'เปิดอยู่' : 'ปิดอยู่',
                  style: textTheme.bodySmall?.copyWith(
                    color: shop.isOpen ? AppColors.success : AppColors.textSecondary,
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
          ],
        ),
      ),
    );
  }
}
