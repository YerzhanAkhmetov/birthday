// День / ночь — как в макете: data-theme на <html>, выбор хранится в localStorage.
import { ref } from 'vue';

export const night = ref(document.documentElement.dataset.theme === 'night');

export function toggleTheme() {
  const theme = night.value ? 'day' : 'night';
  document.documentElement.dataset.theme = theme;
  night.value = theme === 'night';
  try {
    localStorage.setItem('birthday-theme', theme);
  } catch {
    /* приватный режим — тема просто не запомнится */
  }
}
