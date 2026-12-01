// Тема день/ночь до отрисовки страницы (как в макете): ?theme=day|night → сохранённая → системная.
try {
  const preview = new URLSearchParams(location.search).get('theme');
  document.documentElement.dataset.theme
    = (preview === 'day' || preview === 'night'
      ? preview
      : null)
    || localStorage.getItem('birthday-theme')
    || (matchMedia('(prefers-color-scheme: dark)').matches
      ? 'night'
      : 'day');
} catch {
  document.documentElement.dataset.theme = 'day';
}
