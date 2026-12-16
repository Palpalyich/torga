part of 'views.dart';

extension Forms on BoundView {
  Future<void> choose(
    String key,
    String title,
    Map<String, String> items,
  ) async {
    final result = await showModalBottomSheet<String>(
      context: context,
      sheetAnimationStyle: Motion.style(context),
      useSafeArea: true,
      backgroundColor: Colors.white,
      builder: (ctx) => SafeArea(
        child: ListView(
          shrinkWrap: true,
          padding: const EdgeInsets.all(24),
          children: [
            Text(title, style: manrope(24, weight: 800)),
            const SizedBox(height: 12),
            for (final e in items.entries)
              action(
                Container(
                  alignment: Alignment.centerLeft,
                  padding: const EdgeInsets.symmetric(vertical: 15),
                  decoration: BoxDecoration(
                    border: const Border(
                      bottom: BorderSide(color: Color(0xffd4ded5)),
                    ),
                    color: m.draft[key] == e.key
                        ? const Color(0xffeeecfc)
                        : null,
                  ),
                  child: Text(e.value, style: manrope(16)),
                ),
                () => Navigator.pop(ctx, e.key),
                e.value,
              ),
          ],
        ),
      ),
    );
    if (result != null) m.change(key, result);
  }

  Widget input(String key, Part template, String hint, {bool query = false}) {
    final secure = ['password', 'repeat'].contains(key),
        numeric = [
          'area_min',
          'area_max',
          'budget_monthly',
          'purchase_budget',
        ].contains(key);
    return TextField(
      key: ValueKey(key),
      controller: query ? m.search : m.input(key),
      style: template.style!.copyWith(color: ink),
      cursorColor: ink,
      obscureText: secure && !m.visible.contains(key),
      enableSuggestions: !secure,
      autocorrect: !secure,
      keyboardType: numeric
          ? const TextInputType.numberWithOptions(decimal: true)
          : key == 'email'
          ? TextInputType.emailAddress
          : TextInputType.text,
      textInputAction: query ? TextInputAction.search : TextInputAction.done,
      onSubmitted: query ? (_) => m.query() : null,
      decoration: InputDecoration(
        isDense: true,
        border: InputBorder.none,
        contentPadding: const EdgeInsets.symmetric(vertical: 10),
        hintText: hint,
        hintStyle: template.style!.copyWith(color: muted),
      ),
    );
  }

  Widget search(Part p) => FieldOutline(
    child: box(
      p,
      padding: EdgeInsets.only(right: p.children.length > 2 ? 0 : 12),
      content: [
        action(
          Semantics(
            container: true,
            label: 'Искать',
            child: SizedBox.square(
              dimension: 48,
              child: Center(child: build(p.children.first)),
            ),
          ),
          m.query,
          'Искать',
        ),
        Expanded(
          child: input(
            'search',
            p.children[1],
            'Название или описание',
            query: true,
          ),
        ),
        if (p.children.length > 2)
          tap(
            p.children.last,
            () => m.query(''),
            label: 'Очистить',
            child: SizedBox.square(
              dimension: 48,
              child: Center(child: build(p.children.last)),
            ),
          ),
      ],
    ),
  );
  Widget formField(Part p) {
    final key = inputs[p.name]!;
    final contour = p.find('Контур поля'),
        t = contour.children.firstWhere((e) => e.text != null);
    final opts = key == 'category'
        ? <String, String>{
            '': 'Все категории',
            for (final v in m.categories)
              if (v['kind'] == m.kind) v['code']: v['name'],
          }
        : select[key];
    final secret = key == 'password' || key == 'repeat';
    Widget value;
    if (opts != null) {
      final label = opts[m.draft[key] ?? ''] ?? 'Выберите';
      value = tap(
        contour,
        () => choose(key, p.name, opts),
        child: box(
          contour,
          content: [
            Expanded(child: box(t, value: label)),
            for (final c in contour.children)
              if (c.text == null) build(c),
          ],
        ),
      );
    } else {
      final hint = switch (key) {
        'email' => 'name@example.ru',
        'city' => r == 8 ? 'Весь Башкортостан' : 'Введите город',
        'password' => 'Введите пароль',
        'repeat' => 'Введите пароль ещё раз',
        'area_min' || 'area_max' => '—',
        _ => 'Без ограничения',
      };
      value = FieldOutline(
        error: m.authError && key == 'password',
        child: box(
          contour,
          padding: secret ? const EdgeInsets.only(left: 12) : null,
          content: [
            Expanded(
              child: Semantics(label: p.name, child: input(key, t, hint)),
            ),
            if (secret)
              Semantics(
                container: true,
                label: m.visible.contains(key)
                    ? 'Скрыть пароль'
                    : 'Показать пароль',
                button: true,
                child: action(
                  SizedBox.square(
                    dimension: 48,
                    child: Center(
                      child: build(
                        screens[22].find('Rune / Outline / eye / eye'),
                      ),
                    ),
                  ),
                  () => m.toggleVisibility(key),
                  'Пароль',
                ),
              ),
          ],
        ),
      );
    }
    return box(
      p,
      content: [
        for (final c in p.children)
          if (c == contour) value else build(c),
      ],
    );
  }

  Widget chip(Part p, bool goal) {
    final opts = goal ? goals : deals;
    final key = opts.keys.firstWhere((k) => opts[k] == p.name);
    final selected = goal
        ? (m.draft['goals'] as List?)?.contains(key) == true
        : m.deal == key;
    return Semantics(
      selected: selected,
      child: tap(
        p,
        () {
          if (goal) {
            final list = List<String>.from(m.draft['goals'] ?? []);
            if (!list.remove(key)) list.add(key);
            m.change('goals', list);
          } else {
            m.change('preferred_transaction', key);
          }
        },
        child: StateOutline(
          active: selected,
          color: Motion.outline,
          child: box(
            p,
            background: selected ? Motion.selected : Colors.white,
            outline: selected ? Colors.transparent : Motion.track,
          ),
        ),
      ),
    );
  }

  Widget businessForm(Part p) {
    final more = goals.keys.skip(4).toList();
    final selected = List<String>.from(m.draft['goals'] ?? []);
    return box(
      p,
      content: [
        for (final c in p.children) ...[
          if (c.name == 'Бюджет аренды, ₽ / мес.' && m.deal == 'sale')
            build(screens[10].find('Бюджет покупки, ₽'))
          else
            build(c),
          if (c.name == 'Цели бизнеса' && c.label.contains('Консультации'))
            action(
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 12),
                child: Text(
                  [
                    'Другие цели',
                    for (final k in selected.where(more.contains)) goals[k]!,
                  ].join(' · '),
                  style: manrope(14, weight: 700),
                ),
              ),
              () => showModalBottomSheet<void>(
                context: context,
                sheetAnimationStyle: Motion.style(context),
                builder: (ctx) => StatefulBuilder(
                  builder: (ctx, update) => SafeArea(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (final k in more)
                          CheckboxListTile(
                            activeColor: ink,
                            title: Text(goals[k]!, style: manrope(15)),
                            value: selected.contains(k),
                            onChanged: (_) {
                              update(() {
                                if (!selected.remove(k)) selected.add(k);
                              });
                              m.change('goals', selected);
                            },
                          ),
                        button('Готово', () => Navigator.pop(ctx)),
                      ],
                    ),
                  ),
                ),
              ),
              'Другие цели',
            ),
          if (c.name == 'Бюджет аренды, ₽ / мес.' && m.deal == 'any')
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: build(screens[10].find('Бюджет покупки, ₽')),
            ),
        ],
      ],
    );
  }

  void bindProfile() {
    final a = m.profile;
    String amount(String k, String unit) =>
        a[k] == null ? '' : '${number(a[k])} $unit';
    final prefs = [
      deals[a['preferred_transaction']],
      amount('budget_monthly', '₽ / мес.'),
      amount('purchase_budget', '₽'),
      if (a['area_min'] != null) 'от ${amount("area_min", "м²")}',
      if (a['area_max'] != null) 'до ${amount("area_max", "м²")}',
    ].whereType<String>().where((s) => s.isNotEmpty).join(' · ');
    setText(body.find('Бизнес и город'), [
      m.business.isEmpty ? 'Профиль не заполнен' : m.business,
    ]);
    final data = {
      'Отрасль': sectors[a['industry']] ?? a['industry'],
      'Стадия': stages[a['business_stage']],
      'Цели': (a['goals'] as List? ?? []).map((k) => goals[k]).join(', '),
      'Предпочтения': prefs,
    };
    for (final e in data.entries) {
      setText(body.find('Параметр · ${e.key}'), [
        e.key,
        e.value == null || e.value == '' ? 'Не указано' : e.value,
      ]);
    }
  }
}
