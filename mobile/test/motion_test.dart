import 'dart:io';
import 'dart:async';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:torga/api.dart';
import 'package:torga/design.dart';
import 'package:torga/main.dart';
import 'package:torga/mobile.dart';
import 'package:torga/motion.dart';
import 'package:torga/views.dart';
import 'api_test.dart' show Memory;
import 'flow_test.dart' show sample;

Future<void> mount(WidgetTester t, Mobile m, {bool reduced = false}) async {
  t.view.devicePixelRatio = 1;
  t.view.physicalSize = const Size(393, 852);
  addTearDown(t.view.reset);
  await t.pumpWidget(
    MaterialApp(
      home: MediaQuery(
        data: MediaQueryData(
          size: t.view.physicalSize,
          disableAnimations: reduced,
        ),
        child: ListenableBuilder(
          listenable: m,
          builder: (ctx, _) => BoundView(ctx, m).screen(),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(loadDesign);
  test('Every pin has concentric Rune paths at both logical sizes', () {
    final pins = {
      for (final page in screens)
        for (final p in page.tree)
          if (p.name.contains('location /')) p.data['icon'] as String: p,
    };
    expect(pins.length, 11);
    for (final entry in pins.entries) {
      final svg = File(entry.key).readAsStringSync();
      final size = entry.value.numAt('w')!;
      final offsets = RegExp(r'translate\(([\d.]+) ([\d.]+)\)')
          .allMatches(svg)
          .map((m) => Offset(double.parse(m[1]!), double.parse(m[2]!)))
          .toList();
      expect(offsets, hasLength(2));
      // In Rune's 24-unit grid the outer radius including stroke is 9,
      // and the small circle has a 4-unit radius including stroke.
      final outer = offsets.first + Offset(size * 9 / 24, size * 9 / 24);
      final inner = offsets.last + Offset(size * 4 / 24, size * 4 / 24);
      expect(outer.dx, closeTo(size / 2, .001), reason: entry.key);
      expect((outer - inner).distance, lessThan(.001), reason: entry.key);
    }
  });
  testWidgets(
    'A2 invalid credentials show one working 48 dp eye, never sample bullets',
    (t) async {
      final m = Mobile(Api(Memory()), (_) {})
        ..loading = false
        ..authError = true;
      m.input('password').text = 'test-password';
      await mount(t, m);
      expect(find.text('••••••••'), findsNothing);
      final eye = find.bySemanticsLabel('Показать пароль');
      expect(t.getSize(eye), const Size.square(48));
      await t.tapAt(t.getTopLeft(eye) + const Offset(2, 2));
      await t.pumpAndSettle();
      expect(
        t.widget<TextField>(find.byType(TextField).last).obscureText,
        isFalse,
      );
      await t.tap(find.bySemanticsLabel('Скрыть пароль'));
      await t.pumpAndSettle();
      expect(
        t.widget<TextField>(find.byType(TextField).last).obscureText,
        isTrue,
      );
      expect(m.input('password').text, 'test-password');
    },
  );
  testWidgets('A1 search and clear have distinct targets and names', (t) async {
    final m = Mobile(Api(Memory()), (_) {})..loading = false;
    m.history.add(4);
    m.search.text = 'поиск';
    m.results.items.add(Offer(sample(0)));
    await mount(t, m);
    for (final name in ['Искать', 'Очистить']) {
      expect(t.getSize(find.bySemanticsLabel(name)), const Size.square(48));
    }
    final clear = find.bySemanticsLabel('Очистить');
    await t.tapAt(t.getBottomRight(clear) - const Offset(2, 2));
    await t.pumpAndSettle();
    expect(m.search.text, isEmpty);
    expect(m.route, 4);
  });
  testWidgets('A3 outline follows one selected goal and a rapid reversal', (
    t,
  ) async {
    final m = Mobile(Api(Memory()), (_) {})..loading = false;
    m.history.add(25);
    await mount(t, m);
    final goal = find.text('Аренда помещения');
    final outline = find.ancestor(
      of: goal,
      matching: find.byType(StateOutline),
    );
    expect(t.widget<StateOutline>(outline).active, isFalse);
    await t.tap(goal);
    await t.pump();
    expect(t.widget<StateOutline>(outline).active, isTrue);
    await t.pump(const Duration(milliseconds: 35));
    await t.tap(goal);
    await t.pumpAndSettle();
    expect(t.widget<StateOutline>(outline).active, isFalse);
    expect(m.draft['goals'], isEmpty);
  });
  testWidgets(
    'A4 first-frame press, cancel, drag, rapid tap and live Reduce Motion',
    (t) async {
      int calls = 0;
      final rm = ValueNotifier(false);
      await t.pumpWidget(
        MaterialApp(
          home: ValueListenableBuilder(
            valueListenable: rm,
            builder: (ctx, value, _) => MediaQuery(
              data: MediaQueryData(disableAnimations: value),
              child: Center(
                child: PressSurface(
                  onTap: () => calls++,
                  child: const SizedBox.square(dimension: 80),
                ),
              ),
            ),
          ),
        ),
      );
      final target = find.byType(PressSurface);
      final inkLayer = find.descendant(
        of: target,
        matching: find.byType(DecoratedBox),
      );
      double alpha() =>
          (t.widget<DecoratedBox>(inkLayer).decoration as BoxDecoration)
              .color!
              .a;
      final finger = await t.startGesture(t.getCenter(target));
      await t.pump();
      expect(alpha(), greaterThan(0));
      await t.pump(Motion.down);
      expect(alpha(), closeTo(.08, .001));
      await finger.cancel();
      await t.pump();
      await t.pump(const Duration(milliseconds: 30));
      expect(alpha(), inExclusiveRange(0, .08));
      rm.value = true;
      await t.pump();
      expect(alpha(), 0);
      final drag = await t.startGesture(t.getCenter(target));
      await t.pump();
      expect(alpha(), closeTo(.08, .001));
      await drag.moveBy(const Offset(0, 55));
      await t.pump();
      expect(alpha(), 0);
      await drag.up();
      await t.pumpAndSettle();
      expect(calls, 0);
      await t.tap(target);
      await t.pump();
      expect(calls, 1);
      expect(alpha(), 0);
    },
  );
  testWidgets('Busy state and sheets respect Remove animations', (t) async {
    await t.pumpWidget(
      const MaterialApp(
        home: MediaQuery(
          data: MediaQueryData(disableAnimations: true),
          child: BusyIndicator(),
        ),
      ),
    );
    expect(find.text('Загрузка…'), findsOneWidget);
    expect(find.byType(CircularProgressIndicator), findsNothing);
    expect(
      Motion.style(t.element(find.byType(BusyIndicator))),
      AnimationStyle.noAnimation,
    );
    final m = Mobile(Api(Memory()), (_) {})..loading = false;
    m.history.add(24);
    await mount(t, m, reduced: true);
    await t.tap(find.text('Выберите').first);
    await t.pump();
    expect(find.text('Компания'), findsOneWidget);
    await t.tap(find.text('Компания'));
    await t.pumpAndSettle();
    expect(m.draft['legal_form'], 'company');
  });
  for (final (route, reduced) in [(0, false), (1, false), (1, true)]) {
    testWidgets(
      'Bookmark on route $route (reduced=$reduced) handles edge taps, pending and rollback',
      (t) async {
        int calls = 0;
        final done = Completer<http.Response>();
        final api = Api(
          Memory()..raw = '{"access_token":"sample"}',
          transport: MockClient((_) async {
            calls++;
            return done.future;
          }),
        );
        await api.restore();
        final errors = <String>[];
        final m = Mobile(api, errors.add)..loading = false;
        m.history.add(route);
        m.profile = {'city': 'Уфа'};
        final item = Offer(sample(0));
        final feed = route == 0 ? m.home : m.catalog;
        feed.items.add(item);
        feed.total = 1;
        await mount(t, m, reduced: reduced);
        final target = find.byKey(const ValueKey('bookmark-0'));
        expect(t.getSize(target), const Size.square(48));
        await t.tapAt(t.getTopLeft(target) + const Offset(2, 1));
        await t.pump();
        expect(m.route, route);
        expect(m.favorite(item), isTrue);
        expect(t.widget<Semantics>(target).properties.value, 'Сохраняем…');
        await t.tap(target);
        await t.pump();
        expect(calls, 1);
        done.complete(http.Response('{}', 500));
        await t.pumpAndSettle();
        expect(m.favorite(item), isFalse);
        expect(m.pending, isEmpty);
        expect(errors, hasLength(1));
      },
    );
  }
  test('Repeated open and Back invalidate a late detail response', () async {
    final reply = Completer<http.Response>();
    int calls = 0;
    final m = Mobile(
      Api(
        Memory(),
        transport: MockClient((_) async {
          calls++;
          return reply.future;
        }),
      ),
      (_) {},
    )..loading = false;
    m.history.add(1);
    final a = m.open(Offer(sample(0)));
    final b = m.open(Offer(sample(0)));
    expect(m.history, [22, 1, 15]);
    m.back();
    reply.complete(http.Response('{}', 200));
    await Future.wait([a, b]);
    expect(calls, 1);
    expect(m.detail, isNull);
    expect(m.route, 1);
    expect(m.opening, isFalse);
  });
  testWidgets('No artificial delay on launch', (t) async {
    await t.pumpWidget(Torga(api: Api(Memory())));
    await t.pump();
    await t.pump();
    expect(find.byType(LaunchSurface), findsNothing);
    expect(find.text('Войти'), findsOneWidget);
  });
}
