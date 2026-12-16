import 'package:material_ui/material_ui.dart';
import 'motion.dart';
import 'package:flutter/services.dart' show HapticFeedback;
import 'package:url_launcher/url_launcher.dart';
import 'api.dart';
import 'design.dart';
import 'mobile.dart';
part 'forms.dart';
part 'offers.dart';

/// Route state selects a variant. Bindings replace the sample slots before
/// rendering, so a failed request can never surface preview offers.
class BoundView extends Layout {
  BoundView(this.context, this.m);
  final BuildContext context;
  final Mobile m;
  int get r => m.route;
  late final int index;
  Part get body => screens[index].children[1].children.first;
  Feed get feed => switch (r) {
    0 => m.home,
    19 => m.saved,
    4 => m.results,
    _ => m.catalog,
  };
  final values = <Part, String>{};
  Offer? current;
  Widget screen() {
    final error = feed.error;
    index = switch (r) {
      0 => m.profile.isEmpty || feed.items.isEmpty ? 32 : 0,
      1 =>
        error != null && feed.items.isEmpty
            ? (error.offline ? 29 : 28)
            : feed.busy && feed.items.isEmpty
            ? 27
            : m.support
            ? 2
            : m.filter['category'] == 'land'
            ? 3
            : 1,
      4 =>
        m.search.text.trim().isEmpty
            ? (m.support ? 6 : 4)
            : feed.items.isEmpty && !feed.busy && error == null
            ? 30
            : m.support
            ? 7
            : 5,
      8 =>
        m.reset && m.deal == 'any'
            ? (m.support ? 12 : 11)
            : m.support
            ? 9
            : m.deal == 'sale'
            ? 10
            : 8,
      13 => m.support ? 14 : 13,
      15 => m.detail!.template,
      19 => feed.items.isEmpty ? 31 : 19,
      20 => m.signed ? 20 : 33,
      22 => m.authError ? 34 : 22,
      _ => r,
    };
    if (r == 15) {
      current = m.detail;
      bindDetail(current!);
    }
    if (index == 20) bindProfile();
    if (index == 0) current = m.home.items.first;
    return page(
      index,
      pageKey: PageStorageKey(
        '${m.api.signedIn}-$r-${r == 15
            ? m.detail?.id
            : r == 1 || r == 4
            ? m.kind + m.filter.toString() + (r == 4 ? m.search.text : "")
            : ""}',
      ),
      refresh: switch (r) {
        0 || 20 => m.signed ? m.account : null,
        1 || 19 => () => m.load(feed),
        4 when m.search.text.isNotEmpty => () => m.load(feed),
        _ => null,
      },
    );
  }

  Widget button(String text, VoidCallback f) => action(
    Container(
      alignment: Alignment.center,
      padding: const EdgeInsets.all(14),
      constraints: const BoxConstraints(minHeight: 48),
      decoration: BoxDecoration(
        color: lime,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Text(text, style: manrope(14, weight: 700)),
    ),
    f,
    text,
  );
  Widget notice(
    String text,
    VoidCallback retry, {
    String label = 'Повторить',
  }) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 20),
    child: Column(
      children: [
        Text(text, style: manrope(18, weight: 700)),
        const SizedBox(height: 16),
        button(label, retry),
      ],
    ),
  );
  Widget get spinner => const Padding(
    padding: EdgeInsets.all(24),
    child: Center(child: BusyIndicator()),
  );
  void setText(Part p, List<String> data) {
    final texts = p.tree.where((c) => c.text != null).toList();
    for (var i = 0; i < texts.length && i < data.length; i++) {
      values[texts[i]] = data[i];
    }
  }

  void setDirect(Part p, List<String> data) {
    var i = 0;
    for (final c in p.children) {
      if (c.text != null && i < data.length) values[c] = data[i++];
    }
  }

  Widget tap(Part p, VoidCallback? fn, {Widget? child, String? label}) {
    final w = child ?? box(p);
    if (fn == null) return w;
    return action(label == null ? w : Semantics(label: label, child: w), () {
      FocusScope.of(context).unfocus();
      fn();
    }, label ?? p.label);
  }

  @override
  Widget build(Part p) {
    final n = p.name;
    if (p == body) {
      if ([0, 20].contains(r) && m.signed) {
        if (m.loading) return spinner;
        if (m.failure != null) {
          return box(p, content: [notice(m.failure!.message, m.account)]);
        }
        if (r == 0 && feed.error != null && feed.items.isEmpty) {
          return box(p, content: [notice(feed.error!.message, m.account)]);
        }
      }
      if (r == 19 && feed.items.isEmpty) {
        if (feed.busy) return spinner;
        if (feed.error != null) {
          return box(
            p,
            content: [notice(feed.error!.message, () => m.load(feed))],
          );
        }
      }
      if ([1, 2, 3, 5, 7, 19].contains(index)) return listing(p);
      if (index == 0) return home(p);
      if (index == 32 && m.profile.isNotEmpty) {
        setText(p.find('Подборка по профилю'), [
          'Пока нет рекомендаций',
          'Попробуйте изменить параметры бизнеса или открыть каталог.',
          'Изменить профиль',
        ]);
      }
      if (r == 15) return details(p);
      if (r == 21 || r == 25 || r == 26) return businessForm(p);
    }
    if (p.text != null) return box(p, value: values[p]);
    if (n == 'Словесный знак «Торга»') {
      // The wordmark and its separate dot form one graphic.
      return FittedBox(
        fit: BoxFit.scaleDown,
        child: MediaQuery.withNoTextScaling(child: box(p)),
      );
    }
    if (n == 'Регион' && p.children.any((c) => c.text == 'Башкортостан')) {
      return FittedBox(fit: BoxFit.scaleDown, child: box(p));
    }
    if (n == 'Заголовок выдачи' ||
        n == 'Цена и метраж' ||
        n == 'Цена и площадь') {
      // Bind now: the same template is reused for different offers.
      final normal = box(p);
      final stacked = Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 4,
        children: [for (final child in p.children) build(child)],
      );
      return LayoutBuilder(
        builder: (ctx, constraints) {
          final scale = MediaQuery.textScalerOf(ctx).scale(14) / 14;
          return constraints.maxWidth < 238 * scale ? stacked : normal;
        },
      );
    }
    if (n == 'Навигация / Разделы') {
      final tab = const {
        'Главная': 0,
        'Каталог': 1,
        'Избранное': 19,
        'Профиль': 20,
      }[p.label]!;
      final icon = p.children.first;
      final reduced = MediaQuery.disableAnimationsOf(context);
      return Semantics(
        selected: r == tab,
        child: tap(
          p,
          () {
            if (m.route != tab) m.go(tab);
          },
          child: box(
            p,
            content: [
              AnimatedContainer(
                key: ValueKey(reduced),
                duration: reduced ? Duration.zero : Motion.choice,
                curve: Motion.standard,
                decoration: BoxDecoration(
                  color: icon.data['color'] == null
                      ? Colors.transparent
                      : Color(icon.data['color']),
                  borderRadius: BorderRadius.circular(
                    icon.numAt('radius') ?? 0,
                  ),
                ),
                child: box(icon, background: Colors.transparent),
              ),
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 3),
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  child: MediaQuery.withClampedTextScaling(
                    maxScaleFactor: 1.35,
                    child: build(p.children.last),
                  ),
                ),
              ),
            ],
          ),
        ),
      );
    }
    if ((r == 25 || r == 26) &&
        n == 'Шаг ${r - 23}' &&
        m.history.length > 1 &&
        m.history[m.history.length - 2] == r - 1 &&
        !MediaQuery.disableAnimationsOf(context)) {
      return TweenAnimationBuilder<Color?>(
        tween: ColorTween(begin: Motion.track, end: Color(p.data['color'])),
        duration: Motion.step,
        curve: Motion.standard,
        builder: (_, c, _) => box(p, background: c),
      );
    }
    if (n == 'Назад' || n == 'Закрыть') return tap(p, m.back, label: n);
    if (n == 'Избранное / Переключатель' && current != null) {
      return bookmark(current!);
    }
    if (n == 'Фото объекта') return photos(p);
    if (n == 'Поиск / Состояния') {
      if (r == 4) return search(p);
      return tap(p, () {
        m.query('');
        m.go(4);
      });
    }
    if (n == 'Имущество или поддержка' &&
        [27, 28, 29].contains(index) &&
        m.support) {
      // Render the support variant once, then bind its children normally.
      return box(screens[2].find(n));
    }
    if (n == 'Фильтры') return tap(p, m.filters, label: n);
    if (n == 'Сортировка') {
      setText(p, [sorts[m.sort]!]);
      return tap(p, () => m.go(13));
    }
    if (r == 13 && sorts.containsValue(n)) {
      final key = sorts.keys.firstWhere((k) => sorts[k] == n);
      final selected = key == m.sort;
      final active = screens[index].find('Сначала новые');
      return tap(
        p,
        () {
          m.order(key);
        },
        child: box(
          p,
          background: selected
              ? Color(active.data['color'])
              : Colors.transparent,
          content: [
            Expanded(child: build(p.children.first)),
            if (selected) build(active.children.last),
          ],
        ),
      );
    }
    if (r == 15 && n == 'Почему в подборке' && current!.review) {
      return box(
        p,
        content: [
          SizedBox.square(
            key: const ValueKey('property-review'),
            dimension: 16,
            child: build(screens.first.find('Rune / alert / bronze / 19')),
          ),
          Expanded(child: build(p.children.last)),
        ],
      );
    }
    if (r == 0) {
      if (n == 'Главная / Переключатель задачи' ||
          ['Аренда', 'Земля', 'Поддержка'].contains(n)) {
        return tap(
          p,
          () => m.section(
            p.label == 'Поддержка',
            category: p.label == 'Земля' ? 'land' : null,
            rent: p.label == 'Аренда',
          ),
        );
      }
      if (n == 'Поддержка · Персональный акцент') {
        final item = current!;
        return tap(p, () => m.open(item));
      }
      if (n == 'Главная / Краткое предложение' ||
          n == 'Участок · требуется уточнение') {
        final item = current!;
        return tap(p, () => m.open(item));
      }
      if (n == 'Причина рекомендации' && current!.review) {
        return box(
          p,
          content: [
            build(screens.first.find('Rune / alert / bronze / 19')),
            Expanded(child: build(p.children.last)),
          ],
        );
      }
      if (n == 'Перейти в раздел поддержки') {
        final support = current!.support;
        return tap(p, () => m.section(support));
      }
    }
    if (n == 'Имущество' || n == 'Поддержка') {
      final selected = m.support == (n == 'Поддержка');
      return Semantics(
        selected: selected,
        child: tap(
          p,
          () {
            if (m.support != (n == 'Поддержка')) {
              m.section(n == 'Поддержка');
              HapticFeedback.selectionClick();
            }
          },
          child: StateOutline(
            active: selected,
            radius: 10,
            color: Motion.outline,
            child: box(p),
          ),
        ),
      );
    }
    if (inputs.containsKey(n) &&
        p.children.any((c) => c.name == 'Контур поля')) {
      return formField(p);
    }
    if (m.filtering && n == 'Тип сделки' && m.reset && m.deal == 'any') {
      return build(screens[8].find('Вид сделки'));
    }
    if ([8, 21, 26].contains(r) && deals.containsValue(n)) {
      return chip(p, false);
    }
    if ([21, 25].contains(r) && goals.containsValue(n)) return chip(p, true);
    if (n.startsWith('Открыть на ')) return sourceAction(p);
    if (n == 'Условия использования') {
      return tap(
        p,
        () => showModalBottomSheet<void>(
          context: context,
          sheetAnimationStyle: Motion.style(context),
          builder: (_) => SafeArea(
            child: Padding(
              padding: const EdgeInsets.all(24),
              child: Text(
                'Торга показывает сведения из открытых источников. Уточняйте условия участия у организатора. Официальный текст условий использования пока не предоставлен.',
                style: manrope(16),
              ),
            ),
          ),
        ),
      );
    }
    final VoidCallback? fn = switch (n) {
      'Войти' => r == 20 ? () => m.login() : m.auth,
      'Создать аккаунт' => () => m.login(register: true),
      'Уже есть аккаунт? Войти' => () => m.login(),
      'Зарегистрироваться' => m.auth,
      'Изменить профиль' || 'Настройки подбора' => () => m.edit(21),
      'Заполнить профиль' => () => m.edit(m.profile.isEmpty ? 24 : 21),
      'Выйти из аккаунта' => m.logout,
      'Сохранить профиль' || 'Готово' => () => m.save(),
      'Пропустить' => () => m.save(skip: true),
      'Продолжить' => () {
        if (m.route == index) m.step();
      },
      'Сбросить' => m.resetFilters,
      'Показать' => m.apply,
      'Помещение' || 'Консультация' => () => m.query(n.toLowerCase()),
      'Изменить запрос' => () => m.query(''),
      'Сбросить фильтры' => () {
        m.filter = {};
        m.load(m.catalog);
        m.query('');
      },
      'Повторить' => () => m.load(feed),
      'Смотреть все предложения' ||
      'Действие · Все предложения' ||
      'Открыть каталог' => () {
        if (r == 22) m.clearFields();
        m.section(false);
      },
      _ => null,
    };
    return tap(p, fn);
  }
}
