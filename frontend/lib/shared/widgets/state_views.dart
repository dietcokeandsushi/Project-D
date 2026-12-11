import 'package:flutter/material.dart';

import '../../core/theme/app_theme.dart';

/// Simple centered loader.
class LoadingView extends StatelessWidget {
  const LoadingView({super.key, this.message});

  final String? message;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          const SizedBox(
            width: 24,
            height: 24,
            child: CircularProgressIndicator(strokeWidth: 2.4),
          ),
          if (message != null) ...[
            const SizedBox(height: AppSpacing.md),
            Text(message!, style: Theme.of(context).textTheme.bodySmall),
          ],
        ],
      ),
    );
  }
}

/// Message with a retry button.
class ErrorView extends StatelessWidget {
  const ErrorView({
    super.key,
    required this.message,
    this.onRetry,
    this.correlationId,
  });

  final String message;
  final VoidCallback? onRetry;
  final String? correlationId;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(AppSpacing.lg),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.cloud_off_rounded, size: 32, color: AppColors.danger),
            const SizedBox(height: AppSpacing.md),
            Text(
              message,
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.bodyMedium,
            ),
            if (correlationId != null) ...[
              const SizedBox(height: AppSpacing.sm),
              Text('รหัสอ้างอิง: $correlationId', style: Theme.of(context).textTheme.bodySmall),
            ],
            if (onRetry != null) ...[
              const SizedBox(height: AppSpacing.md),
              OutlinedButton(onPressed: onRetry, child: const Text('ลองใหม่')),
            ],
          ],
        ),
      ),
    );
  }
}

/// Small note that the screen refreshes itself from the API.
class AutoRefreshHint extends StatelessWidget {
  const AutoRefreshHint({super.key, this.lastCheckedAt});

  /// When the screen last got fresh data. Shows a clock icon instead of the full date.
  final DateTime? lastCheckedAt;

  @override
  Widget build(BuildContext context) {
    final text = lastCheckedAt == null
        ? 'อัปเดตอัตโนมัติทุก 15 วินาที'
        : 'อัปเดตล่าสุด ${lastCheckedAt!.hour.toString().padLeft(2, '0')}:${lastCheckedAt!.minute.toString().padLeft(2, '0')}:${lastCheckedAt!.second.toString().padLeft(2, '0')} น. · อัปเดตอัตโนมัติทุก 15 วินาที';
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        const Icon(Icons.autorenew_rounded, size: 14, color: AppColors.textSecondary),
        const SizedBox(width: AppSpacing.xs),
        Text(text, style: Theme.of(context).textTheme.bodySmall),
      ],
    );
  }
}

/// Message for an empty result.
class EmptyView extends StatelessWidget {
  const EmptyView({super.key, required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.xl),
      child: Column(
        children: [
          const Icon(Icons.inbox_rounded, size: 28, color: AppColors.textSecondary),
          const SizedBox(height: AppSpacing.sm),
          Text(message, textAlign: TextAlign.center, style: Theme.of(context).textTheme.bodySmall),
        ],
      ),
    );
  }
}
