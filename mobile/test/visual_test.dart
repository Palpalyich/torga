import 'dart:io';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:torga/design.dart';
import 'dart:ui' as ui;

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(() async {
    await loadDesign();
    await (FontLoader(
      'Manrope',
    )..addFont(rootBundle.load('assets/fonts/Manrope.ttf'))).load();
  });
  for (final width in [393, 320, 360, 412, 430]) {
    testWidgets('35 layouts at $width', (tester) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = Size(
        width.toDouble(),
        width == 320 ? 640 : 852,
      );
      addTearDown(tester.view.reset);
      for (var i = 0; i < screens.length; i++) {
        final key = GlobalKey();
        await tester.pumpWidget(
          MaterialApp(
            debugShowCheckedModeBanner: false,
            home: MediaQuery(
              data: MediaQueryData(
                size: tester.view.physicalSize,
                textScaler: TextScaler.linear(width == 430 ? 1.3 : 1),
              ),
              child: RepaintBoundary(
                key: key,
                child: const Layout(
                  referenceGeometry: true,
                ).page(i, reference: true),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        final dir = Platform.environment['TORGA_CAPTURES'];
        if (width == 393 && dir != null) {
          final boundary =
              key.currentContext!.findRenderObject()! as RenderRepaintBoundary;
          await tester.runAsync(() async {
            final image = await boundary.toImage();
            final bytes = await image.toByteData(
              format: ui.ImageByteFormat.png,
            );
            File('$dir/ui$i.png').writeAsBytesSync(bytes!.buffer.asUint8List());
            image.dispose();
          });
        }
      }
    });
  }
}
