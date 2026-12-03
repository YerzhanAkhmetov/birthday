import type { Nullable } from 'shared/lib/types/app/app';
import { askDelete } from 'shared/lib/overlay';
import { shallowRef } from 'vue';

const AVATAR_SIZE = 256;
const MAX_FILE_SIZE = 5 * 1024 * 1024;
const BAD_FILE = 'Это не картинка или файл больше 5 МБ.';

// useAvatarPick — фото в «Моём профиле». Обрезаем по центру в квадрат 256×256 (аватар везде круглый, лишнее не шлём).
// На сервер уходит только по «Сохранить» (use-profile-form).
export function useAvatarPick() {
  // undefined — не трогали; null — удалить; строка — новое (base64 JPEG 256×256)
  const photo = shallowRef<Nullable<string> | undefined>(undefined);
  const photoUrl = shallowRef(''); // что показываем в круге
  const fileError = shallowRef('');

  // reset — окно открыли: показываем текущее фото (url — '' если его нет)
  function reset(url: string) {
    photo.value = undefined;
    photoUrl.value = url;
    fileError.value = '';
  }

  function pick(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    fileError.value = '';
    if (!file || !file.type.startsWith('image/') || file.size > MAX_FILE_SIZE) {
      fileError.value = BAD_FILE;
      return;
    }
    const img = new Image();
    img.onload = () => {
      const c = document.createElement('canvas');
      const k = Math.min(img.width, img.height);
      c.width = c.height = AVATAR_SIZE;
      c.getContext('2d')!.drawImage(img, (img.width - k) / 2, (img.height - k) / 2, k, k, 0, 0, AVATAR_SIZE, AVATAR_SIZE);
      const url = c.toDataURL('image/jpeg', 0.85);
      URL.revokeObjectURL(img.src);
      photo.value = url.slice(url.indexOf(',') + 1);
      photoUrl.value = url;
    };
    img.onerror = () => {
      URL.revokeObjectURL(img.src);
      fileError.value = BAD_FILE;
    };
    img.src = URL.createObjectURL(file);
  }

  async function remove() {
    if (await askDelete('Удалить фото?', 'Вместо фото будет буква имени. Загрузить новое можно в любой момент.')) {
      photo.value = null;
      photoUrl.value = '';
    }
  }

  return {
    photo,
    photoUrl,
    fileError,
    reset,
    pick,
    remove,
  };
}
