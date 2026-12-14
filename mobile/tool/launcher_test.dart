import 'dart:io';
import 'dart:ui' as ui;
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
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
  testWidgets('Export approved wordmark for Android launcher', (t) async {
    final key = GlobalKey();
    await t.pumpWidget(
      MaterialApp(
        home: Center(
          child: RepaintBoundary(
            key: key,
            child: Container(
              width: 144,
              height: 144,
              color: Colors.white,
              alignment: Alignment.center,
              child: const Layout().build(
                screens.first.find('Словесный знак «Торга»'),
              ),
            ),
          ),
        ),
      ),
    );
    await t.pumpAndSettle();
    final boundary =
        key.currentContext!.findRenderObject()! as RenderRepaintBoundary;
    await t.runAsync(() async {
      for (final e in {
        'mdpi': 48,
        'hdpi': 72,
        'xhdpi': 96,
        'xxhdpi': 144,
        'xxxhdpi': 192,
      }.entries) {
        final im = await boundary.toImage(pixelRatio: e.value / 144);
        final bytes = await im.toByteData(format: ui.ImageByteFormat.png);
        File(
          'android/app/src/main/res/mipmap-${e.key}/ic_launcher.png',
        ).writeAsBytesSync(bytes!.buffer.asUint8List());
        im.dispose();
      }
    });
  });
}
