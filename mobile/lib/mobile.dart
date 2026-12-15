import 'dart:async';
import 'dart:convert';
import 'package:material_ui/material_ui.dart';
import 'api.dart';
import 'design.dart';

const forms = {
  'ip': 'Индивидуальный предприниматель',
  'company': 'Компания',
  'self_employed': 'Самозанятый',
  'nko': 'НКО',
  'farm': 'Фермерское хозяйство',
  'individual': 'Физическое лицо',
  'other': 'Другое',
};
const sectors = {
  'trade_services': 'Торговля и услуги',
  'light_industry': 'Лёгкая промышленность',
  'manufacturing': 'Производство',
  'forestry': 'Лесное хозяйство',
  'agriculture': 'Сельское хозяйство',
  'tourism': 'Туризм',
  'it': 'ИТ',
  'culture': 'Культура',
  'construction': 'Строительство',
  'transport': 'Транспорт',
  'housing_services': 'ЖКХ',
  'other': 'Другое',
};
const stages = {
  'idea': 'Идея',
  'starting': 'Запуск бизнеса',
  'operating': 'Действующий бизнес',
  'expanding': 'Расширение',
};
const goals = {
  'rent_property': 'Аренда помещения',
  'land': 'Земельный участок',
  'financial_support': 'Финансовая поддержка',
  'consulting': 'Консультации',
  'buy_property': 'Покупка помещения',
  'export': 'Экспорт',
  'training': 'Обучение',
  'other': 'Другое',
};
const deals = {'any': 'Любой', 'rent': 'Аренда', 'sale': 'Покупка'};
const statuses = {
  '': 'Все доступные',
  'open': 'Приём открыт',
  'published': 'Опубликовано',
  'unknown': 'Статус уточняется',
  'cancelled': 'Отменено',
  'unavailable': 'Недоступно',
  'stopped': 'Приостановлено',
  'closed': 'Закрыто',
};
const sorts = {
  'newest': 'Сначала новые',
  'deadline': 'Ближайший срок',
  'price_asc': 'По возрастанию цены',
};
const inputs = {
  'Электронная почта': 'email',
  'Пароль': 'password',
  'Повторите пароль': 'repeat',
  'Форма бизнеса': 'legal_form',
  'Отрасль': 'industry',
  'Стадия': 'business_stage',
  'Город': 'city',
  'Категория': 'category',
  'Статус': 'status',
  'Бюджет аренды, ₽ / мес.': 'budget_monthly',
  'Бюджет покупки, ₽': 'purchase_budget',
  'Площадь от, м²': 'area_min',
  'Площадь до, м²': 'area_max',
};
const select = {
  'legal_form': forms,
  'industry': sectors,
  'business_stage': stages,
  'status': statuses,
};
const tabs = [0, 1, 19, 20];

class Mobile extends ChangeNotifier {
  Mobile(this.api, this.message) {
    api.onExpired = () {
      clear();
      root(22);
      message('Сессия истекла. Войдите снова.');
    };
  }
  final Api api;
  final void Function(String) message;
  final history = <int>[22];
  int get route => history.last;
  bool loading = true,
      working = false,
      authError = false,
      support = false,
      reset = false;
  int generation = 0, detailRequest = 0;
  Feed catalog = Feed(), saved = Feed(), home = Feed(), results = Feed();
  Map<String, String> filter = {};
  final search = TextEditingController();
  final fields = <String, TextEditingController>{};
  final visible = <String>{};
  Json draft = {}, profile = {};
  List categories = [];
  final marks = <String, bool>{};
  final pending = <String>{};
  Offer? detail;
  bool opening = false;
  Problem? failure;
  bool get filtering => route == 8;
  bool get searching => route == 4 || history.contains(4);
  bool get signed => api.signedIn;
  String get sort => filter['sort'] ?? 'newest';
  String get deal => draft['preferred_transaction'] ?? 'any';
  String get kind => support ? 'support' : 'property';
  String get business => [
    if (profile['legal_form'] == 'ip')
      'ИП'
    else if (forms[profile['legal_form']] != null)
      forms[profile['legal_form']],
    if (profile['city'] != null) profile['city'],
  ].join(' · ');
  bool favorite(Offer item) =>
      marks[item.id] ?? item.data['is_favorite'] == true;
  TextEditingController input(String key) => fields.putIfAbsent(
    key,
    () => TextEditingController(text: draft[key]?.toString() ?? ''),
  );
  void clearFields() {
    for (final c in fields.values) {
      c.dispose();
    }
    fields.clear();
    visible.clear();
    draft = {};
    authError = false;
  }

  void clear() {
    generation++;
    loading = false;
    detailRequest++;
    marks.clear();
    pending.clear();
    profile = {};
    filter = {};
    search.clear();
    support = false;
    saved = Feed();
    home = Feed();
    results = Feed();
    catalog = Feed();
    detail = null;
    failure = null;
    opening = false;
    clearFields();
  }

  @override
  void dispose() {
    clearFields();
    search.dispose();
    api.onExpired = null;
    super.dispose();
  }

  Future<void> start() async {
    try {
      await api.restore();
    } catch (_) {
      message('Не удалось восстановить сессию.');
    }
    loading = false;
    root(signed ? 0 : 22);
  }

  void root(int r) {
    history
      ..clear()
      ..add(r);
    notifyListeners();
    if (r == 1 && catalog.page == 0 && !catalog.busy) load(catalog);
    if (r == 19 && signed) load(saved);
    if ((r == 0 || r == 20) && signed) account();
  }

  void go(int r) {
    if (r == 19 && !signed) {
      login();
      return;
    }
    if (tabs.contains(r)) {
      root(r);
      return;
    }
    history.add(r);
    notifyListeners();
  }

  void back() {
    if (history.length > 1) {
      final old = history.removeLast();
      if (old == 15) {
        opening = false;
        detail = null;
        detailRequest++;
      }
      if ([22, 23, 21, 24, 8].contains(old)) clearFields();
      notifyListeners();
    } else if (route == 23) {
      login();
    } else if (route != 0) {
      root(0);
    }
  }

  void login({bool register = false}) {
    clearFields();
    if (route == 23 &&
        history.length > 1 &&
        history[history.length - 2] == 22 &&
        !register) {
      back();
      return;
    }
    if ([22, 23].contains(route) && !register) {
      history.removeLast();
    }
    go(register ? 23 : 22);
  }

  Future<void> run(Future<void> Function() task) async {
    if (working) return;
    working = true;
    notifyListeners();
    try {
      await task();
    } on Problem catch (e) {
      if (route == 22 && e.message == 'Проверьте почту и пароль.') {
        authError = true;
      } else if (!e.expired) {
        message(e.message);
      }
    } catch (_) {
      message('Не удалось сохранить данные. Повторите попытку.');
    } finally {
      working = false;
      notifyListeners();
    }
  }

  Future<void> auth() => run(() async {
    final email = input('email').text.trim(), password = input('password').text;
    final register = route == 23;
    if (!RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch(email)) {
      throw const Problem('Введите корректную почту.');
    }
    final len = utf8.encode(password).length;
    if (len == 0 || len > 72 || (register && len < 8)) {
      throw const Problem('Пароль должен занимать от 8 до 72 байт.');
    }
    if (register && password != input('repeat').text) {
      throw const Problem('Пароли не совпадают.');
    }
    await api.authenticate(email, password, register: register);
    clear();
    root(register ? 24 : 0);
  });
  Future<void> logout() => run(() async {
    try {
      await api.logout();
    } finally {
      clear();
      root(20);
    }
  });
  Future<void> account() async {
    final stamp = ++generation;
    failure = null;
    loading = true;
    notifyListeners();
    try {
      final json = await api.call('profile');
      if (stamp != generation) return;
      profile = json['profile'] ?? {};
      if (profile.isNotEmpty && route == 0) {
        await load(home);
      } else {
        home = Feed();
      }
    } on Problem catch (e) {
      if (stamp == generation) failure = e;
    } finally {
      if (stamp == generation) {
        loading = false;
        notifyListeners();
      }
    }
  }

  Future<void> load(Feed feed, {bool append = false}) async {
    final path = feed == home
        ? 'recommendations'
        : feed == saved
        ? 'favorites'
        : 'opportunities';
    final params = <String, String>{
      if (path == 'opportunities') ...{
        'kind': kind,
        ...filter,
        if (feed == results) 'q': search.text.trim(),
      },
    };
    final future = feed.load(api, path, params, append: append);
    notifyListeners();
    await future;
    notifyListeners();
  }

  void section(bool next, {String? category, bool rent = false}) {
    support = next;
    filter = {'category': ?category, if (rent) 'transaction_type': 'rent'};
    catalog = Feed();
    root(1);
  }

  void query([String? value]) {
    if (value != null) search.text = value;
    results = Feed();
    if (search.text.trim().isNotEmpty) {
      load(results);
    } else {
      notifyListeners();
    }
  }

  void order(String key) {
    filter['sort'] = key;
    back();
    load(catalog);
    if (searching) load(results);
  }

  Future<void> open(Offer item) async {
    if (opening || route == 15) return;
    final stamp = ++detailRequest;
    opening = true;
    detail = item;
    go(15);
    try {
      final data = await api.call('opportunities/${item.id}');
      if (stamp == detailRequest) {
        detail = Offer({...data, if (item.match != null) 'match': item.match});
      }
    } on Problem catch (e) {
      if (stamp == detailRequest) {
        back();
        message(e.message);
      }
    } finally {
      if (stamp == detailRequest) {
        opening = false;
        notifyListeners();
      }
    }
  }

  Future<void> toggle(Offer item) async {
    if (!signed) {
      login();
      return;
    }
    final id = item.id;
    if (!pending.add(id)) return;
    final before = favorite(item);
    final owner = saved;
    marks[id] = !before;
    notifyListeners();
    try {
      await api.call('favorites/$id', verb: before ? 'DELETE' : 'POST');
      if (owner == saved && history.contains(19)) await load(saved);
    } catch (_) {
      if (owner == saved) {
        marks[id] = before;
        message('Не удалось изменить избранное.');
      }
    } finally {
      if (owner == saved) pending.remove(id);
      notifyListeners();
    }
  }

  void edit(int page) {
    if (!signed) {
      login();
      return;
    }
    clearFields();
    draft = {
      ...profile,
      'goals': [...?profile['goals']],
    };
    go(page);
  }

  Future<void> filters() async {
    clearFields();
    reset = false;
    draft = {
      ...filter,
      'preferred_transaction': filter['transaction_type'] ?? 'any',
      'budget_monthly': filter['price_month_max'],
      'purchase_budget': filter['purchase_price_max'],
    };
    go(8);
    if (categories.isEmpty) {
      try {
        categories = (await api.call('categories'))['items'];
        notifyListeners();
      } on Problem catch (e) {
        message(e.message);
      }
    }
  }

  void toggleVisibility(String key) {
    if (!visible.remove(key)) visible.add(key);
    notifyListeners();
  }

  void change(String key, dynamic value) {
    draft[key] = value;
    notifyListeners();
  }

  void resetFilters() {
    clearFields();
    reset = true;
    notifyListeners();
  }

  void step() {
    if (route == 24 &&
        [
          'legal_form',
          'industry',
          'business_stage',
        ].any((k) => draft[k] == null)) {
      message('Выберите форму бизнеса, отрасль и стадию.');
      return;
    }
    if (route == 25 && ((draft['goals'] as List?) ?? []).isEmpty) {
      message('Выберите хотя бы одну цель.');
      return;
    }
    go(route + 1);
  }

  String? field(String k) {
    final v = (fields[k]?.text ?? draft[k]?.toString() ?? '').trim();
    if (v.isEmpty) return null;
    if (k == 'city') return v;
    final s = v.replaceAll(' ', '').replaceAll(',', '.');
    if (!RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(s)) {
      throw const Problem(
        'Проверьте числовые поля. Допустимо два знака после запятой.',
      );
    }
    return s;
  }

  void validate() {
    if (double.parse(field('area_min') ?? '0') >
        double.parse(field('area_max') ?? 'Infinity')) {
      throw const Problem('Минимальная площадь больше максимальной.');
    }
  }

  Future<void> apply() => run(() async {
    validate();
    final q = <String, String>{if (sort != 'newest') 'sort': sort};
    for (final k in [
      'category',
      'status',
      'city',
      if (!support) ...['area_min', 'area_max'],
    ]) {
      final v = k == 'category' || k == 'status' ? draft[k] : field(k);
      if (v != null && v != '') q[k] = v;
    }
    if (!support) {
      if (deal != 'any') q['transaction_type'] = deal;
      final buy = deal == 'sale';
      final budget = field(buy ? 'purchase_budget' : 'budget_monthly');
      if (budget != null) {
        q[buy ? 'purchase_price_max' : 'price_month_max'] = budget;
      }
    }
    filter = q;
    back();
    load(catalog);
    if (searching) load(results);
  });
  Future<void> save({bool skip = false}) => run(() async {
    if (!skip) validate();
    final body = {
      'region_code': '02',
      'goals': draft['goals'] ?? [],
      'city': field('city'),
      for (final k in ['legal_form', 'industry', 'business_stage']) k: draft[k],
      'preferred_transaction': skip ? null : deal,
      for (final k in [
        'area_min',
        'area_max',
        'budget_monthly',
        'purchase_budget',
      ])
        k: skip ? null : field(k),
    };
    await api.call('profile', verb: 'PUT', body: body);
    final fromEdit = route == 21;
    clearFields();
    root(fromEdit ? 20 : 0);
  });
}
