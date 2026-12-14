import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;
import 'design.dart' show Json;

const configuredApi = String.fromEnvironment(
  'API_BASE_URL',
  defaultValue: kReleaseMode ? '' : 'http://10.0.2.2:18088/api/v1',
);

class Problem implements Exception {
  final String message;
  final bool offline, expired;
  const Problem(this.message, {this.offline = false, this.expired = false});
}

abstract interface class Vault {
  Future<String?> read();
  Future<void> put(String? value);
}

class DeviceVault implements Vault {
  static const _store = FlutterSecureStorage();
  String get key => 'session-$configuredApi';
  @override
  Future<String?> read() => _store.read(key: key);
  @override
  Future<void> put(String? value) => _store.write(key: key, value: value);
}

class Api {
  Api(this.vault, {http.Client? transport, this.base = configuredApi})
    : client = transport ?? http.Client();
  final String base;
  final http.Client client;
  final Vault vault;
  Json? _session;
  int _account = 0;
  Future<void>? _refresh;
  bool get signedIn => _session != null;
  VoidCallback? onExpired;
  Future<void> restore() async {
    final raw = await vault.read();
    if (raw != null) {
      try {
        _session = jsonDecode(raw);
      } catch (_) {
        await vault.put(null);
      }
    }
  }

  Future<void> _save(Json? data) async {
    final pair = data == null
        ? null
        : {
            'access_token': data['access_token'],
            'refresh_token': data['refresh_token'],
          };
    await vault.put(pair == null ? null : jsonEncode(pair));
    _session = pair;
  }

  Future<Json> _send(
    String path,
    String verb,
    Json? body,
    Map<String, String> params,
    String? token,
  ) async {
    final uri = Uri.tryParse('$base/$path');
    if (uri == null ||
        uri.host.isEmpty ||
        uri.userInfo.isNotEmpty ||
        !(uri.scheme == 'https' ||
            (!kReleaseMode &&
                uri.scheme == 'http' &&
                ['127.0.0.1', '10.0.2.2'].contains(uri.host)))) {
      throw const Problem('Проверьте адрес API в настройках сборки.');
    }
    try {
      final req = http.Request(
        verb,
        uri.replace(queryParameters: params.isEmpty ? null : params),
      )..followRedirects = false;
      req.headers['Accept'] = 'application/json';
      if (token != null) req.headers['Authorization'] = 'Bearer $token';
      if (body != null) {
        req.headers['Content-Type'] = 'application/json; charset=utf-8';
        req.bodyBytes = utf8.encode(jsonEncode(body));
      }
      final res = await client
          .send(req)
          .then(http.Response.fromStream)
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 204) return {};
      if (res.statusCode == 401) {
        throw Problem(
          path == 'auth/login'
              ? 'Проверьте почту и пароль.'
              : 'Сессия истекла. Войдите снова.',
          expired: path != 'auth/login',
        );
      }
      if (res.statusCode == 429) {
        throw const Problem('Слишком много попыток. Попробуйте позже.');
      }
      if (res.statusCode >= 500) {
        throw const Problem('Сервис временно недоступен.');
      }
      final Json json = jsonDecode(utf8.decode(res.bodyBytes));
      if (res.statusCode < 200 || res.statusCode >= 300) {
        throw Problem(
          json['error']?['message'] ?? 'Не удалось выполнить запрос.',
        );
      }
      return json;
    } on Problem {
      rethrow;
    } on SocketException {
      throw const Problem('Нет подключения', offline: true);
    } on http.ClientException {
      throw const Problem('Не удалось подключиться', offline: true);
    } on TimeoutException {
      throw const Problem('Превышено время ожидания.');
    } catch (_) {
      throw const Problem('Проверьте соединение и ответ сервера.');
    }
  }

  Future<void> authenticate(
    String email,
    String password, {
    bool register = false,
  }) async {
    final result = await _send(
      register ? 'auth/register' : 'auth/login',
      'POST',
      {'email': email.trim(), 'password': password},
      {},
      null,
    );
    _account++;
    await _save(result);
  }

  Future<void> _rotate(Json previous) async {
    try {
      final data = await _send(
        'auth/refresh',
        'POST',
        {'refresh_token': previous['refresh_token']},
        {},
        null,
      );
      if (identical(_session, previous)) await _save(data);
    } on Problem catch (e) {
      if (e.expired && identical(_session, previous)) {
        await _save(null);
        onExpired?.call();
      }
      rethrow;
    }
  }

  Future<Json> call(
    String path, {
    String verb = 'GET',
    Json? body,
    Map<String, String> params = const {},
  }) async {
    final old = _session;
    final owner = _account;
    try {
      return await _send(path, verb, body, params, old?['access_token']);
    } on Problem catch (e) {
      if (!e.expired || old == null || owner != _account) rethrow;
      if (identical(old, _session)) {
        await (_refresh ??= _rotate(old).whenComplete(() => _refresh = null));
      }
      if (!signedIn || owner != _account) rethrow;
      return _send(path, verb, body, params, _session!['access_token']);
    }
  }

  Future<void> logout() async {
    _account++;
    final old = _session;
    await _save(null);
    if (old != null) {
      await _send(
        'auth/logout',
        'POST',
        {'refresh_token': old['refresh_token']},
        {},
        null,
      );
    }
  }
}

class Offer {
  Offer(this.data);
  final Json data;
  String get id => data['id'];
  String get title => data['title'];
  bool get support => data['kind'] == 'support';
  bool get land => data['category']['code'] == 'land';
  Json get fields => data[support ? 'support' : 'property'] ?? {};
  Json? get match => data['match'];
  bool get review =>
      match?['eligibility'] == 'needs_review' || data['status'] == 'unknown';
  int get template => support
      ? (review ? 18 : 17)
      : land
      ? 16
      : 15;
  String get source => data['source']['name'];
  Uri? get sourceUri {
    final uri = Uri.tryParse(data['source_url'] ?? '');
    if (uri == null ||
        !['https', 'http'].contains(uri.scheme) ||
        uri.userInfo.isNotEmpty ||
        uri.host.isEmpty ||
        uri.host.endsWith('.test')) {
      return null;
    }
    return uri;
  }

  String get transaction => switch (fields['transaction_type']) {
    'rent' => 'Аренда',
    'sale' => 'Покупка',
    _ => 'Имущество',
  };
  String get meta => [
    support ? data['category']['name'] : transaction,
    if (data['city'] != null) data['city'],
    source,
  ].join(' · ');
  String get area => fields['area_m2'] == null
      ? 'Площадь не указана'
      : '${number(fields["area_m2"])} м²';
  String get price => fields[support ? 'amount_max' : 'price'] == null
      ? (support ? 'Сумма не указана' : 'Цена не указана')
      : '${support ? "До " : ""}${number(fields[support ? "amount_max" : "price"])} ${support || fields["currency"] == "RUB" ? "₽" : fields["currency"] ?? ""}';
  String get period => switch (fields['price_period']) {
    'month' => 'мес.',
    'year' => 'год',
    'day' => 'день',
    'quarter' => 'квартал',
    _ => '',
  };
  String get cost =>
      period.isEmpty || fields['price'] == null ? price : '$price / $period';
  String get status =>
      const {
        'open': 'Приём открыт',
        'published': 'Опубликовано · приём не подтверждён',
        'closed': 'Приём завершён',
        'stopped': 'Приостановлено',
        'cancelled': 'Отменено',
        'unavailable': 'Недоступно',
      }[data['status']] ??
      'Статус приёма уточняется';
  String get vat => switch (fields['vat_status']) {
    'included' => 'с НДС',
    'excluded' => 'без НДС',
    _ => 'НДС уточняется',
  };
  String get why => match == null
      ? status
      : [
          match!['eligibility'] == 'eligible'
              ? 'Соответствует критериям'
              : match!['eligibility'] == 'ineligible'
              ? 'Не соответствует'
              : 'Требует уточнения',
          if (match!['score'] != null) '${match!["score"]}%',
          if (match!['coverage'] != null) 'Полнота ${match!["coverage"]}%',
        ].join(' · ');
  String get deadline {
    final d = DateTime.tryParse(data['deadline_at'] ?? '')?.toLocal();
    return d == null
        ? 'Срок не указан'
        : '${d.day.toString().padLeft(2, "0")}.${d.month.toString().padLeft(2, "0")}.${d.year} · ${d.hour}:${d.minute.toString().padLeft(2, "0")}';
  }
}

String number(dynamic v) {
  final parts = v.toString().split('.');
  final whole = parts.first.replaceAllMapped(
    RegExp(r'(\d)(?=(\d{3})+$)'),
    (m) => '${m[1]} ',
  );
  final dec = parts.length < 2 ? '' : parts[1].replaceFirst(RegExp(r'0+$'), '');
  return dec.isEmpty ? whole : '$whole,$dec';
}

class Feed {
  final items = <Offer>[];
  int page = 0, total = 0, pages = 0, revision = 0;
  bool busy = false;
  Problem? error;
  bool get more => page < pages;
  Future<void> load(
    Api api,
    String path,
    Map<String, String> filter, {
    bool append = false,
  }) async {
    if (append && (busy || !more)) return;
    final current = ++revision;
    busy = true;
    error = null;
    if (!append) {
      items.clear();
      page = total = pages = 0;
    }
    try {
      final result = await api.call(
        path,
        params: {...filter, 'page': '${page + 1}', 'page_size': '20'},
      );
      if (current != revision) return;
      final list = (result['items'] as List).map((v) => Offer(v)).toList();
      items.addAll(list);
      page++;
      total = result['pagination']['total'];
      pages = result['pagination']['total_pages'];
    } on Problem catch (e) {
      if (current == revision) error = e;
    } catch (_) {
      if (current == revision) {
        error = const Problem('Не удалось прочитать данные.');
      }
    } finally {
      if (current == revision) busy = false;
    }
  }
}
