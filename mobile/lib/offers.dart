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
    current = item;
    final p = item.support
        ? screens[2].find('Консультация по бизнес-плану')
        : screens[1].find(
            item.land ? 'Земельный участок' : 'Нежилое помещение',
          );
    setText(p.find('Название и тип'), [item.meta, item.title]);
    if (!item.support) {
      setText(p.find('Цена и площадь'), [item.cost, item.area]);
    }
    setDirect(p, [
      item.support
          ? [
              if (item.fields['amount_max'] != null) item.price,
              if (item.fields['recipients'] != null) item.fields['recipients'],
              item.status,
            ].join(' · ')
          : [
              if (item.fields['price'] != null) 'Начальная цена · ${item.vat}',
              item.status,
            ].join(' · '),
    ]);
    return tap(p, () => m.open(item));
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
        for (final item in feed.items) ...[
          card(item),
          build(line),
          const SizedBox(height: 10),
        ],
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

  Future<void> source() async {
    final uri = m.detail!.sourceUri;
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
