(function () {
  'use strict';

  const palette = ['#2d6a4f', '#e76f51', '#f4a261', '#e9c46a', '#264653',
                   '#52b788', '#b5838d', '#6d597a', '#8ab17d', '#40916c'];

  const rub = (v) =>
    v.toLocaleString('ru-RU', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + ' ₽';

  let categoryChart = null;
  let monthChart = null;

  // Запрос к API. Cookie сессии браузер прикладывает сам (тот же домен).
  async function getJSON(url) {
    const res = await fetch(url, { headers: { Accept: 'application/json' } });
    if (res.status === 401) {
      window.location.href = '/login';
      throw new Error('Требуется вход');
    }
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'Ошибка ' + res.status);
    return data;
  }

  function showError(id, msg) {
    const el = document.getElementById(id);
    el.textContent = msg || '';
    el.hidden = !msg;
  }

  // ---------- круговая диаграмма по категориям ----------
  async function loadCategories() {
    const form = document.getElementById('category-filter');
    const params = new URLSearchParams();
    if (form.from.value) params.set('from', form.from.value);
    if (form.to.value) params.set('to', form.to.value);

    showError('category-error', '');
    let data;
    try {
      data = await getJSON('/api/stats/by-category?' + params.toString());
    } catch (e) {
      showError('category-error', e.message);
      return;
    }

    const isEmpty = data.items.length === 0;
    document.getElementById('category-empty').hidden = !isEmpty;
    document.getElementById('category-box').hidden = isEmpty;
    document.getElementById('category-total').textContent = 'Всего: ' + rub(data.total);

    const labels = data.items.map((i) => i.category);
    const values = data.items.map((i) => i.total);

    if (categoryChart) {
      // график уже есть: только обновляем данные
      categoryChart.data.labels = labels;
      categoryChart.data.datasets[0].data = values;
      categoryChart.update();
      return;
    }
    categoryChart = new Chart(document.getElementById('category-chart'), {
      type: 'pie',
      data: { labels, datasets: [{ data: values, backgroundColor: palette }] },
      options: {
        maintainAspectRatio: false,
        plugins: {
          legend: { position: 'right' },
          tooltip: { callbacks: { label: (c) => `${c.label}: ${rub(c.parsed)}` } },
        },
      },
    });
  }

  // ---------- столбчатая диаграмма по месяцам ----------
  async function loadMonths() {
    const year = document.getElementById('month-filter').year.value;

    showError('month-error', '');
    let data;
    try {
      data = await getJSON('/api/stats/by-month?year=' + encodeURIComponent(year));
    } catch (e) {
      showError('month-error', e.message);
      return;
    }

    document.getElementById('month-total').textContent =
      `Всего за ${data.year} год: ${rub(data.total)}`;

    const labels = data.items.map((i) => i.label);
    const values = data.items.map((i) => i.total);

    if (monthChart) {
      monthChart.data.labels = labels;
      monthChart.data.datasets[0].data = values;
      monthChart.update();
      return;
    }
    monthChart = new Chart(document.getElementById('month-chart'), {
      type: 'bar',
      data: { labels, datasets: [{ label: 'Траты, ₽', data: values, backgroundColor: '#2d6a4f' }] },
      options: {
        maintainAspectRatio: false,
        scales: { y: { beginAtZero: true, ticks: { callback: (v) => v.toLocaleString('ru-RU') } } },
        plugins: {
          legend: { display: false },
          tooltip: { callbacks: { label: (c) => rub(c.parsed.y) } },
        },
      },
    });
  }

  // ---------- события ----------
  document.getElementById('category-filter').addEventListener('submit', (e) => {
    e.preventDefault(); // не перезагружаем страницу, а просто запрашиваем новые данные
    loadCategories();
  });
  document.getElementById('category-reset').addEventListener('click', () => {
    document.getElementById('category-filter').reset();
    loadCategories();
  });
  document.getElementById('month-filter').year.addEventListener('change', loadMonths);

  loadCategories();
  loadMonths();
})();