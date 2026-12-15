import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'motion.dart';
import 'package:flutter/services.dart';
import 'package:flutter_svg/flutter_svg.dart';

typedef Json = Map<String, dynamic>;
const ink = Motion.accent,
    pine = Color(0xff102f25),
    lime = Color(0xffdef886),
    muted = Color(0xff46584d);
TextStyle manrope(
  double size, {
  int weight = 600,
  Color color = ink,
  double? line,
  double? spacing,
}) => TextStyle(
  fontFamily: 'Manrope',
  fontSize: size,
  fontWeight: FontWeight.values[weight ~/ 100 - 1],
  fontVariations: [FontVariation.weight(weight.toDouble())],
  height: line == null ? 1.35 : line / size,
  letterSpacing: spacing ?? 0,
  color: color,
  leadingDistribution: TextLeadingDistribution.even,
);

/// One immutable template per distinct Auto Layout subtree. Only test fixtures
/// render the export unbound. Production screens bind fields and collections.
class Part {
  Part(this.data, this.children, this.style);
  final Json data;
  final List<Part> children;
  final TextStyle? style;
  String get name => data['name'];
  String? get text => data['text'];
  int? get target => data['to'];
  bool get fill => data['fill'] == true;
  String get label =>
      text ?? children.map((c) => c.label).where((s) => s.isNotEmpty).join(' ');
  Iterable<Part> get tree sync* {
    yield this;
    for (final c in children) {
      yield* c.tree;
    }
  }

  Part find(String key) => tree.firstWhere((p) => p.name == key);
  double? numAt(String key) => (data[key] as num?)?.toDouble();
}

late List<Part> screens;
Future<void> loadDesign() async {
  final doc = jsonDecode(await rootBundle.loadString('assets/design.json'));
  final parts = <Part>[];
  for (final Json n in doc['nodes']) {
    final List? t = n['style'] == null ? null : doc['styles'][n['style']];
    if (t != null) n['align'] = t[4];
    parts.add(
      Part(
        n,
        [for (final i in n['children'] ?? []) parts[i]],
        t == null
            ? null
            : manrope(
                t[0].toDouble(),
                weight: t[1],
                line: t[2].toDouble(),
                spacing: t[3].toDouble(),
                color: Color(n['color'] ?? ink.toARGB32()),
              ),
      ),
    );
  }
  screens = [for (final i in doc['roots']) parts[i]];
}

Widget action(Widget child, VoidCallback? onTap, String label) => onTap == null
    ? child
    : Semantics(
        button: true,
        label: label.isEmpty ? 'Открыть' : null,
        child: PressSurface(onTap: onTap, child: child),
      );

class Layout {
  const Layout({this.referenceGeometry = false});
  final bool referenceGeometry;
  Widget build(Part p) => box(p);
  Widget box(
    Part p, {
    List<Widget>? content,
    String? value,
    Color? background,
    Color? foreground,
    Color? outline,
    EdgeInsets? padding,
  }) {
    final d = p.data;
    if (d['icon'] != null) {
      return SvgPicture.asset(
        d['icon'],
        width: p.numAt('w'),
        height: p.numAt('h'),
        excludeFromSemantics: true,
      );
    }
    if (p.text != null) {
      return ConstrainedBox(
        constraints: BoxConstraints(minHeight: p.numAt('h') ?? 0),
        child: Text(
          value ?? p.text!,
          style: p.style!.copyWith(color: foreground),
          textAlign: switch (d['align']) {
            'CENTER' => TextAlign.center,
            'RIGHT' => TextAlign.right,
            _ => TextAlign.left,
          },
        ),
      );
    }
    final row = d['row'] == true;
    final List a = d['pad'] ?? [0, 0, 0, 0];
    final pad = EdgeInsets.fromLTRB(
      a[0].toDouble(),
      a[1].toDouble(),
      a[2].toDouble(),
      a[3].toDouble(),
    );
    final gap = d['main'] == 'SPACE_BETWEEN' ? 0.0 : p.numAt('gap') ?? 0;
    final kids = <Widget>[];
    final hasFill = p.children.any((c) => c.fill);
    if (content != null) {
      kids.addAll(content);
    } else {
      for (final c in p.children) {
        Widget item = build(c);
        if (row && c.fill) {
          item = Expanded(child: item);
        } else if (row && c.numAt('w') == null && !hasFill) {
          item = Flexible(child: item);
        }
        // Preserve the exported 44 dp row only in the unbound reference.
        if (referenceGeometry &&
            p.name == 'Рекомендация и избранное' &&
            c.name == 'Избранное / Переключатель') {
          item = SizedBox(
            width: 48,
            height: 44,
            child: Center(
              child: OverflowBox(minHeight: 48, maxHeight: 48, child: item),
            ),
          );
        }
        kids.add(item);
      }
    }
    final border = outline ?? (d['border'] == null ? null : Color(d['border']));
    final minH = p.numAt('h') ?? 0;
    final fixed = p.numAt('w');
    final color = background ?? (d['color'] == null ? null : Color(d['color']));
    return Container(
      width: p.fill ? double.infinity : fixed,
      constraints: BoxConstraints(minHeight: minH),
      padding: padding ?? pad,
      decoration: BoxDecoration(
        color: color,
        borderRadius: BorderRadius.circular(p.numAt('radius') ?? 0),
      ),
      foregroundDecoration: border == null
          ? null
          : BoxDecoration(
              border: Border.all(color: border, width: p.numAt('stroke') ?? 1),
              borderRadius: BorderRadius.circular(p.numAt('radius') ?? 0),
            ),
      child: kids.isEmpty
          ? SizedBox(height: 0, width: fixed ?? 0)
          : Flex(
              direction: row ? Axis.horizontal : Axis.vertical,
              mainAxisSize: row && (p.fill || fixed != null)
                  ? MainAxisSize.max
                  : MainAxisSize.min,
              mainAxisAlignment: switch (d['main']) {
                'CENTER' => MainAxisAlignment.center,
                'MAX' => MainAxisAlignment.end,
                'SPACE_BETWEEN' => MainAxisAlignment.spaceBetween,
                _ => MainAxisAlignment.start,
              },
              crossAxisAlignment: switch (d['cross']) {
                'CENTER' => CrossAxisAlignment.center,
                'MAX' => CrossAxisAlignment.end,
                _ => CrossAxisAlignment.start,
              },
              spacing: gap,
              children: kids,
            ),
    );
  }

  Widget page(
    int index, {
    ScrollController? controller,
    Future<void> Function()? refresh,
    bool reference = false,
    Key? pageKey,
  }) {
    final root = screens[index],
        head = root.children.first,
        body = root.children[1].children.first,
        foot = root.children.last;
    Widget scroll = SingleChildScrollView(
      key: pageKey,
      controller: controller,
      physics: const AlwaysScrollableScrollPhysics(),
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      child: build(body),
    );
    if (refresh != null) {
      scroll = RefreshIndicator(onRefresh: refresh, color: ink, child: scroll);
    }
    return Scaffold(
      backgroundColor: Colors.white,
      // Let Scaffold position transient errors above the persistent controls.
      bottomNavigationBar: reference
          ? null
          : SafeArea(
              top: false,
              child: box(
                foot,
                content: [
                  for (final c in foot.children)
                    if (c.name != 'Системная область жестов') build(c),
                ],
              ),
            ),
      body: SafeArea(
        bottom: reference,
        child: Column(
          children: [
            build(head),
            Expanded(child: scroll),
            if (reference) build(foot),
          ],
        ),
      ),
    );
  }
}
