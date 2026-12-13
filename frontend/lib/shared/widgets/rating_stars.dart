import 'package:flutter/material.dart';

import '../../core/theme/app_theme.dart';

/// Five stars with the given rating filled.
class RatingStars extends StatelessWidget {
  const RatingStars({super.key, required this.rating, this.size = 16});

  final double rating;
  final double size;

  @override
  Widget build(BuildContext context) {
    final filled = rating.round().clamp(0, 5);

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var index = 0; index < 5; index++)
          Icon(
            index < filled ? Icons.star_rounded : Icons.star_border_rounded,
            size: size,
            color: index < filled ? AppColors.warning : AppColors.divider,
          ),
      ],
    );
  }
}
