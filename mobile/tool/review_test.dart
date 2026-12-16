import 'dart:io';
import 'dart:async';
import 'package:http/testing.dart';
import 'package:http/http.dart' as http;
import 'package:torga/main.dart' show LaunchSurface;
import 'dart:ui' as ui;
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:torga/api.dart';
import 'package:torga/design.dart';
import 'package:torga/mobile.dart';
import 'package:torga/views.dart';
import '../test/api_test.dart' show Memory;
import '../test/flow_test.dart' show sample;

// Production bindings, fixture data and the same deterministic viewport on both revisions.
void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(() async {
    await loadDesign();
    await (FontLoader(
      'Manrope',
    )..addFont(rootBundle.load('assets/fonts/Manrope.ttf'))).load();
  });
  testWidgets('Bound MVP gallery and input traces', (t) async {
    final dir = Platform.environment['TORGA_CAPTURES']!;
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(393, 852);
    addTearDown(t.view.reset);
    final key = GlobalKey();
    Future<void> capture(String id) async {
      final b =
          key.currentContext!.findRenderObject()! as RenderRepaintBoundary;
      await t.runAsync(() async {
        final im = await b.toImage();
        final data = await im.toByteData(format: ui.ImageByteFormat.png);
        File('$dir/$id.png').writeAsBytesSync(data!.buffer.asUint8List());
        im.dispose();
      });
    }

    for (var i = 0; i < 35; i++) {
      final memory = Memory();
      if (i != 33 && ![22, 23, 34].contains(i)) {
        memory.raw = '{"access_token":"sample"}';
      }
      final done = Completer<http.Response>();
      final api = Api(memory, transport: MockClient((_) => done.future));
      await api.restore();
      final m = Mobile(api, (_) {})..loading = false;
      final r = const [
        0,
        1,
        1,
        1,
        4,
        4,
        4,
        4,
        8,
        8,
        8,
        8,
        8,
        13,
        13,
        15,
        15,
        15,
        15,
        19,
        20,
        21,
        22,
        23,
        24,
        25,
        26,
        1,
        1,
        1,
        4,
        19,
        0,
        20,
        22,
      ][i];
      m.history
        ..clear()
        ..add(r);
      m.authError = i == 34;
      m.support = [2, 6, 7, 9, 12, 14].contains(i);
      m.reset = i == 11 || i == 12;
      if (i == 3) m.filter['category'] = 'land';
      if (i == 13) m.filter['sort'] = 'price_asc';
      if ([5, 7, 30].contains(i)) {
        m.search.text = i == 30
            ? 'офис с охраной'
            : i == 5
            ? 'помещение'
            : 'грант';
      }
      if (i != 32) {
        m.profile = {
          'legal_form': 'ip',
          'city': 'Уфа',
          'goals': ['rent_property', 'financial_support'],
          'business_stage': 'starting',
          'industry': 'trade_services',
        };
      }
      m.draft = {
        ...m.profile,
        'preferred_transaction': i == 10
            ? 'sale'
            : m.reset
            ? 'any'
            : 'rent',
      };
      if (i == 34) {
        m.input('email').text = 'demo@example.test';
        m.input('password').text = '12345678';
      }
      Offer offer(int n) {
        final data = sample(n);
        data['title'] = [
          '[ТЕСТ] Нежилое помещение для аренды, Уфа',
          '[ТЕСТ] Земельный участок',
          '[ТЕСТ] Грант для субъектов МСП',
          '[ТЕСТ] Консультация для нового бизнеса',
        ][n];
        data['property']['price'] = '120000.00';
        data['property']['area_m2'] = '24';
        data['is_favorite'] = i == 19;
        return Offer(data);
      }

      if (r == 15) m.detail = offer(i - 15);
      if (i == 27) m.catalog.busy = true;
      if (i == 28 || i == 29) {
        m.catalog.error = Problem('Ошибка', offline: i == 29);
      }
      if ([0, 1, 2, 3, 5, 7, 19].contains(i)) {
        final f = r == 0
            ? m.home
            : r == 4
            ? m.results
            : r == 19
            ? m.saved
            : m.catalog;
        f.items.addAll(
          (i == 0
                  ? [2, 0]
                  : i == 3
                  ? [1]
                  : m.support
                  ? [2, 3]
                  : [0, 1])
              .map(offer),
        );
        f.total = f.items.length;
      }
      final view = BoundViewForReview(m);
      await t.pumpWidget(
        MaterialApp(
          debugShowCheckedModeBanner: false,
          theme: ThemeData(
            fontFamily: 'Manrope',
            colorScheme: ColorScheme.fromSeed(
              seedColor: ink,
              primary: ink,
              surface: Colors.white,
            ),
          ),
          home: RepaintBoundary(key: key, child: view),
        ),
      );
      await t.pump();
      await t.pump(const Duration(milliseconds: 400));
      await capture('screen$i');
      if (i == 1) {
        await t.tap(find.bySemanticsLabel('В избранное').first);
        await t.pump();
        for (var k = 0; k <= 8; k++) {
          if (k > 0) await t.pump(const Duration(milliseconds: 20));
          await capture('save-$k');
        }
        done.complete(http.Response('{}', 200));
        await t.pumpAndSettle();
        await capture('saved');
      }
      if (i == 25 || i == 22) {
        final target = find.text(i == 25 ? 'Аренда помещения' : 'Войти').first;
        final finger = await t.startGesture(t.getCenter(target));
        await t.pump();
        var frame = 0;
        for (final ms in [0, 20, 20, 20, 20]) {
          await t.pump(Duration(milliseconds: ms));
          await capture('hold$i-${frame++}');
        }
        if (i == 25) {
          await finger.up();
        } else {
          await finger.cancel();
        }
        await t.pump();
        for (var k = 0; k <= 8; k++) {
          if (k > 0) await t.pump(const Duration(milliseconds: 20));
          await capture('release$i-$k');
        }
      }
      await t.pumpWidget(const SizedBox.shrink());
      m.dispose();
    }
    await t.pumpWidget(
      MaterialApp(
        debugShowCheckedModeBanner: false,
        home: RepaintBoundary(key: key, child: const LaunchSurface()),
      ),
    );
    await t.pumpAndSettle();
    await capture('launch');
  });
}

class BoundViewForReview extends StatelessWidget {
  const BoundViewForReview(this.state, {super.key});
  final Mobile state;
  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: state,
    builder: (ctx, _) {
      final view = BoundView(ctx, state);
      final screen = view.screen();
      return screen;
    },
  );
}
