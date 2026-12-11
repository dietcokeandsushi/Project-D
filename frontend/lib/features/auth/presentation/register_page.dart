import 'package:flutter/material.dart';

import '../../../core/api/api_exception.dart';
import '../../../core/theme/app_theme.dart';
import '../data/auth_repository.dart';

/// Sign-up screen. Registers the account, then logs in and returns the session.
class RegisterPage extends StatefulWidget {
  const RegisterPage({super.key, required this.authRepository});

  final AuthRepository authRepository;

  @override
  State<RegisterPage> createState() => _RegisterPageState();
}

class _RegisterPageState extends State<RegisterPage> {
  final TextEditingController _fullNameController = TextEditingController();
  final TextEditingController _emailController = TextEditingController();
  final TextEditingController _phoneController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();
  final TextEditingController _confirmController = TextEditingController();

  String _role = 'customer';
  bool _isSubmitting = false;
  bool _obscurePassword = true;
  String? _fullNameError;
  String? _emailError;
  String? _phoneError;
  String? _passwordError;
  String? _confirmError;
  String? _formError;

  @override
  void dispose() {
    _fullNameController.dispose();
    _emailController.dispose();
    _phoneController.dispose();
    _passwordController.dispose();
    _confirmController.dispose();
    super.dispose();
  }

  /// Removes an old error as soon as the user edits that field.
  void _clearError(VoidCallback clear) {
    if (_formError == null) {
      setState(clear);
      return;
    }
    setState(() {
      _formError = null;
      clear();
    });
  }

  Future<void> _submit() async {
    if (_isSubmitting) {
      return;
    }

    final fullName = _fullNameController.text.trim();
    final email = _emailController.text.trim();
    final phone = _phoneController.text.trim();
    final password = _passwordController.text;
    final confirm = _confirmController.text;

    setState(() {
      _formError = null;
      _fullNameError = fullName.isEmpty ? 'กรุณากรอกชื่อ-นามสกุล' : null;
      _emailError = email.isEmpty ? 'กรุณากรอกอีเมล' : null;
      _phoneError = null;
      _passwordError = password.isEmpty
          ? 'กรุณากรอกรหัสผ่าน'
          : (password.length < 8 ? 'รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร' : null);
      _confirmError = confirm != password ? 'รหัสผ่านทั้งสองช่องไม่ตรงกัน' : null;
    });

    if (_fullNameError != null ||
        _emailError != null ||
        _passwordError != null ||
        _confirmError != null) {
      return;
    }

    setState(() => _isSubmitting = true);

    try {
      final session = await widget.authRepository.register(
        email: email,
        password: password,
        fullName: fullName,
        phone: phone,
        role: _role,
      );
      if (!mounted) {
        return;
      }
      Navigator.of(context).pop(session);
    } on ApiException catch (error) {
      if (!mounted) {
        return;
      }
      final hasFieldError = error.fields.keys.any(
        (key) => const ['fullName', 'email', 'phone', 'password'].contains(key),
      );
      setState(() {
        _formError = hasFieldError ? null : error.message;
        _fullNameError = error.fieldError('fullName');
        _emailError = error.fieldError('email');
        _phoneError = error.fieldError('phone');
        _passwordError = error.fieldError('password');
      });
    } finally {
      if (mounted) {
        setState(() => _isSubmitting = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return Scaffold(
      appBar: AppBar(title: const Text('สมัครสมาชิก')),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.lg,
            vertical: AppSpacing.md,
          ),
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 420),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text('สร้างบัญชีใหม่', style: textTheme.titleLarge),
                  const SizedBox(height: AppSpacing.xs),
                  Text(
                    'เลือกประเภทบัญชี แล้วกรอกข้อมูลให้ครบ',
                    style: textTheme.bodySmall,
                  ),
                  const SizedBox(height: AppSpacing.lg),
                  if (_formError != null) ...[
                    _ErrorBanner(message: _formError!),
                    const SizedBox(height: AppSpacing.md),
                  ],
                  Row(
                    children: [
                      Expanded(
                        child: _RoleOption(
                          label: 'ผู้ใช้บริการ',
                          icon: Icons.person_outline_rounded,
                          isSelected: _role == 'customer',
                          onTap: _isSubmitting ? null : () => setState(() => _role = 'customer'),
                        ),
                      ),
                      const SizedBox(width: AppSpacing.sm),
                      Expanded(
                        child: _RoleOption(
                          label: 'เจ้าของอู่ซ่อม',
                          icon: Icons.storefront_outlined,
                          isSelected: _role == 'shopOwner',
                          onTap: _isSubmitting ? null : () => setState(() => _role = 'shopOwner'),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: AppSpacing.lg),
                  TextField(
                    controller: _fullNameController,
                    enabled: !_isSubmitting,
                    textInputAction: TextInputAction.next,
                    onChanged: (_) => _clearError(() => _fullNameError = null),
                    decoration: InputDecoration(
                      labelText: 'ชื่อ-นามสกุล',
                      errorText: _fullNameError,
                      errorMaxLines: 2,
                      prefixIcon: const Icon(Icons.person_outline_rounded, size: 20),
                    ),
                  ),
                  const SizedBox(height: AppSpacing.md),
                  TextField(
                    controller: _emailController,
                    keyboardType: TextInputType.emailAddress,
                    autocorrect: false,
                    enabled: !_isSubmitting,
                    textInputAction: TextInputAction.next,
                    onChanged: (_) => _clearError(() => _emailError = null),
                    decoration: InputDecoration(
                      labelText: 'อีเมล',
                      hintText: 'name@example.com',
                      errorText: _emailError,
                      errorMaxLines: 2,
                      prefixIcon: const Icon(Icons.mail_outline_rounded, size: 20),
                    ),
                  ),
                  const SizedBox(height: AppSpacing.md),
                  TextField(
                    controller: _phoneController,
                    keyboardType: TextInputType.phone,
                    enabled: !_isSubmitting,
                    textInputAction: TextInputAction.next,
                    onChanged: (_) => _clearError(() => _phoneError = null),
                    decoration: InputDecoration(
                      labelText: 'เบอร์โทรศัพท์ (ไม่บังคับ)',
                      errorText: _phoneError,
                      errorMaxLines: 2,
                      prefixIcon: const Icon(Icons.call_outlined, size: 20),
                    ),
                  ),
                  const SizedBox(height: AppSpacing.md),
                  TextField(
                    controller: _passwordController,
                    obscureText: _obscurePassword,
                    enabled: !_isSubmitting,
                    textInputAction: TextInputAction.next,
                    onChanged: (_) => _clearError(() {
                      _passwordError = null;
                      _confirmError = null;
                    }),
                    decoration: InputDecoration(
                      labelText: 'รหัสผ่าน',
                      helperText: 'อย่างน้อย 8 ตัวอักษร',
                      errorText: _passwordError,
                      errorMaxLines: 2,
                      prefixIcon: const Icon(Icons.lock_outline_rounded, size: 20),
                      suffixIcon: IconButton(
                        onPressed: () => setState(() => _obscurePassword = !_obscurePassword),
                        icon: Icon(
                          _obscurePassword ? Icons.visibility_outlined : Icons.visibility_off_outlined,
                          size: 20,
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(height: AppSpacing.md),
                  TextField(
                    controller: _confirmController,
                    obscureText: _obscurePassword,
                    enabled: !_isSubmitting,
                    textInputAction: TextInputAction.done,
                    onChanged: (_) => _clearError(() => _confirmError = null),
                    onSubmitted: (_) => _submit(),
                    decoration: InputDecoration(
                      labelText: 'ยืนยันรหัสผ่าน',
                      errorText: _confirmError,
                      errorMaxLines: 2,
                      prefixIcon: const Icon(Icons.lock_outline_rounded, size: 20),
                    ),
                  ),
                  const SizedBox(height: AppSpacing.lg),
                  FilledButton(
                    onPressed: _isSubmitting ? null : _submit,
                    child: _isSubmitting
                        ? const SizedBox(
                            width: 20,
                            height: 20,
                            child: CircularProgressIndicator(strokeWidth: 2.2, color: Colors.white),
                          )
                        : const Text('สมัครสมาชิก'),
                  ),
                  const SizedBox(height: AppSpacing.sm),
                  Text(
                    _role == 'shopOwner'
                        ? 'บัญชีเจ้าของอู่จะเพิ่มข้อมูลร้านได้หลังเข้าสู่ระบบ'
                        : 'บัญชีผู้ใช้บริการใช้ค้นหาอู่ วิเคราะห์อาการ และดูราคากลางได้',
                    textAlign: TextAlign.center,
                    style: textTheme.bodySmall,
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _RoleOption extends StatelessWidget {
  const _RoleOption({
    required this.label,
    required this.icon,
    required this.isSelected,
    required this.onTap,
  });

  final String label;
  final IconData icon;
  final bool isSelected;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(12),
      child: Container(
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.md,
          vertical: AppSpacing.md,
        ),
        decoration: BoxDecoration(
          color: isSelected ? AppColors.accent.withValues(alpha: 0.06) : AppColors.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: isSelected ? AppColors.accent : AppColors.divider,
          ),
        ),
        child: Row(
          children: [
            Icon(
              isSelected ? Icons.radio_button_checked_rounded : Icons.radio_button_unchecked_rounded,
              size: 20,
              color: isSelected ? AppColors.accent : AppColors.textSecondary,
            ),
            const SizedBox(width: AppSpacing.sm),
            Icon(icon, size: 18, color: AppColors.textSecondary),
            const SizedBox(width: AppSpacing.xs),
            Flexible(
              child: Text(
                label,
                style: textTheme.bodyMedium?.copyWith(
                  color: isSelected ? AppColors.accent : AppColors.textPrimary,
                  fontWeight: isSelected ? FontWeight.w600 : FontWeight.w400,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _ErrorBanner extends StatelessWidget {
  const _ErrorBanner({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(AppSpacing.md),
      decoration: BoxDecoration(
        color: AppColors.danger.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: [
          const Icon(Icons.error_outline_rounded, color: AppColors.danger, size: 20),
          const SizedBox(width: AppSpacing.sm),
          Expanded(
            child: Text(
              message,
              style: Theme.of(context).textTheme.bodySmall?.copyWith(color: AppColors.danger),
            ),
          ),
        ],
      ),
    );
  }
}
