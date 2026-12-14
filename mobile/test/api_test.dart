import 'dart:convert';
import 'dart:math';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:torga/api.dart';
import 'package:torga/mobile.dart';

class Memory implements Vault {
  String? raw;
  @override
  Future<String?> read() async => raw;
  @override
  Future<void> put(String? value) async {
    raw = value;
  }
}

void main() {
  test('Parallel authorization failures rotate the pair once', () async {
    final mem = Memory()
      ..raw = jsonEncode({'access_token': 'old', 'refresh_token': 'r'});
    int count = 0;
    final api = Api(
      mem,
      transport: MockClient((req) async {
        if (req.url.path.endsWith('refresh')) {
          count++;
          await Future<void>.delayed(const Duration(milliseconds: 20));
          return http.Response(
            jsonEncode({'access_token': 'next', 'refresh_token': 'r2'}),
            200,
          );
        }
        return http.Response(
          '{}',
          req.headers['Authorization'] == 'Bearer next' ? 200 : 401,
        );
      }),
    );
    await api.restore();
    await Future.wait([api.call('profile'), api.call('favorites')]);
    expect(count, 1);
    expect(jsonDecode(mem.raw!)['refresh_token'], 'r2');
  });
  test('Expired refresh removes session', () async {
    final mem = Memory()
      ..raw = '{"access_token":"old","refresh_token":"expired"}';
    final api = Api(
      mem,
      transport: MockClient((_) async => http.Response('{}', 401)),
    );
    await api.restore();
    await expectLater(api.call('profile'), throwsA(isA<Problem>()));
    expect(mem.raw, isNull);
  });
  test('Network failure rolls back bookmark', () async {
    final mem = Memory()..raw = '{"access_token":"old"}';
    final api = Api(
      mem,
      transport: MockClient((_) async => throw http.ClientException('offline')),
    );
    await api.restore();
    final m = Mobile(api, (_) {});
    final item = Offer({'id': 'id', 'is_favorite': false});
    await m.toggle(item);
    expect(m.favorite(item), isFalse);
    await m.load(m.catalog);
    expect(m.catalog.error?.offline, true);
  });
  test('Compose loopback, marked data only', () async {
    const url = 'http://127.0.0.1:18088/api/v1';
    final mem = Memory(), api = Api(mem, base: url);
    expect((await api.call('health'))['status'], 'ok');
    final all = await api.call('opportunities');
    expect(all['pagination']['total'], 2);
    expect(
      (all['items'] as List).every((v) => v['title'].startsWith('[ТЕСТ]')),
      true,
    );
    final email =
        'mobile-${DateTime.now().microsecondsSinceEpoch}@example.test';
    final password = base64Url.encode(
      List.generate(24, (_) => Random.secure().nextInt(256)),
    );
    await api.authenticate(email, password, register: true);
    expect((await api.call('profile'))['profile'], null);
    await api.logout();
    await api.authenticate(email, password);
    final again = Api(mem, base: url);
    await again.restore();
    final body = {
      'legal_form': 'ip',
      'business_stage': 'starting',
      'industry': 'trade_services',
      'goals': ['rent_property', 'financial_support'],
      'region_code': '02',
      'city': 'Уфа',
      'budget_monthly': '40000.00',
      'area_min': '8',
      'area_max': '30',
      'preferred_transaction': 'rent',
    };
    await again.call('profile', verb: 'PUT', body: body);
    expect((await again.call('profile'))['profile']['city'], 'Уфа');
    expect((await again.call('recommendations'))['items'], hasLength(2));
    body['budget_monthly'] = '45000.00';
    await again.call('profile', verb: 'PUT', body: body);
    expect(
      (await again.call('profile'))['profile']['budget_monthly'],
      '45000.00',
    );
    for (final page in ['1', '2']) {
      final list = await again.call(
        'opportunities',
        params: {'page_size': '1', 'page': page},
      );
      expect(list['pagination']['total_pages'], 2);
      final item = Offer(list['items'].first);
      final detail = await again.call('opportunities/${item.id}');
      expect(detail['description'], isNotNull);
      await again.call('favorites/${item.id}', verb: 'POST');
      expect((await again.call('favorites'))['items'].first['id'], item.id);
      await again.call('favorites/${item.id}', verb: 'DELETE');
    }
    expect(
      (await again.call(
        'opportunities',
        params: {
          'q': 'помещение',
          'kind': 'property',
          'city': 'Уфа',
          'price_month_max': '40000',
          'sort': 'price_asc',
        },
      ))['items'],
      hasLength(1),
    );
    expect(
      (await again.call(
        'opportunities',
        params: {'q': 'нет такого объекта'},
      ))['items'],
      isEmpty,
    );
    await again.logout();
    expect(mem.raw, isNull);
  }, skip: !const bool.fromEnvironment('TORGA_LOCAL_TEST'));
}
