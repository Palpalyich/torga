import 'dart:io';
import 'dart:math' as math;
import 'dart:ui' as ui;
import 'package:flutter/rendering.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

const res = 'android/app/src/main/res';
void write(String path, String content) {
  final f = File('$res/$path');
  f.parent.createSync(recursive: true);
  f.writeAsStringSync('$content\n');
}

void main() {
  testWidgets('Export launcher resources from the approved Torga paths', (
    t,
  ) async {
    final svg = File('assets/brand/torga.svg').readAsStringSync();
    final shapes = RegExp(
      r'<path d="([^"]+)" fill="(#[0-9A-F]{6})"',
    ).allMatches(svg).toList();
    expect(shapes, hasLength(2));
    expect(svg, contains('viewBox="0 0 1024 1024"'));
    expect(svg, contains('<rect width="1024" height="1024" fill="#142D23"'));
    String vector(int size, {bool mono = false, bool adaptive = false}) {
      final paths = shapes
          .map(
            (m) =>
                '    <path android:fillColor="${mono ? "#FFFFFF" : m[2]}" android:pathData="${m[1]}" />',
          )
          .join('\n');
      final body = adaptive
          ? '''  <group android:pivotX="512" android:pivotY="512" android:scaleX="0.96" android:scaleY="0.96">
$paths
  </group>'''
          : paths;
      return '''<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="${size}dp" android:height="${size}dp"
    android:viewportWidth="1024" android:viewportHeight="1024">
$body
</vector>''';
    }

    write('drawable/ic_torga.xml', vector(108, adaptive: true));
    write(
      'drawable/ic_torga_mono.xml',
      vector(108, mono: true, adaptive: true),
    );
    write('drawable/torga_splash.xml', vector(288));
    for (final api in [26, 33]) {
      final mono = api == 33
          ? '\n    <monochrome android:drawable="@drawable/ic_torga_mono" />'
          : '';
      write(
        'mipmap-anydpi-v$api/ic_launcher.xml',
        '''<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@color/torga_ink" />
    <foreground android:drawable="@drawable/ic_torga" />$mono
</adaptive-icon>''',
      );
    }
    final key = GlobalKey();
    await t.pumpWidget(
      Center(
        child: RepaintBoundary(
          key: key,
          child: SizedBox.square(dimension: 192, child: SvgPicture.string(svg)),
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
        final im = await boundary.toImage(pixelRatio: e.value / 192);
        final bytes = await im.toByteData(format: ui.ImageByteFormat.png);
        File(
          '$res/mipmap-${e.key}/ic_launcher.png',
        ).writeAsBytesSync(bytes!.buffer.asUint8List());
        im.dispose();
      }
      // Test the actual mark, including its antialiased edge, against the
      // inscribed circle common to circular, rounded and squircle masks.
      final im = await boundary.toImage(pixelRatio: 4);
      final rgba = await im.toByteData(format: ui.ImageByteFormat.rawRgba);
      double maxRadius = 0;
      for (var y = 0; y < im.height; y++) {
        for (var x = 0; x < im.width; x++) {
          final offset = (y * im.width + x) * 4;
          if (rgba!.getUint8(offset) <= 21) continue;
          final dx = x + .5 - im.width / 2, dy = y + .5 - im.height / 2;
          maxRadius = math.max(
            maxRadius,
            math.sqrt(dx * dx + dy * dy) / im.width,
          );
        }
      }
      expect(maxRadius * 108 * .96, lessThan(33));
      expect(maxRadius * 288, lessThan(96));
      debugPrint(
        'Adaptive mark radius ${maxRadius * 108 * .96} / 33 dp, splash ${maxRadius * 288} / 96 dp',
      );
      im.dispose();
    });
  });
}
