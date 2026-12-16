part of 'views.dart';

String countLabel(int n) {
  final tail = n % 10;
  final suffix = n % 100 >= 11 && n % 100 <= 14
      ? 'ий'
      : tail == 1
      ? 'ие'
      : tail >= 2 && tail <= 4
      ? 'ия'
      : 'ий';
  return '$n предложен$suffix';
}

String printable(dynamic v) {
  if (v is Map) {
    return v.entries.map((e) => '${e.key} · ${printable(e.value)}').join('\n');
  }
  if (v is List) return v.map(printable).join(', ');
  return v?.toString().trim() ?? '';
}

extension OfferSource on Offer {
  bool get isDemo =>
      data['source']?['code'] == 'demo60' ||
      title.startsWith('[ДЕМО] ') ||
      title.startsWith('[ТЕСТ] ');

  bool get usesPortal => isDemo && sourceUri == null;

  Uri? get destination => usesPortal
      ? Uri.parse(
          support
              ? 'https://investrb.ru/ru/business/support/support/'
              : 'https://torgi.gov.ru/new/public/lots/reg',
        )
      : sourceUri;
}

extension Offers on BoundView {
  Widget bookmark(Offer item) {
    final on = m.favorite(item);
    final template = screens[on ? 19 : 1].find('Избранное / Переключатель');
    final busy = m.pending.contains(item.id);
    return Semantics(
      key: ValueKey('bookmark-${item.id}'),
      container: true,
      toggled: on,
      enabled: !busy,
      liveRegion: true,
      value: busy ? (on ? 'Сохраняем…' : 'Удаляем…') : null,
      child: tap(
        template,
        () => m.toggle(item),
        label: on ? 'Убрать из избранного' : 'В избранное',
        child: Stack(
          alignment: Alignment.center,
          children: [
            box(screens[1].find('Избранное / Переключатель')),
            if (MediaQuery.disableAnimationsOf(context))
              if (on) box(template) else const SizedBox.shrink()
            else
              AnimatedOpacity(
                opacity: on ? 1 : 0,
                duration: Motion.bookmark,
                curve: Motion.out,
                child: box(screens[19].find('Избранное / Переключатель')),
              ),
            if (busy)
              const Positioned(
                bottom: 5,
                child: DecoratedBox(
                  decoration: BoxDecoration(shape: BoxShape.circle, color: ink),
                  child: SizedBox.square(dimension: 4),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Widget card(Offer item) {
    final template = item.support
        ? screens[2].find('Консультация по бизнес-плану')
        : screens[1].find(
            item.land ? 'Земельный участок' : 'Нежилое помещение',
          );
    final city = item.data['city'] as String?;
    const prefix = '[ДЕМО] ';
    final demo = item.isDemo;
    var title = item.title.startsWith(prefix)
        ? item.title.substring(prefix.length)
        : item.title;
    // The demo feed also includes the city in the title. Keep it once in the metadata.
    if (demo && city != null && title.endsWith(' · $city')) {
      title = title.substring(0, title.length - ' · $city'.length);
    }
    final meta = [
      item.support ? item.data['category']['name'] : item.transaction,
      if (city != null && city.isNotEmpty) city,
    ].join(' · ');
    final large = MediaQuery.textScalerOf(context).scale(14) > 17;
    final heading = Text(title, style: manrope(17, line: 22));
    final icon = template.find('Тип предложения');
    final detail = item.support
        ? item.fields['recipients'] as String?
        : item.area;
    final secondary = manrope(12, weight: 500, color: muted, line: 16);
    return tap(
      template,
      () => m.open(item),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Container(
                  width: 44,
                  height: 44,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: Color(icon.data['color']),
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: SizedBox.square(
                    dimension: 24,
                    child: FittedBox(child: box(icon.children.first)),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(meta, style: secondary),
                      if (!large) ...[const SizedBox(height: 2), heading],
                    ],
                  ),
                ),
                SizedBox.square(dimension: 48, child: bookmark(item)),
              ],
            ),
            if (large) ...[const SizedBox(height: 5), heading],
            const SizedBox(height: 6),
            SizedBox(
              width: double.infinity,
              child: Wrap(
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: 12,
                runSpacing: 3,
                children: [
                  _cardPrice(item, large),
                  if (detail != null && detail.isNotEmpty)
                    Text(
                      detail,
                      style: manrope(
                        item.support || item.fields['area_m2'] == null
                            ? 13
                            : 15,
                        color: item.support ? muted : ink,
                      ),
                    ),
                ],
              ),
            ),
            if (!item.support && item.fields['price'] != null) ...[
              const SizedBox(height: 2),
              Text('Начальная цена · ${item.vat}', style: secondary),
            ],
            const SizedBox(height: 6),
            SizedBox(
              width: double.infinity,
              child: Wrap(
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: 10,
                runSpacing: 4,
                children: [
                  Text(item.status, style: secondary),
                  if (demo)
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 8,
                        vertical: 3,
                      ),
                      decoration: BoxDecoration(
                        color: Motion.selected,
                        borderRadius: BorderRadius.circular(7),
                      ),
                      child: Text(
                        'Демо',
                        style: manrope(12, weight: 700, line: 15),
                      ),
                    ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _cardPrice(Offer item, bool large) {
    if (item.fields[item.support ? 'amount_max' : 'price'] == null) {
      return Text(item.price, style: manrope(16, color: muted, line: 22));
    }
    final period = !item.support && item.period.isNotEmpty
        ? ' /\u00a0${item.period}'
        : '';
    final price = item.price.replaceAll(' ', '\u00a0');
    if (large) {
      // Allow the unit to move with the period when the full price cannot fit.
      final amount = price
          .replaceFirst('До\u00a0', '')
          .replaceFirst('\u00a0₽', '');
      return Wrap(
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: 6,
        runSpacing: 2,
        children: [
          if (item.support) Text('До', style: manrope(15, color: muted)),
          Text(
            amount,
            style: manrope(
              MediaQuery.sizeOf(context).width < 355 ? 20 : 24,
              weight: 700,
            ),
          ),
          if (price.endsWith('₽') || period.isNotEmpty)
            Text(
              '${price.endsWith('₽') ? '₽' : ''}$period',
              style: manrope(16),
            ),
        ],
      );
    }
    return Text.rich(
      TextSpan(
        children: [
          TextSpan(text: price, style: manrope(24, weight: 700, line: 29)),
          if (period.isNotEmpty)
            TextSpan(
              text: period,
              style: manrope(14, color: muted),
            ),
        ],
      ),
    );
  }

  List<Widget> get next => [
    if (feed.busy)
      spinner
    else if (feed.error != null)
      notice(feed.error!.message, () => m.load(feed, append: feed.page > 0))
    else if (feed.more)
      button('Показать ещё', () => m.load(feed, append: true)),
  ];
  Widget listing(Part p) {
    final count = countLabel(feed.total);
    if (r == 19) {
      setDirect(p, ['Избранное', count]);
    } else {
      setDirect(p.find('Заголовок выдачи'), [count]);
    }
    final begin = p.children.indexWhere(
      (c) => c.children.any((a) => a.name == 'Содержание и избранное'),
    );
    final line = p.find('Разделитель');
    return box(
      p,
      content: [
        for (final c in p.children.take(begin)) build(c),
        if (feed.items.isEmpty && feed.error == null && !feed.busy)
          notice(
            'Ничего не найдено',
            () => m.section(m.support),
            label: 'Сбросить фильтры',
          ),
        for (final item in feed.items) ...[card(item), build(line)],
        ...next,
        if (feed.items.any((a) => a.title.startsWith('[ТЕСТ]')))
          build(p.children.last),
      ],
    );
  }

  Widget home(Part p) {
    final list = m.home.items, first = list.first;
    final hero = p.find('Поддержка · Персональный акцент');
    setDirect(hero, [
      first.title,
      first.support ? first.fields['recipients'] ?? first.price : first.cost,
    ]);
    setText(hero.find('Причина рекомендации'), [first.why]);
    setText(hero.find('Перейти в раздел поддержки'), [
      first.support ? 'Меры поддержки' : 'Имущество',
    ]);
    setText(p.find('Настройки подбора'), [
      m.business.isEmpty ? 'Профиль' : m.business,
    ]);
    final content = [
      for (final c in p.children.take(list.length > 1 ? 7 : 4)) build(c),
    ];
    for (final item in list.skip(1)) {
      current = item;
      final c = p.find(
        item.review
            ? 'Участок · требуется уточнение'
            : 'Главная / Краткое предложение',
      );
      if (item.review) {
        setText(c, ['Требует уточнения', item.title]);
        content.add(
          Row(
            children: [
              Expanded(child: build(c)),
              bookmark(item),
            ],
          ),
        );
      } else {
        setText(c, [item.title, item.why]);
        content.add(build(c));
      }
      content.add(build(p.find('Разделитель')));
    }
    content.addAll(next);
    content.add(build(p.find('Действие · Все предложения')));
    if (list.any((a) => a.title.startsWith('[ТЕСТ]'))) {
      content.add(build(p.children.last));
    }
    return box(p, content: content);
  }

  void bindDetail(Offer o) {
    final f = o.fields;
    String field(String key, [String alt = 'Не указано']) =>
        printable(f[key]).isEmpty ? alt : printable(f[key]);
    void pair(String label, String value) =>
        setText(body.find('Параметр · $label'), [label, value]);
    final description = o.data['description'] ?? 'Описание не указано';
    if (o.support) {
      setDirect(body, [
        o.meta,
        o.title,
        description,
        'Условия',
        field('conditions'),
        'Документы',
        field('documents'),
        'Как обратиться',
        field('application_procedure'),
        'Оператор',
        field('operator'),
      ]);
      final why = body.find(
        index == 17 ? 'Почему в вашей подборке' : 'Сообщение / Типы',
      );
      setText(why, [o.match == null ? o.status : o.why, o.price]);
      pair('Кому доступно', field('recipients'));
      pair('Статус приёма', o.status);
    } else {
      setDirect(body, [
        o.meta,
        o.title,
        'Назначение',
        field('intended_use'),
        'Ограничения',
        field('restrictions'),
      ]);
      final price = body.find('Цена и параметры');
      final period = o.period.isEmpty
          ? (o.fields['transaction_type'] == 'sale'
                ? 'Покупка'
                : 'Период уточняется')
          : 'за ${o.period}';
      setText(
        price,
        index == 15
            ? [
                o.price,
                'Начальная цена · $period · ${o.vat}',
                o.area,
                'Площадь',
                o.why,
              ]
            : [
                o.price,
                '$period · ${o.area}',
                field('intended_use', 'Вид использования уточняется'),
              ],
      );
      pair('Адрес', field('address', o.data['city'] ?? 'Не указан'));
      pair('Статус', o.status);
      pair('Срок подачи', o.deadline);
    }
  }

  Widget details(Part p) {
    final o = m.detail!, f = o.fields;
    final extra = <String, dynamic>{
      if (!o.support) ...{
        'Описание': o.data['description'],
        'Кадастровый номер': f['cadastral_number'],
        'Периодичность платежа': f['payment_frequency'],
        'Характеристики': f['characteristics'],
      } else ...{
        'Требования': f['requirements'],
        'Контакты': f['contacts'],
        'Территория': f['territory'],
        'Правовое основание': f['legal_basis'],
        'Срок подачи': o.deadline,
      },
      if (o.match != null)
        o.why: (o.match!['reasons'] as List? ?? const [])
            .map((v) => v['text'])
            .join('\n'),
    };
    return box(
      p,
      content: [
        for (final c in p.children) build(c),
        for (final e in extra.entries)
          if (printable(e.value).isNotEmpty) ...[
            const SizedBox(height: 16),
            Text(e.key, style: manrope(16, weight: 800)),
            const SizedBox(height: 6),
            Text(printable(e.value), style: manrope(14, weight: 500)),
          ],
      ],
    );
  }

  Widget photos(Part p) {
    final images = (current!.fields['images'] as List? ?? [])
        .whereType<String>()
        .where((s) => Uri.tryParse(s)?.scheme == 'https')
        .toList();
    if (images.isEmpty) return box(p);
    return SizedBox(
      height: 192,
      child: PageView(
        children: [
          for (final url in images)
            ClipRRect(
              borderRadius: BorderRadius.circular(12),
              child: Image.network(
                url,
                fit: BoxFit.cover,
                cacheWidth: 900,
                errorBuilder: (_, _, _) => box(p),
              ),
            ),
        ],
      ),
    );
  }

  Widget sourceAction(Part p) {
    final item = m.detail!;
    if (!item.usesPortal) return tap(p, source);
    final label = item.support
        ? 'Перейти на портал ИнвестРБ'
        : 'Перейти на портал ГИС Торги';
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          'Демо · Прямой ссылки нет. Откроется каталог.',
          textAlign: TextAlign.center,
          style: manrope(12, weight: 500, color: muted, line: 16),
        ),
        const SizedBox(height: 6),
        tap(
          p,
          source,
          child: box(
            p,
            content: [
              Flexible(
                child: Text(
                  label,
                  textAlign: TextAlign.center,
                  style: p.children.first.style,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Future<void> source() async {
    final uri = m.detail!.destination;
    if (uri == null) {
      m.message('У этого предложения нет доступной ссылки на первоисточник.');
      return;
    }
    try {
      if (await launchUrl(uri, mode: LaunchMode.externalApplication)) return;
    } catch (_) {}
    m.message('Не удалось открыть ссылку.');
  }
}
