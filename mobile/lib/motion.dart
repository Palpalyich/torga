import 'package:flutter/gestures.dart' show kTouchSlop;
import 'package:material_ui/material_ui.dart';

abstract final class Motion {
  static const down = Duration(milliseconds: 80);
  static const release = Duration(milliseconds: 120);
  static const choice = Duration(milliseconds: 140);
  static const bookmark = Duration(milliseconds: 160);
  static const step = Duration(milliseconds: 180);
  static const out = Cubic(.2, 0, 0, 1);
  static const standard = Cubic(.3, 0, .2, 1);
  static const accent = Color(0xff142d23);
  static const selected = Color(0xffeeecfc);
  static const outline = Color(0xff46584d);
  static const track = Color(0xffd4ded5);

  static AnimationStyle? style(BuildContext context) =>
      MediaQuery.disableAnimationsOf(context)
      ? AnimationStyle.noAnimation
      : null;
}

class BusyIndicator extends StatelessWidget {
  const BusyIndicator({super.key, this.label = 'Загрузка…'});
  final String label;
  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    label: label,
    child: ExcludeSemantics(
      child: MediaQuery.disableAnimationsOf(context)
          ? Text(
              label,
              style: const TextStyle(
                fontFamily: 'Manrope',
                color: Motion.accent,
                fontSize: 15,
                decoration: TextDecoration.none,
              ),
            )
          : const CircularProgressIndicator(color: Motion.accent),
    ),
  );
}

/// Draw over the existing surface so a state change never affects its layout.
/// Only the overlay ticks. Keep the child (including a focused field) mounted.
class StateOutline extends StatelessWidget {
  const StateOutline({
    super.key,
    required this.child,
    required this.active,
    this.radius = 12,
    this.color = Motion.accent,
  });
  final Widget child;
  final bool active;
  final double radius;
  final Color color;
  @override
  Widget build(BuildContext context) {
    final reduced = MediaQuery.disableAnimationsOf(context);
    return Stack(
      children: [
        child,
        Positioned.fill(
          child: IgnorePointer(
            child: TweenAnimationBuilder<double>(
              key: ValueKey(reduced),
              duration: reduced ? Duration.zero : Motion.choice,
              curve: Motion.standard,
              tween: Tween(end: active ? 1.0 : 0.0),
              builder: (_, v, _) => DecoratedBox(
                decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(radius),
                  border: Border.all(
                    width: 1.6,
                    color: color.withValues(alpha: v),
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class FieldOutline extends StatefulWidget {
  const FieldOutline({super.key, required this.child, this.error = false});
  final Widget child;
  final bool error;
  @override
  State<FieldOutline> createState() => _FieldOutlineState();
}

class _FieldOutlineState extends State<FieldOutline> {
  bool focused = false;
  @override
  Widget build(BuildContext context) => Focus(
    canRequestFocus: false,
    skipTraversal: true,
    onFocusChange: (v) {
      if (mounted && focused != v) setState(() => focused = v);
    },
    child: StateOutline(active: focused && !widget.error, child: widget.child),
  );
}

class PressSurface extends StatefulWidget {
  const PressSurface({
    super.key,
    required this.child,
    required this.onTap,
    this.radius = 12,
  });
  final Widget child;
  final VoidCallback onTap;
  final double radius;
  @override
  State<PressSurface> createState() => _PressSurfaceState();
}

class _PressSurfaceState extends State<PressSurface>
    with SingleTickerProviderStateMixin {
  AnimationController? _ink;
  int? _pointer;
  int? _childPointer;
  Offset _origin = Offset.zero;
  bool _reduced = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _reduced = MediaQuery.disableAnimationsOf(context);
    if (_reduced && _ink != null) _ink!.value = _pointer == null ? 0 : 1;
  }

  void _begin(PointerDownEvent event) {
    if (_pointer != null || _childPointer == event.pointer) return;
    // Hit testing visits the bookmark before its parent card.
    context.findAncestorStateOfType<_PressSurfaceState>()?._childPointer =
        event.pointer;
    _pointer = event.pointer;
    _origin = event.position;
    if (_ink == null) setState(() => _ink = AnimationController(vsync: this));
    final ink = _ink!;
    if (_reduced) {
      ink.value = 1;
      return;
    }
    if (ink.value < .5) ink.value = .5;
    ink.animateTo(1, duration: Motion.down);
  }

  void _end(int pointer) {
    if (pointer != _pointer) return;
    _pointer = null;
    if (_reduced) {
      _ink!.value = 0;
    } else {
      _ink!.animateTo(0, duration: Motion.release, curve: Motion.out);
    }
  }

  @override
  void dispose() {
    _ink?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Listener(
    behavior: HitTestBehavior.opaque,
    onPointerDown: _begin,
    onPointerMove: (e) {
      if ((e.position - _origin).distance > kTouchSlop) _end(e.pointer);
    },
    onPointerUp: (e) => _end(e.pointer),
    onPointerCancel: (e) => _end(e.pointer),
    child: GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: widget.onTap,
      child: Stack(
        children: [
          widget.child,
          if (_ink case final ink?)
            Positioned.fill(
              child: IgnorePointer(
                child: AnimatedBuilder(
                  animation: ink,
                  builder: (_, _) => DecoratedBox(
                    decoration: BoxDecoration(
                      color: Motion.accent.withValues(alpha: .08 * ink.value),
                      borderRadius: BorderRadius.circular(widget.radius),
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
    ),
  );
}
