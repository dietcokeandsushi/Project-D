import 'dart:async';

import 'package:flutter/widgets.dart';

/// Calls [onTick] every [interval] while the screen is open and in front.
///
/// Pauses while the app is in the background, skips a tick when the last
/// load is still running, and resumes (with an immediate refresh) when
/// the app comes back to the front. Call [stop] from `dispose`.
class AutoRefresher with WidgetsBindingObserver {
  AutoRefresher({
    required this.onTick,
    this.interval = defaultInterval,
  });

  /// How often the screen reloads from the API.
  static const Duration defaultInterval = Duration(seconds: 15);

  final Future<void> Function() onTick;
  final Duration interval;

  Timer? _timer;
  bool _inFlight = false;
  bool _started = false;
  bool _appPaused = false;

  bool get isRunning => _started && !_appPaused;

  /// Begins polling. The first tick happens after [interval].
  void start() {
    if (_started) {
      return;
    }
    _started = true;
    WidgetsBinding.instance.addObserver(this);
    _startTimer();
  }

  /// Pauses polling (for example while a dialog or sheet is open).
  void pause() {
    _timer?.cancel();
    _timer = null;
  }

  /// Resumes polling after [pause]. The next tick is after [interval].
  void resume() {
    if (!_started || _appPaused) {
      return;
    }
    _startTimer();
  }

  /// Stops polling for good. Call from `dispose`.
  void stop() {
    _started = false;
    _timer?.cancel();
    _timer = null;
    WidgetsBinding.instance.removeObserver(this);
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (!_started) {
      return;
    }
    final paused = state != AppLifecycleState.resumed;
    if (paused == _appPaused) {
      return;
    }
    _appPaused = paused;
    if (paused) {
      pause();
    } else {
      // Refresh at once so the user sees fresh data when returning.
      unawaited(tickNow());
      _startTimer();
    }
  }

  /// Runs one refresh now. Does nothing while a refresh is still running.
  Future<void> tickNow() async {
    if (_inFlight || !_started) {
      return;
    }
    _inFlight = true;
    try {
      await onTick();
    } catch (_) {
      // A failed background refresh keeps the data already on screen.
      // The next tick (or pull-to-refresh) gets another chance.
    } finally {
      _inFlight = false;
    }
  }

  void _startTimer() {
    _timer?.cancel();
    _timer = Timer.periodic(interval, (_) => unawaited(tickNow()));
  }
}
