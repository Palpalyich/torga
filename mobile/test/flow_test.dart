import 'dart:convert';
import 'package:flutter/rendering.dart' show RenderParagraph;
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:torga/api.dart';
import 'package:torga/design.dart';
import 'package:torga/main.dart';
import 'package:torga/mobile.dart';
import 'package:torga/views.dart';
import 'api_test.dart' show Memory;

Json sample(int i) => {
  'id': '$i',
  'title':
      '[ТЕСТ] Очень длинное название объекта для проверки адаптивной вёрстки №$i',
  'kind': i < 2 ? 'property' : 'support',
  'category': {'code': i == 1 ? 'land' : 'grant', 'name': 'Субсидии и гранты'},
  'source': {'name': i < 2 ? 'ГИС Торги' : 'ИнвестРБ'},
  'property': <String, dynamic>{
    'price': '123456789012.00',
    'currency': 'RUB',
    'area_m2': '450.00',
    'price_period': 'year',
    'transaction_type': 'rent',
  },
  'support': {'amount_max': '300000.00'},
  'status': i == 3 ? 'unknown' : 'open',
  'match': {
    'eligibility': i.isOdd ? 'needs_review' : 'eligible',
    'score': i.isOdd ? null : 90,
    'coverage': 80,
    'reasons': [
      {'text': 'По профилю'},
    ],
  },
};
void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(loadDesign);
  testWidgets('Catalog keeps demo, terms and status separate from the title', (
    t,
  ) async {
    final m = Mobile(Api(Memory()), (_) {})..loading = false;
    m.history.add(1);
    final data = sample(1)
      ..['title'] = '[ДЕМО] Участок под павильон · Октябрьский'
      ..['city'] = 'Октябрьский';
    data['property']['area_m2'] = null;
    final unknown = sample(0)..['title'] = 'Помещение без цены';
    unknown['property']['price'] = null;
    m.catalog.items.addAll([Offer(data), Offer(unknown)]);
    m.catalog.total = 2;
    await t.pumpWidget(
      MaterialApp(home: Builder(builder: (ctx) => BoundView(ctx, m).screen())),
    );
    await t.pumpAndSettle();
    expect(find.text('Демо'), findsOneWidget);
    expect(find.text('Аренда · Октябрьский'), findsOneWidget);
    expect(find.text('Участок под павильон'), findsOneWidget);
    expect(find.textContaining('ГИС Торги'), findsNothing);
    expect(find.text('Площадь не указана'), findsOneWidget);
    expect(find.text('Цена не указана'), findsOneWidget);
    expect(find.textContaining('Начальная цена'), findsOneWidget);
    expect(find.textContaining('год'), findsOneWidget);
    expect(find.text('Приём открыт'), findsNWidgets(2));
    expect(data['title'], '[ДЕМО] Участок под павильон · Октябрьский');
    await t.pumpWidget(const SizedBox.shrink());
    m.dispose();
  });
  for (final variant in [27, 28, 29]) {
    testWidgets('Support selector survives catalog state $variant', (t) async {
      t.view.devicePixelRatio = 1;
      t.view.physicalSize = const Size(393, 852);
      addTearDown(t.view.reset);
      final m = Mobile(Api(Memory()), (_) {})
        ..loading = false
        ..support = true;
      m.history.add(1);
      m.catalog.busy = variant == 27;
      if (!m.catalog.busy) {
        m.catalog.error = Problem('Ошибка', offline: variant == 29);
      }
      late BoundView view;
      await t.pumpWidget(
        MaterialApp(
          home: Builder(
            builder: (ctx) {
              view = BoundView(ctx, m);
              return view.screen();
            },
          ),
        ),
      );
      expect(t.takeException(), isNull);
      expect(view.index, variant);
      expect(find.text('Поддержка'), findsOneWidget);
      expect(find.text('Имущество'), findsOneWidget);
      await t.pumpWidget(const SizedBox.shrink());
      m.dispose();
    });
  }
  test('Source URI rejects fixtures and unsafe schemes', () {
    final data = sample(0);
    final offer = Offer(data);
    for (final link in [
      'javascript:void(0)',
      'https://example.test/torga-demo/',
      'file:///tmp',
      'https://user@example.org',
    ]) {
      data['source_url'] = link;
      expect(offer.sourceUri, isNull);
    }
    data['source_url'] = 'https://torgi.gov.ru/new/public/lots';
    expect(offer.sourceUri?.host, 'torgi.gov.ru');
    expect(offer.destination, offer.sourceUri);
    expect(offer.usesPortal, isFalse);
    data['source_url'] = null;
    data['title'] = 'Обычное предложение';
    expect(offer.destination, isNull);
  });
  for (final (kind, portal, url) in [
    (0, 'ГИС Торги', 'https://torgi.gov.ru/new/public/lots/reg'),
    (1, 'ГИС Торги', 'https://torgi.gov.ru/new/public/lots/reg'),
    (2, 'ИнвестРБ', 'https://investrb.ru/ru/business/support/support/'),
    (3, 'ИнвестРБ', 'https://investrb.ru/ru/business/support/support/'),
  ]) {
    testWidgets(
      'Demo detail $kind names the portal and explains the fallback',
      (t) async {
        final m = Mobile(Api(Memory()), (_) {})..loading = false;
        final item = Offer(
          sample(kind)
            ..['title'] = '[ДЕМО] Название'
            ..['source_url'] = 'urn:uuid:demo',
        );
        expect(item.destination.toString(), url);
        m.history.add(15);
        m.detail = item;
        await t.pumpWidget(
          MaterialApp(
            home: Builder(builder: (ctx) => BoundView(ctx, m).screen()),
          ),
        );
        await t.pumpAndSettle();
        expect(find.text('Перейти на портал $portal'), findsOneWidget);
        expect(find.textContaining('Прямой ссылки нет'), findsOneWidget);
        expect(t.takeException(), isNull);
        final direct = Uri.parse(url).resolve('example');
        item.data['source_url'] = direct.toString();
        expect(item.destination, direct);
        await t.pumpWidget(
          MaterialApp(
            home: Builder(builder: (ctx) => BoundView(ctx, m).screen()),
          ),
        );
        await t.pumpAndSettle();
        expect(find.text('Открыть на $portal'), findsOneWidget);
        expect(find.textContaining('Прямой ссылки нет'), findsNothing);
        await t.pumpWidget(const SizedBox.shrink());
        m.dispose();
      },
    );
  }
  testWidgets('Sort, apply purchase filters and reset', (t) async {
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(393, 852);
    addTearDown(t.view.reset);
    Uri? last;
    final api = Api(
      Memory(),
      transport: MockClient((req) async {
        if (req.url.path.endsWith('opportunities')) last = req.url;
        return http.Response(
          '{"items":[],"pagination":{"total":0,"total_pages":0}}',
          200,
        );
      }),
    );
    await t.pumpWidget(Torga(api: api));
    await t.pumpAndSettle();
    Future<void> tap(Finder item) async {
      await t.ensureVisible(item.first);
      await t.tap(item.first);
      await t.pumpAndSettle();
    }

    await tap(find.text('Открыть каталог'));
    await tap(find.text('Сначала новые'));
    await tap(find.text('Ближайший срок'));
    expect(last?.queryParameters['sort'], 'deadline');
    await tap(find.text('Ближайший срок'));
    Color? rowColor(String title) {
      final row = find
          .ancestor(of: find.text(title), matching: find.byType(Container))
          .first;
      return (t.widget<Container>(row).decoration as BoxDecoration).color;
    }

    expect(rowColor('Сначала новые'), Colors.transparent);
    expect(rowColor('Ближайший срок'), const Color(0xffeeecfc));
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    await tap(find.bySemanticsLabel('Фильтры'));
    await t.enterText(find.byType(TextField).at(2), '80');
    await t.enterText(find.byType(TextField).at(3), '30');
    await tap(find.text('Показать'));
    expect(
      t.getBottomLeft(find.byType(SnackBar)).dy,
      lessThan(t.getTopLeft(find.text('Показать')).dy),
    );
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
    await t.enterText(find.byType(TextField).at(2), '8');
    await tap(find.text('Покупка'));
    await t.enterText(find.byType(TextField).at(1), '1000000');
    await tap(find.text('Показать'));
    expect(last?.queryParameters['purchase_price_max'], '1000000');
    expect(last?.queryParameters['transaction_type'], 'sale');
    await tap(find.bySemanticsLabel('Фильтры'));
    await tap(find.text('Сбросить'));
    await tap(find.text('Показать'));
    expect(last?.queryParameters.containsKey('transaction_type'), false);
    await tap(find.text('Поддержка'));
    expect(last?.queryParameters['kind'], 'support');
  });
  testWidgets('Uncertain property uses the warning instead of confirmation', (
    t,
  ) async {
    final m = Mobile(Api(Memory()), (_) {})..loading = false;
    m.history.add(15);
    final data = sample(0);
    data['match']['eligibility'] = 'needs_review';
    m.detail = Offer(data);
    await t.pumpWidget(
      MaterialApp(home: Builder(builder: (ctx) => BoundView(ctx, m).screen())),
    );
    await t.pumpAndSettle();
    expect(find.textContaining('Требует уточнения'), findsWidgets);
    expect(find.byKey(const ValueKey('property-review')), findsOneWidget);
    await t.pumpWidget(const SizedBox.shrink());
    m.dispose();
  });
  testWidgets('First launch, guest catalog, details and back', (t) async {
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(393, 852);
    addTearDown(t.view.reset);
    final api = Api(
      Memory(),
      transport: MockClient((req) async {
        final data = req.url.path.endsWith('opportunities')
            ? {
                'items': [sample(0)],
                'pagination': {'total': 1, 'total_pages': 1},
              }
            : sample(0);
        return http.Response.bytes(utf8.encode(jsonEncode(data)), 200);
      }),
    );
    await t.pumpWidget(Torga(api: api));
    await t.pumpAndSettle();
    expect(find.byType(TextField), findsNWidgets(2));
    await t.tap(find.text('Открыть каталог'));
    await t.pumpAndSettle();
    expect(find.text('1 предложение'), findsOneWidget);
    await t.tap(find.textContaining('[ТЕСТ]').first);
    await t.pumpAndSettle();
    expect(find.text('Перейти на портал ГИС Торги'), findsOneWidget);
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    expect(find.text('1 предложение'), findsOneWidget);
    await t.tap(find.text('Название или описание'));
    await t.pumpAndSettle();
    await t.enterText(find.byType(TextField), 'земля');
    await t.testTextInput.receiveAction(TextInputAction.search);
    await t.pumpAndSettle();
    expect(find.text('1 предложение'), findsOneWidget);
  });
  testWidgets('Register, business profile, change profile, favorite, logout', (
    t,
  ) async {
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(393, 852);
    addTearDown(t.view.reset);
    Json? profile;
    bool saved = false;
    final memory = Memory();
    final api = Api(
      memory,
      transport: MockClient((req) async {
        final path = req.url.path.split('/').last;
        if (path == 'profile' && req.method == 'PUT') {
          profile = jsonDecode(utf8.decode(req.bodyBytes));
        }
        if (path == '0' && req.method != 'GET') saved = req.method == 'POST';
        final data = switch (path) {
          'register' => {'access_token': 'a', 'refresh_token': 'r'},
          'profile' => {'profile': profile},
          'logout' => {},
          _ => {
            'items': [if (path != 'favorites' || saved) sample(0)],
            'pagination': {'total': 1, 'total_pages': 1},
          },
        };
        return http.Response.bytes(utf8.encode(jsonEncode(data)), 200);
      }),
    );
    await t.pumpWidget(Torga(api: api));
    await t.pumpAndSettle();
    Future<void> tapText(String label) async {
      final w = find.text(label).first;
      await t.ensureVisible(w);
      await t.pumpAndSettle();
      await t.tap(w);
      await t.pumpAndSettle();
    }

    await tapText('Создать аккаунт');
    await t.enterText(find.byType(TextField).first, 'demo@example.test');
    for (final i in [1, 2]) {
      await t.enterText(find.byType(TextField).at(i), 'example-test-only');
    }
    await tapText('Зарегистрироваться');
    for (final choice in [
      'Индивидуальный предприниматель',
      'Торговля и услуги',
      'Запуск бизнеса',
    ]) {
      await tapText('Выберите');
      await tapText(choice);
    }
    await tapText('Продолжить');
    await t.enterText(find.byType(TextField).first, 'Уфа');
    await tapText('Аренда помещения');
    await tapText('Продолжить');
    await tapText('Аренда');
    await t.enterText(find.byType(TextField).first, '40000');
    await tapText('Готово');
    expect(profile?['budget_monthly'], '40000');
    expect(find.text('В вашем подборе'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('В избранное').first);
    await t.pumpAndSettle();
    expect(saved, true);
    await tapText('Избранное');
    expect(find.textContaining('[ТЕСТ]'), findsOneWidget);
    await tapText('Профиль');
    await tapText('Изменить профиль');
    await t.enterText(find.byType(TextField).first, 'Салават');
    await tapText('Сохранить профиль');
    expect(profile?['city'], 'Салават');
    await tapText('Выйти из аккаунта');
    expect(memory.raw, isNull);
    expect(find.text('Войдите в Торгу'), findsOneWidget);
  });
  for (final (width, scale) in [
    (320, 1.0),
    (393, 1.0),
    (430, 1.35),
    (320, 2.0),
    (412, 2.0),
  ]) {
    testWidgets('Bound views and long text at $width x $scale', (t) async {
      t.view.devicePixelRatio = 1;
      t.view.physicalSize = Size(width.toDouble(), 740);
      addTearDown(t.view.reset);
      final api = Api(Memory()..raw = '{"access_token":"sample"}');
      await api.restore();
      final m = Mobile(api, (_) {})..loading = false;
      m.profile = {
        'legal_form': 'ip',
        'city': 'Уфа',
        'goals': ['rent_property'],
      };
      for (final f in [m.catalog, m.saved, m.home, m.results]) {
        f.items.addAll(List.generate(4, (i) => Offer(sample(i))));
        f.total = 4;
      }
      for (final r in [
        0,
        1,
        4,
        8,
        13,
        15,
        16,
        17,
        18,
        19,
        20,
        21,
        22,
        23,
        24,
        25,
        26,
      ]) {
        m.history
          ..clear()
          ..add(r >= 15 && r <= 18 ? 15 : r);
        if (r >= 15 && r <= 18) m.detail = Offer(sample(r - 15));
        if (r == 4) m.search.text = 'поиск';
        await t.pumpWidget(
          MaterialApp(
            home: MediaQuery(
              data: MediaQueryData(
                size: t.view.physicalSize,
                viewInsets: EdgeInsets.only(bottom: r == 22 ? 260 : 0),
                textScaler: TextScaler.linear(scale),
              ),
              child: Builder(builder: (ctx) => BoundView(ctx, m).screen()),
            ),
          ),
        );
        await t.pumpAndSettle();
        expect(t.takeException(), isNull, reason: 'screen $r');
        if (r == 1 && scale == 2) {
          for (final text in [
            'торга',
            'Главная',
            'Каталог',
            'Избранное',
            'Профиль',
          ]) {
            final finder = find.text(text).last;
            final paragraph = t.renderObject<RenderParagraph>(finder);
            final boxes = paragraph.getBoxesForSelection(
              TextSelection(baseOffset: 0, extentOffset: text.length),
            );
            expect(boxes.map((b) => b.top).toSet(), hasLength(1), reason: text);
            expect(paragraph.didExceedMaxLines, isFalse, reason: text);
          }
        }
      }
    });
  }
}
