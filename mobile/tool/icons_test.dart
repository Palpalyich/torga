import 'dart:io';
import 'dart:ui' as ui;
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:material_ui/material_ui.dart';
import 'package:torga/design.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(() async {
    await loadDesign();
    await (FontLoader(
      'Manrope',
    )..addFont(rootBundle.load('assets/fonts/Manrope.ttf'))).load();
  });
  testWidgets('Inspect every SVG at 4x and at its logical size', (t) async {
    final icons = {
      for (final page in screens)
        for (final p in page.tree)
          if (p.data['icon'] != null) p.data['icon'] as String: p,
    };
    final target = Platform.environment['TORGA_CAPTURES']!;
    final old = Platform.environment['TORGA_ORIGINAL_ICONS'];
    expect(icons.length, 126);
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(1260, 1960);
    addTearDown(t.view.reset);
    for (final before in [if (old != null) true, false]) {
      final key = GlobalKey();
      Widget tile(int i) {
        final p = icons['assets/icons/$i.svg']!;
        final svg = File(
          before ? '$old/$i.svg' : 'assets/icons/$i.svg',
        ).readAsStringSync();
        final w = p.numAt('w')!, h = p.numAt('h')!;
        expect(
          svg,
          contains('viewBox="0 0 ${w.toInt()} ${h.toInt()}"'),
          reason: '$i',
        );
        Widget icon(double scale) =>
            SvgPicture.string(svg, width: w * scale, height: h * scale);
        return Container(
          width: 140,
          height: 140,
          decoration: BoxDecoration(
            border: Border.all(color: const Color(0xffd4ded5)),
          ),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Expanded(child: Center(child: icon(4))),
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                children: [
                  Text('$i', style: manrope(13)),
                  icon(1),
                ],
              ),
            ],
          ),
        );
      }

      await t.pumpWidget(
        Directionality(
          textDirection: TextDirection.ltr,
          child: RepaintBoundary(
            key: key,
            child: ColoredBox(
              color: Colors.white,
              child: Wrap(children: [for (int i = 0; i < 126; i++) tile(i)]),
            ),
          ),
        ),
      );
      await t.pumpAndSettle();
      final b =
          key.currentContext!.findRenderObject()! as RenderRepaintBoundary;
      await t.runAsync(() async {
        final im = await b.toImage();
        final data = await im.toByteData(format: ui.ImageByteFormat.png);
        File(
          '$target/icons-${before ? "before" : "after"}.png',
        ).writeAsBytesSync(data!.buffer.asUint8List());
        im.dispose();
      });
    }
  });
}
