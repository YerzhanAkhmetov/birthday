import { useAuthStoreOutside } from 'shared/stores/auth.store';
import { AuthRepository } from '../api/auth.repository';

// changePassword — сменить свой пароль (решение 40: и экран «Придумайте свой пароль», и профиль берут отсюда —
// фича не может импортировать фичу). После смены флаг «пароль от админа» снят — guard больше не держит на том экране.
// Обычная функция, бросает ошибку: поля под ошибку раскладывает форма.
export async function changePassword(currentPassword: string, newPassword: string): Promise<void> {
  await AuthRepository.updatePassword(currentPassword, newPassword);
  const auth = useAuthStoreOutside();
  if (auth.me)
    auth.me.must_change_password = false;
}
