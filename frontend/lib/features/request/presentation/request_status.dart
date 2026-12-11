import 'package:flutter/material.dart';

import '../../../core/theme/app_theme.dart';

/// Thai label for one service request status.
String requestStatusText(String status) {
  switch (status) {
    case 'pending':
      return 'รออู่รับงาน';
    case 'accepted':
      return 'อู่รับงานแล้ว';
    case 'onTheWay':
      return 'ช่างกำลังเดินทาง';
    case 'arrived':
      return 'ช่างถึงที่แล้ว';
    case 'completed':
      return 'ซ่อมเสร็จแล้ว';
    case 'cancelled':
      return 'ยกเลิกแล้ว';
    default:
      return status;
  }
}

/// Text color for one service request status.
Color requestStatusColor(String status) {
  switch (status) {
    case 'completed':
      return AppColors.success;
    case 'cancelled':
      return AppColors.textSecondary;
    case 'pending':
      return AppColors.warning;
    default:
      return AppColors.accent;
  }
}
