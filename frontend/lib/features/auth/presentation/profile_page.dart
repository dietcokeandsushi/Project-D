import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../../../shared/formatters.dart';
import '../../../shared/widgets/state_views.dart';
import '../data/auth_repository.dart';

/// Shows the logged-in user profile from GET /auth/me and offers logout.
class ProfilePage extends StatefulWidget {
  const ProfilePage({super.key, required this.authRepository, required this.onLoggedOut});

  final AuthRepository authRepository;
  final Future<void> Function() onLoggedOut;

  @override
  State<ProfilePage> createState() => _ProfilePageState();
}

class _ProfilePageState extends State<ProfilePage> {
  UserProfile? _profile;
  bool _isLoading = true;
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
      final profile = await widget.authRepository.fetchProfile();
      if (!mounted) {
        return;
      }
      setState(() {
        _profile = profile;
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

  Future<void> _logout() async {
    await widget.authRepository.logout();
    await widget.onLoggedOut();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('โปรไฟล์ของฉัน')),
      body: _buildBody(),
    );
  }

  Widget _buildBody() {
    if (_isLoading) {
      return const Padding(
        padding: EdgeInsets.all(AppSpacing.lg),
        child: LoadingView(message: 'กำลังโหลดโปรไฟล์'),
      );
    }
    if (_error != null) {
      return Padding(
        padding: const EdgeInsets.all(AppSpacing.lg),
        child: ErrorView(message: _error!, onRetry: _load),
      );
    }
    final profile = _profile;
    if (profile == null) {
      return const Padding(
        padding: EdgeInsets.all(AppSpacing.lg),
        child: EmptyView(message: 'ไม่พบข้อมูลโปรไฟล์'),
      );
    }

    final textTheme = Theme.of(context).textTheme;
    final displayName = profile.fullName.trim().isEmpty ? 'คุณลูกค้า' : profile.fullName.trim();

    return ListView(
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
                  CircleAvatar(
                    radius: 24,
                    backgroundColor: AppColors.accentSoft,
                    child: Text(
                      displayName.characters.first,
                      style: textTheme.titleLarge?.copyWith(color: AppColors.accent),
                    ),
                  ),
                  const SizedBox(width: AppSpacing.md),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(displayName, style: textTheme.titleLarge),
                        const SizedBox(height: AppSpacing.xs),
                        Text(profile.roleText, style: textTheme.bodySmall),
                      ],
                    ),
                  ),
                ],
              ),
              const SizedBox(height: AppSpacing.md),
              _ProfileRow(label: 'อีเมล', value: profile.email),
              _ProfileRow(label: 'เบอร์โทรศัพท์', value: profile.phone.trim().isEmpty ? '-' : profile.phone),
              if (profile.shopId.trim().isNotEmpty)
                _ProfileRow(label: 'รหัสอู่', value: profile.shopId),
              _ProfileRow(label: 'วันที่สมัคร', value: formatDateTime(profile.createdAt)),
            ],
          ),
        ),
        const SizedBox(height: AppSpacing.xl),
        OutlinedButton.icon(
          onPressed: _logout,
          icon: const Icon(Icons.logout_rounded, size: 18),
          label: const Text('ออกจากระบบ'),
        ),
      ],
    );
  }
}

class _ProfileRow extends StatelessWidget {
  const _ProfileRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.sm),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 96,
            child: Text(label, style: textTheme.bodySmall),
          ),
          Expanded(
            child: Text(value, style: textTheme.bodyMedium),
          ),
        ],
      ),
    );
  }
}
