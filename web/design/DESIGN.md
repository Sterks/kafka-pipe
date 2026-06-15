# kafka-pipe Control Room — Design System

Визуальная система административной панели control-plane для kafka-pipe: управление множеством коннекторов, настройка параметров (hot-reload) и мониторинг процессов в реальном времени.

Стек фронта: **Vue 3 + Vite + TypeScript**, встраивается в Go-бинарь через `embed.FS`, отдаётся с health-сервера.

---

## 1. Направление

**Technical Swiss / Control Room, dark-first.**

Это не маркетинговый лендинг и не дженерик-дашборд из шаблона. Это операционный инструмент, у которого половина экрана — живые цифры (LSN, lag, throughput, offsets). Решения подчинены трём вещам: **плотность данных, читаемость чисел, мгновенная различимость статусов**.

Почему так:
- **Dark-first.** Ops-панели открыты часами, часто рядом с Grafana/логами. Тёмная база снижает усталость и даёт контраст для семантических статусов и графиков. Светлая тема есть, но вторична.
- **Швейцарская сетка.** Строгий 4px-грид, левое выравнивание, таблицы, минимум декора. Информация — герой, не оформление.
- **Моноширинные числа везде.** Любая метрика, offset, LSN, timestamp — `mono + tabular-nums`. При обновлении раз в секунду цифры не «прыгают» по ширине.

### Сознательно отвергнуто (anti-slop)
- ❌ Purple→blue градиенты, glassmorphism-карточки «для красоты».
- ❌ Крупные скруглления на всём подряд (карточки 6px, контролы 4px, не больше).
- ❌ Центрированный hero поверх стокового градиента.
- ❌ Анимации на скролл. Движение только функциональное: пульс live-индикатора, обновление спарклайнов, «прокрутка» меняющегося числа.
- ❌ Безличный системный шрифт без пары. Берём гротеск + моноширинный с чёткой ролью.

---

## 2. Палитра

### Базовые поверхности (dark)
| Токен | Hex | Применение |
|-------|-----|-----------|
| `bg.sunken` | `#070A0F` | дно приложения, инсеты |
| `bg.base` | `#0B0E14` | основной фон |
| `bg.surface` | `#12161F` | карточки, панели |
| `bg.raised` | `#1A1F2B` | поповеры, активные строки |
| `border.default` | `#232A38` | разделители |
| `border.strong` | `#313A4D` | акцентные границы, фокус-контейнеры |

Фон **не чисто чёрный** (`#070A0F`, не `#000`) — холодный near-black читается мягче и даёт слоям воздух.

### Текст
`text.primary #E6EAF2` → `secondary #9AA4B8` → `muted #5E6880`. Три уровня иерархии достаточно; чисто белый текст не используем — `#E6EAF2` снимает гудение на тёмном.

### Акцент
Один основной акцент — **teal `#2DD4BF`** (поток/живое). Это не «бренд ради бренда»: бирюза семантически означает «данные текут». Вторичный — **sky `#38BDF8`** только для ссылок/интерактива, дозированно. Никаких двух конкурирующих ярких цветов на одном экране.

### Семантические статусы коннектора (ядро системы)
| Статус | Цвет | Значение |
|--------|------|----------|
| `running` | `#34D399` зелёный | работает, lag в норме |
| `lagging` | `#FBBF24` янтарный | работает, но отставание растёт |
| `error` | `#F87171` красный | ошибки/реконнекты, остановлен по сбою |
| `paused` | `#94A3B8` серый | приостановлен оператором |
| `starting` | `#60A5FA` синий | поднимается/реконнект |

Цвет статуса = единственный «громкий» цвет в строке коннектора. Так оператор сканирует список из 30 коннекторов за секунду.

### Палитра графиков
`['#2DD4BF','#38BDF8','#A78BFA','#FBBF24','#FB7185','#A3E635']` — фиксированный порядок серий. Lag всегда янтарный, errors всегда красный, throughput-in бирюза / out голубой — цвета закреплены за смыслом, не назначаются случайно.

---

## 3. Типографика

- **UI-шрифт:** Inter (гротеск) — нейтральный, плотный, отличная читаемость мелких размеров.
- **Числовой/моно:** JetBrains Mono — для метрик, ID, LSN, offsets, timestamp, code/YAML.

Стратегия пары: **текст — sans, цифры — mono**. Это не стиль, а функция: моноширинные таблично выровнены и стабильны по ширине при live-обновлении.

Шкала (дашборд мелкий намеренно):
```
micro 11 · xs 12 · sm 13 · base 14 · md 15 · lg 18 · xl 24 · display 32
metric 28 / metric_sm 20  (mono, для крупных KPI-плиток)
```
Иерархия строится **контрастом масштаба** (28px метрика над 11px CAPS-лейблом), а не жирностью везде.

---

## 4. Пространство, форма, тень

- **Грид 4px.** Вся раскладка кратна 4. Плотные строки таблиц 36px (compact 30px).
- **Радиусы сдержанные:** карточка 6px, контрол 4px, pill 999px (только статус-чипы и теги). Большие скругления = «мягко/игрушечно», не подходит ops.
- **Тени почти не используем** — на тёмном глубину держат границы и фон. Тень только у плавающих слоёв (поповер/модал) и **glow-акцент** у live-элементов (`glow_accent`) и критических ошибок (`glow_error`).

---

## 5. Движение

Только `transform`/`opacity` (compositor-friendly).
- **Live-пульс** (`duration.pulse 1600ms`): мягкое дыхание точки у активного стрима.
- **Roll чисел:** меняющееся значение «прокручивается», не мигает — глаз не дёргается.
- **Спарклайны:** новая точка вдвигается слева, плавный сдвиг.
- Переходы UI — `fast 140ms` / `normal 220ms`, easing `standard`.
- `prefers-reduced-motion`: пульс и roll отключаются, остаётся статичное состояние.

---

## 6. Ключевые компоненты

| Компонент | Назначение | Заметки |
|-----------|-----------|---------|
| **StatusPill** | статус коннектора | pill, цвет фона `*_subtle` + точка статуса; при `running` — пульс |
| **ConnectorRow** | строка реестра | класс·имя·статус·lag·throughput·sparkline·действия |
| **MetricTile** | KPI (msgs/s, lag, err rate) | крупная mono-метрика + CAPS-лейбл + дельта-стрелка + микро-спарклайн |
| **Sparkline** | тренд метрики inline | SVG, без осей, цвет закреплён за метрикой |
| **TimeseriesChart** | lag/throughput во времени | сетка `chart.grid`, area-fill `opacity 0.14` |
| **OffsetsTable** | offsets по партициям | плотная mono-таблица, подсветка отстающих партиций |
| **LogFeed** | поток ошибок/событий | моно, виртуализированный, авто-tail, фильтр по уровню |
| **ConfigForm** | параметры коннектора | hot-reloadable поля помечены ⚡; структурные (url/slot/tables) — бейдж «требует рестарт» |
| **LiveDot** | индикатор live-соединения SSE | пульс при активном потоке, серый при разрыве |

### Важно про hot-reload в UI
Параметры делятся визуально на два класса:
- ⚡ **Live** (batch.size/timeout, routes, skip.delete) — применяются на лету, форма пишет и подтверждает «applied».
- 🔒 **Structural** (pg.url, slot, publication, tables, brokers) — требуют пересоздания соединения; форма показывает бейдж «restart required» и не обещает мгновенного эффекта.

Честность интерфейса важнее «всё на лету» — оператор должен понимать, что реально применилось.

---

## 7. Раскладка

```
┌─ topbar 52px ───────────────────────────────────────────────┐
│ logo · global status · env · LiveDot · user                  │
├─ sidebar 248px ─┬─ content (max 1600) ───────────────────────┤
│ Overview        │  заголовок раздела + действия              │
│ Connectors      │  ──────────────────────────────────────    │
│ pg.Source       │  плотная сетка карточек/таблиц             │
│ ch.Sink         │                                            │
│ s3.Sink         │                                            │
│ Topics          │                                            │
│ Logs            │                                            │
│ Settings        │                                            │
└─────────────────┴────────────────────────────────────────────┘
```
Sidebar сворачивается до 64px (иконки). Контент — швейцарские колонки, левое выравнивание, без центровки.

---

## 8. Маппинг на токены во Vue

```
design-tokens.json
  → scripts/build-tokens.ts  (генерит src/styles/tokens.css : CSS custom properties)
  → src/styles/tokens.css    (:root[data-theme=dark|light])
  → компоненты используют var(--color-bg-surface), var(--space-3), var(--radius-md)
```

Правила:
- Никаких hex/px в компонентах — только `var(--token)`.
- Тема переключается `data-theme` на `<html>`; статусы и chart-палитра общие для обеих тем.
- Числа — утилита-класс `.num` (`font-family: var(--font-mono); font-variant-numeric: tabular-nums`).

---

## 9. Доступность

- Контраст `text.primary` на `bg.surface` ≈ 12:1; `secondary` ≈ 6:1 (≥ WCAG AA).
- Статус **не только цветом** — точка/иконка + текстовая подпись (дальтонизм).
- Фокус-кольцо `border.focus` (teal) 2px на всех интерактивных элементах.
- Touch-таргеты ≥ 32px в плотном режиме, ≥ 44px на мобильном.
- `prefers-reduced-motion` гасит пульс/roll.

---

## 10. Превью

`design-preview.html` — самодостаточная страница (без зависимостей) с живым макетом дашборда: реестр коннекторов со статусами, KPI-плитки, спарклайны/таймсерии с фейковым realtime, таблица offsets, лента ошибок, плюс свотчи токенов. Открыть в браузере:

```sh
open web/design/design-preview.html
```

---

## 11. Компонентная база — shadcn-vue

Панель строится на **shadcn-vue** (порт shadcn/ui на Vue 3, основан на **Reka UI** — бывш. Radix Vue — + Tailwind). Не React-версия. shadcn — это не npm-зависимость, а copy-paste примитивы с доступностью «из коробки» и темой на CSS-переменных. Наши токены ⇒ тема shadcn без переходного слоя.

### Файл темы
`shadcn-theme.css` — маппинг `design-tokens.json` на контракт переменных shadcn-vue (`--background`, `--foreground`, `--card`, `--primary`, `--muted`, `--border`, `--ring`, `--radius`, `--chart-1..5`, sidebar-блок). Dark — основной (`.dark`), light — вариант (`:root`). Плюс доменные расширения (`--status-*`, `--metric-*`), которых в shadcn нет.

### Установка
```sh
cd web && npm create vite@latest . -- --template vue-ts
npx shadcn-vue@latest init          # выбрать Tailwind + CSS-vars
# вставить блоки :root/.dark из shadcn-theme.css в src/assets/index.css
npx shadcn-vue@latest add button card table badge tabs dialog sheet \
    form input select toast tooltip dropdown-menu scroll-area separator chart
```

### Маппинг примитивов на компоненты панели
| Наш компонент | На чём строится (shadcn-vue) |
|---------------|------------------------------|
| `StatusPill` | `Badge` (variant `outline`) + точка-`<span>` с `--status-*` + пульс |
| `ConnectorRow` | `Table` (`TableRow`/`TableCell`) + StatusPill + inline Sparkline |
| `MetricTile` | `Card` + крупная `.num`-метрика + дельта + микро-Sparkline |
| `TimeseriesChart` | `Chart` (shadcn-vue chart, на **unovis**) — area/line, `--chart-*` |
| `Sparkline` | свой SVG-компонент (shadcn не даёт) |
| `OffsetsTable` | `Table` плотная + `--status-lagging` подсветка |
| `LogFeed` | `ScrollArea` + виртуализация (`@tanstack/vue-virtual`) |
| `ConfigForm` | `Form` + `Input`/`Select` + `Tooltip`; ⚡/🔒 бейджи через `Badge` |
| Боковое меню | `Sheet` (mobile) + sidebar-vars; навигация — свой список |
| Действия коннектора | `DropdownMenu`, подтверждения — `Dialog`, уведомления — `Toast` |

### Tailwind preset (фрагмент)
```ts
// tailwind.config.ts — цвета ссылаются на CSS-vars из shadcn-theme.css
export default {
  darkMode: ['class'],
  theme: { extend: { colors: {
    background: 'var(--background)', foreground: 'var(--foreground)',
    card: { DEFAULT: 'var(--card)', foreground: 'var(--card-foreground)' },
    primary: { DEFAULT: 'var(--primary)', foreground: 'var(--primary-foreground)' },
    muted: { DEFAULT: 'var(--muted)', foreground: 'var(--muted-foreground)' },
    destructive: { DEFAULT: 'var(--destructive)', foreground: 'var(--destructive-foreground)' },
    border: 'var(--border)', input: 'var(--input)', ring: 'var(--ring)',
    status: { running:'var(--status-running)', lagging:'var(--status-lagging)',
              error:'var(--status-error)', paused:'var(--status-paused)', starting:'var(--status-starting)' },
  }, borderRadius: { lg:'var(--radius)', md:'calc(var(--radius) - 2px)', sm:'calc(var(--radius) - 4px)' },
     fontFamily: { mono:['JetBrains Mono','ui-monospace','monospace'] } } },
}
```

### Оговорки (важно)
- **Дефолтный shadcn = дженерик.** Базовый вид shadcn — ровно тот «безличный» стиль, что в §1 отвергнут. Спасает тяжёлое переопределение темой (`shadcn-theme.css`) + закреплённая типографика (Inter/JetBrains Mono) + кастомные статус/метрик-компоненты. Не оставлять примитивы в дефолте.
- **Числа.** Любой `.num` внутри shadcn-компонентов — моноширинный tabular-nums (утилита в теме).
- **Графики.** shadcn-vue `Chart` тянет unovis (вес). Для inline-спарклайнов он избыточен — там свой лёгкий SVG. unovis только для крупных TimeseriesChart.
- **Радиус.** `--radius: 6px` — сдержанно. Не поднимать: над-скругление возвращает игрушечность.
- **Источник правды — `design-tokens.json`.** `shadcn-theme.css` генерируется/сверяется с ним (`scripts/build-tokens.ts`), не правится вручную в отрыве.

Целевой вид всех shadcn-компонентов задаёт `design-preview.html` — он и есть эталон, который тема обязана воспроизвести.
